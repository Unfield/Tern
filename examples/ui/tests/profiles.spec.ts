import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

const axe = async (page: Page) => {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	return violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`);
};

const card = (page: Page, name: string) => page.getByRole('group', { name, exact: true });
const section = (page: Page, name: string) => page.getByRole('region', { name });

/** Touches with a real touch point through Chrome's DevTools protocol, so the page gets touch pointer events. */
async function finger(page: Page) {
	const cdp = await page.context().newCDPSession(page);
	const at = (type: 'touchStart' | 'touchEnd', x: number, y: number) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y, id: 1 }] });
	return {
		tap: async (x: number, y: number) => {
			await at('touchStart', x, y);
			await at('touchEnd', 0, 0);
		},
		hold: async (x: number, y: number, ms: number) => {
			await at('touchStart', x, y);
			await page.waitForTimeout(ms);
			await at('touchEnd', 0, 0);
		}
	};
}
const center = async (page: Page, sel: ReturnType<Page['locator']>) => {
	await sel.scrollIntoViewIfNeeded();
	const b = (await sel.boundingBox())!;
	return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
};

for (const theme of ['light', 'dark'] as const) {
	test(`the profiles page and an open card pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/profiles');
		if (theme === 'dark') await page.getByTestId('theme').click();
		expect(await axe(page)).toEqual([]);
		// An interactive hover card, open.
		await page.getByTestId('ada-link').focus();
		await expect(page.getByRole('dialog', { name: 'Ada Lovelace' })).toBeVisible();
		expect(await axe(page)).toEqual([]);
	});
}

test('a person card shows the rows the person has, with mailto: and tel: links', async ({ page }) => {
	await page.goto('/profiles');
	const ada = section(page, 'Profile card').getByRole('group', { name: 'Ada Lovelace' });
	await expect(ada.getByText('Staff Engineer · Platform')).toBeVisible();
	await expect(ada.getByText('Analytical Engines')).toBeVisible();
	await expect(ada.getByText('Busy')).toBeVisible();
	await expect(ada.getByText('In a meeting until 14:00')).toBeVisible();
	const contact = ada.getByRole('list', { name: 'Contact' });
	await expect(contact.getByRole('listitem')).toHaveCount(4);
	await expect(contact.getByRole('link', { name: 'ada@example.com' })).toHaveAttribute('href', 'mailto:ada@example.com');
	await expect(contact.getByRole('link', { name: '+49 30 1234-567' })).toHaveAttribute('href', 'tel:+49301234567');
	await expect(contact.getByRole('link', { name: '+49 170 555 0101' })).toHaveAttribute('href', 'tel:+491705550101');
	await expect(contact.getByRole('listitem').nth(3)).toHaveText(/Office\s*Berlin, 3rd floor/);
	await expect(ada.getByRole('button', { name: /Grace Hopper/ })).toBeVisible();
	await ada.getByRole('button', { name: 'Send message' }).click();
	await expect(page.getByTestId('said')).toHaveText('Message to Ada Lovelace');

	// Only a name: no other row.
	const katherine = page.getByTestId('name-only').getByRole('group', { name: 'Katherine Johnson' });
	await expect(katherine.getByRole('list')).toHaveCount(0);
	await expect(katherine.getByText('Reports to')).toHaveCount(0);
	await expect(katherine.locator('p')).toHaveCount(1);
	await expect(katherine.getByTestId('presence')).toHaveCount(0);

	// Some fields: their rows only.
	const barbara = page.getByTestId('some').getByRole('group', { name: 'Barbara Liskov' });
	await expect(barbara.getByRole('listitem')).toHaveCount(1);
	await expect(barbara.getByRole('link')).toHaveAttribute('href', 'mailto:barbara@example.com');
	await expect(barbara.getByText('Away')).toBeVisible();
	await expect(barbara.getByText('Abstraction Labs')).toBeVisible();
});

test('every presence has its text', async ({ page }) => {
	await page.goto('/profiles');
	const s = section(page, 'Presence');
	for (const text of ['Available', 'Busy', 'Do not disturb', 'Away', 'Offline']) await expect(s.getByText(text, { exact: true })).toBeVisible();
});

test('the manager row calls onperson', async ({ page }) => {
	await page.goto('/profiles');
	const s = section(page, 'Profile card');
	await s.getByRole('group', { name: 'Ada Lovelace' }).getByRole('button', { name: /Grace Hopper/ }).click();
	await expect(page.getByTestId('opened')).toHaveText('Opened: Grace Hopper');
	await expect(s.getByRole('group', { name: 'Grace Hopper' })).toBeVisible();
	await expect(s.getByRole('group', { name: 'Grace Hopper' }).getByText('Reports to')).toHaveCount(0);
});

test('a loading card shows placeholders, then the person', async ({ page }) => {
	await page.goto('/profiles');
	const box = page.getByTestId('loading-card');
	const loading = box.getByRole('group', { name: 'Loading profile…' });
	await expect(loading).toHaveAttribute('aria-busy', 'true');
	await expect(loading.locator('.tern-skeleton')).toHaveCount(7);
	await expect(box.getByRole('status')).toHaveText('Loading profile…');
	await section(page, 'Loading').getByRole('button', { name: 'Load' }).click();
	await expect(box.getByRole('group', { name: 'Linus Torvalds' })).toBeVisible();
	await expect(box.locator('.tern-skeleton')).toHaveCount(0);
});

test.describe('hover card', () => {
	test('hovering opens it after a delay, and the pointer can move into it', async ({ page }) => {
		await page.goto('/profiles');
		const link = page.getByTestId('ada-link');
		const dialog = page.getByRole('dialog', { name: 'Ada Lovelace' });
		await expect(link).toHaveAttribute('aria-haspopup', 'dialog');
		await expect(link).toHaveAttribute('aria-expanded', 'false');
		await link.hover();
		await expect(dialog).toBeVisible();
		await expect(link).toHaveAttribute('aria-expanded', 'true');
		// Across the gap to the card, slowly: it stays open.
		const l = (await link.boundingBox())!;
		const d = (await dialog.boundingBox())!;
		await page.mouse.move(l.x + l.width / 2, l.y + l.height / 2);
		await page.mouse.move(l.x + l.width / 2, d.y + 20, { steps: 15 });
		await page.waitForTimeout(400);
		await expect(dialog).toBeVisible();
		// A link inside it works.
		const mail = dialog.getByRole('link', { name: 'ada@example.com' });
		await expect(mail).toHaveAttribute('href', 'mailto:ada@example.com');
		await dialog.getByRole('button', { name: 'Send message' }).click();
		await expect(page.getByTestId('said')).toHaveText('Message to Ada Lovelace');
		await dialog.getByRole('button', { name: /Grace Hopper/ }).click();
		await expect(page.getByTestId('opened')).toHaveText('Opened: Grace Hopper');
		// Leaving it closes it.
		await page.mouse.move(5, 5);
		await expect(dialog).toBeHidden();
	});

	test('focus opens it, Tab moves into it, Escape closes it and gives focus back', async ({ page }) => {
		await page.goto('/profiles');
		const link = page.getByTestId('ada-link');
		const dialog = page.getByRole('dialog', { name: 'Ada Lovelace' });
		await link.focus();
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Tab');
		await expect(dialog.getByRole('button', { name: 'Send message' })).toBeFocused();
		await page.keyboard.press('Tab');
		await expect(dialog.getByRole('link', { name: 'ada@example.com' })).toBeFocused();
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(dialog).toBeHidden();
		await expect(link).toBeFocused();
		// Escape on the trigger closes it too; Shift+Tab out closes it.
		await page.keyboard.press('Shift+Tab');
		await page.keyboard.press('Tab');
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(dialog).toBeHidden();
		await expect(link).toBeFocused();
	});

	test('Tab past the end of the card closes it', async ({ page }) => {
		await page.goto('/profiles');
		const button = page.getByTestId('linus-button');
		const dialog = page.getByRole('dialog', { name: 'Linus Torvalds' });
		await button.focus();
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Tab');
		await expect(dialog.getByRole('link', { name: 'linus@example.com' })).toBeFocused();
		await page.keyboard.press('Tab');
		await expect(dialog.getByRole('button', { name: /Grace Hopper/ })).toHaveCount(0);
		await expect(dialog).toBeHidden();
	});

	test('a click on a button trigger opens it at once', async ({ page }) => {
		await page.goto('/profiles');
		await page.getByTestId('linus-button').click();
		await expect(page.getByRole('dialog', { name: 'Linus Torvalds' })).toBeVisible();
	});

	test('the card overlays and the trigger stays a plain link with the mouse', async ({ page }) => {
		await page.goto('/profiles');
		await page.getByTestId('ada-link').click();
		await expect(page).toHaveURL(/#ada$/);
	});
});

test.describe('touch', () => {
	test.use({ hasTouch: true });

	test('a tap opens a popover on a wide touch screen, and a second tap closes it', async ({ page }) => {
		await page.setViewportSize({ width: 1024, height: 768 });
		await page.goto('/profiles');
		const f = await finger(page);
		const link = page.getByTestId('ada-link');
		const c = await center(page, link);
		await f.tap(c.x, c.y);
		const pop = page.locator('.tern-hovercard-popover');
		await expect(pop).toBeVisible();
		await expect(page.getByRole('dialog', { name: 'Ada Lovelace' })).toBeVisible();
		await expect(pop.getByRole('link', { name: 'ada@example.com' })).toBeVisible();
		// The tap didn't follow the link.
		expect(new URL(page.url()).hash).toBe('');
		await f.tap(c.x, c.y);
		await expect(pop).toHaveCount(0);
	});

	test('a tap opens a bottom sheet on a phone', async ({ page }) => {
		await page.setViewportSize({ width: 375, height: 740 });
		await page.goto('/profiles');
		const f = await finger(page);
		const c = await center(page, page.getByTestId('ada-link'));
		await f.tap(c.x, c.y);
		const sheet = page.getByRole('dialog', { name: 'Ada Lovelace' });
		await expect(sheet).toBeVisible();
		await expect(page.locator('dialog.tern-hovercard-sheet')).toBeVisible();
		const b = (await sheet.boundingBox())!;
		expect(b.width).toBeGreaterThan(360);
		expect(b.y + b.height).toBeGreaterThan(730);
		await expect(sheet.getByRole('link', { name: '+49 30 1234-567' })).toHaveAttribute('href', 'tel:+49301234567');
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();
		expect(new URL(page.url()).hash).toBe('');
	});

	test('in a chat a tap on a name or an avatar opens the card, and a long press opens the message menu', async ({ page }) => {
		await page.setViewportSize({ width: 375, height: 740 });
		await page.goto('/profiles');
		const f = await finger(page);
		const chat = section(page, 'In a chat');
		const name = chat.getByRole('button', { name: 'Linus Torvalds', exact: true });
		let c = await center(page, name);
		await f.tap(c.x, c.y);
		const sheet = page.getByRole('dialog', { name: 'Linus Torvalds' });
		await expect(sheet).toBeVisible();
		await expect(sheet.getByText('Focusing until 16:00')).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();

		const face = chat.locator('[data-tern-author="grace"]').first();
		c = await center(page, face);
		await f.tap(c.x, c.y);
		await expect(page.getByRole('dialog', { name: 'Grace Hopper' })).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog', { name: 'Grace Hopper' })).toBeHidden();

		// A long press on the name opens the message's menu, not the card.
		c = await center(page, name);
		await f.hold(c.x, c.y, 800);
		await expect(page.getByRole('menu', { name: 'Actions for Linus Torvalds’s message' })).toBeVisible();
		await page.waitForTimeout(300);
		await expect(page.getByRole('dialog', { name: 'Linus Torvalds' })).toBeHidden();
	});
});

test.describe('chat', () => {
	test('authors open their cards by hover, click and keyboard', async ({ page }) => {
		await page.goto('/profiles');
		const chat = section(page, 'In a chat');
		const name = chat.getByRole('button', { name: 'Ada Lovelace', exact: true });
		await expect(name).toHaveAttribute('aria-haspopup', 'dialog');
		await name.hover();
		const dialog = page.getByRole('dialog', { name: 'Ada Lovelace' });
		await expect(dialog).toBeVisible();
		await expect(dialog.getByText('Staff Engineer · Platform')).toBeVisible();
		await page.mouse.move(5, 5);
		await expect(dialog).toBeHidden();

		// Keyboard: focus the name, Tab into the card, Escape back.
		await name.focus();
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Tab');
		await expect(dialog.getByRole('button', { name: 'Send message' })).toBeFocused();
		await page.keyboard.press('Enter');
		await expect(page.getByTestId('said')).toHaveText('Message to Ada Lovelace');
		await page.keyboard.press('Escape');
		await expect(dialog).toBeHidden();
		await expect(name).toBeFocused();

		// The avatar opens it on hover too.
		await chat.locator('[data-tern-author="grace"]').first().hover();
		await expect(page.getByRole('dialog', { name: 'Grace Hopper' })).toBeVisible();
	});

	test('my own messages have no card, and the context menu still opens', async ({ page }) => {
		await page.goto('/profiles');
		const chat = section(page, 'In a chat');
		await expect(chat.locator('[data-tern-author="me"]')).toHaveCount(0);
		await chat.getByText('Not before the trace is in.').click({ button: 'right' });
		await expect(page.getByRole('menu', { name: 'Actions for Linus Torvalds’s message' })).toBeVisible();
	});

	test('without authorCard, the chat page has no author buttons', async ({ page }) => {
		await page.goto('/chat');
		await expect(page.locator('[data-tern-author]')).toHaveCount(0);
		await expect(page.locator('.tern-chat .author').first()).toHaveAttribute('aria-hidden', 'true');
	});
});

test.describe('group pictures', () => {
	test('a group is one image named after its people, with initials where a picture is missing', async ({ page }) => {
		await page.goto('/profiles');
		const groups = section(page, 'Group pictures');
		const img = (name: string) => groups.getByRole('img', { name, exact: true });
		// Three people, two circles: the third is named but not drawn.
		await expect(img('Ada Lovelace, Grace Hopper and 1 more')).toBeVisible();
		await expect(img('Ada Lovelace, Grace Hopper and 1 more').locator('img')).toHaveCount(1);
		// The broken picture falls back to initials.
		await expect(img('Grace Hopper and Linus Torvalds')).toHaveText('GHLT');
		await expect(img('Ada Lovelace, Grace Hopper, Linus Torvalds and 3 more')).toHaveText('ALGHLT');
		await expect(img('Ada Lovelace, Grace Hopper and 4 more').nth(1)).toHaveText(/^ALGH\s*\+4$/);
		await expect(img('Everyone in the company')).toHaveText(/^ALGHLT\s*\+3$/);
	});

	test('faces overlap inside the group size', async ({ page }) => {
		await page.goto('/profiles');
		const group = section(page, 'Group pictures').locator('.tern-avatar-group').first();
		const box = (await group.boundingBox())!;
		const faces = group.locator('.face');
		await expect(faces).toHaveCount(2);
		for (const f of await faces.all()) {
			const b = (await f.boundingBox())!;
			expect(b.x).toBeGreaterThanOrEqual(box.x - 0.5);
			expect(b.y).toBeGreaterThanOrEqual(box.y - 0.5);
			expect(b.x + b.width).toBeLessThanOrEqual(box.x + box.width + 0.5);
			expect(b.y + b.height).toBeLessThanOrEqual(box.y + box.height + 0.5);
		}
	});
});
