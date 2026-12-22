import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Locator, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

// The rows of a VirtualList in its viewport: their text and how far their
// top is from the list's top. A row showing less than a pixel, from
// fractional heights and a scroll position in whole pixels, isn't counted.
async function inView(list: Locator) {
	return list.evaluate((el) => {
		const box = el.getBoundingClientRect();
		return [...el.querySelectorAll('[role=listitem]')]
			.map((r) => ({ text: (r as HTMLElement).innerText.replace(/\s+/g, ' ').trim(), top: Math.round(r.getBoundingClientRect().top - box.top), bottom: r.getBoundingClientRect().bottom - box.top }))
			.filter((r) => r.bottom > 1 && r.top < box.height - 1);
	});
}

const thread = (page: Page) => page.getByRole('region', { name: 'Deploys' });
const feed = (page: Page) => page.getByRole('region', { name: 'Posts' });
const note = (page: Page) => page.getByRole('textbox', { name: 'Note' });
const ada = 'Actions for Ada Lovelace’s message';
const mine = 'Actions for your message';

// The last message whose action bar is named name, and the bar, shown by hovering the message's bubble.
async function bar(page: Page, name: string) {
	const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name }) }).last();
	await row.locator('.bubble').hover();
	return { row, bar: row.getByRole('toolbar', { name }) };
}

for (const theme of ['light', 'dark'] as const) {
	test(`chat passes axe in ${theme} mode, with menus and suggestions open`, async ({ page }) => {
		const problems: string[] = [];
		page.on('console', (m) => (m.type() === 'error' || m.type() === 'warning') && problems.push(m.text()));
		page.on('pageerror', (e) => problems.push(e.message));
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/chat');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await expect(thread(page)).toContainText('Sounds good. Who is on call tonight?');
		await audit(page);
		const { row, bar: tools } = await bar(page, ada);
		await expect(tools).toHaveCSS('opacity', '1');
		await audit(page);
		await tools.getByRole('button', { name: 'More actions' }).click();
		await expect(page.getByRole('menu')).toBeVisible();
		await audit(page);
		await page.keyboard.press('Escape');
		await row.getByText('Sounds good. Who is on call tonight?').click({ button: 'right' });
		await expect(page.getByRole('menu', { name: ada })).toBeVisible();
		await audit(page);
		await page.keyboard.press('Escape');
		await row.locator('.bubble').hover();
		await tools.getByRole('button', { name: 'Add reaction…' }).click();
		await expect(page.getByRole('dialog', { name: 'Emoji' }).getByRole('grid')).toBeVisible();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.getByRole('button', { name: 'Reply to Grace', exact: true }).click();
		await note(page).fill('hi @');
		await expect(page.getByRole('option', { name: 'Grace Hopper' })).toBeVisible();
		await audit(page);
		expect(problems).toEqual([]);
	});
}

test('the thread opens at the newest message', async ({ page }) => {
	await page.goto('/chat');
	const list = thread(page);
	await expect(list).toContainText('Sounds good. Who is on call tonight?');
	await expect.poll(() => list.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight)).toBeLessThan(2);
});

test('loading earlier messages keeps the one in view where it was', async ({ page }) => {
	await page.goto('/chat');
	const list = thread(page);
	await expect(page.getByTestId('window')).toContainText('Messages 121 to 160');
	await list.evaluate((el) => (el.scrollTop = 120));
	await expect(page.getByTestId('window')).toContainText('1 earlier pages');
	// The page of 30 is in, above: the scroll position moved by its height, so
	// what the reader saw stays where it was.
	await expect.poll(() => list.evaluate((el) => el.scrollTop)).toBeGreaterThan(1000);
	const before = await inView(list);
	await page.waitForTimeout(300);
	expect(await inView(list)).toEqual(before);
});

test('adding rows above keeps the place in a list of rows of their own heights', async ({ page }) => {
	await page.goto('/chat');
	const list = feed(page);
	await expect(page.getByTestId('posts')).toContainText('20 added above');
	await list.evaluate((el) => (el.scrollTop = 2500));
	await expect.poll(async () => (await inView(list))[0]?.text).toBeTruthy();
	const before = (await inView(list)).find((r) => r.top >= 0)!;
	await page.getByRole('button', { name: 'Add 20 above' }).click();
	await expect(page.getByTestId('posts')).toContainText('40 added above');
	await expect.poll(async () => Math.abs(((await inView(list)).find((r) => r.text.startsWith(before.text.split(' · ')[0]!))?.top ?? 999) - before.top)).toBeLessThanOrEqual(1);
});

test('a jump to a row not measured yet lands on it', async ({ page }) => {
	await page.goto('/chat');
	const list = feed(page);
	await page.getByRole('spinbutton').fill('170');
	await page.getByRole('button', { name: 'Go', exact: true }).click();
	await expect.poll(async () => (await inView(list))[0]?.text ?? '').toContain('row 170');
	await expect.poll(async () => (await inView(list))[0]?.top).toBeLessThanOrEqual(1);
});

test('follow keeps the list at its end as the last row grows', async ({ page }) => {
	await page.goto('/chat');
	const list = feed(page);
	await page.getByLabel('Follow the end').check();
	await list.evaluate((el) => (el.scrollTop = el.scrollHeight));
	await expect.poll(() => list.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight)).toBeLessThan(2);
	const height = await list.evaluate((el) => el.scrollHeight);
	await page.getByRole('button', { name: 'Grow the last row' }).click();
	await expect.poll(() => list.evaluate((el) => el.scrollHeight)).toBeGreaterThan(height);
	await expect.poll(() => list.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight)).toBeLessThan(2);
});

test('jumps to a message that isn’t loaded and highlights it', async ({ page }) => {
	await page.goto('/chat');
	await page.getByRole('button', { name: 'Jump to the first message' }).click();
	await expect(page.getByTestId('window')).toContainText('Messages 1 to');
	const first = thread(page).getByText('This is where the conversation starts.');
	await expect(first).toBeInViewport();
	await expect(thread(page).locator('.flash')).toContainText('This is where the conversation starts.');
	// Latest messages loads the newest again.
	await page.getByRole('button', { name: 'Latest messages' }).click();
	await expect(page.getByTestId('window')).toContainText('of 160 loaded');
	await expect(thread(page).getByText('Sounds good. Who is on call tonight?')).toBeInViewport();
});

test('a reply’s quote jumps to the original', async ({ page }) => {
	await page.goto('/chat');
	// Message 159 answers message 2, which isn't loaded.
	await thread(page).getByRole('button', { name: /In reply to Grace Hopper: .*p99 is down/ }).click();
	await expect(page.getByTestId('window')).toContainText('Messages 1 to');
	await expect(thread(page).locator('.flash')).toContainText('p99 is down to 41 ms');
	await expect(thread(page).locator('.flash').locator('[id$="-m-2"]')).toBeFocused();
});

test('a reply to my own message is read out as one, not as “You”', async ({ page }) => {
	await page.goto('/chat');
	const composer = page.getByRole('textbox', { name: 'Message' });
	await (await bar(page, mine)).bar.getByRole('button', { name: 'Reply' }).click();
	await composer.fill('And on the latency.');
	await composer.press('Enter');
	await expect(thread(page).getByRole('button', { name: /^In reply to your message: .*keep an eye on the error rate/ })).toBeVisible();
});

test('reply, react, edit and delete from a message’s action bar', async ({ page }) => {
	await page.goto('/chat');
	const list = thread(page);
	const composer = page.getByRole('textbox', { name: 'Message' });

	await (await bar(page, ada)).bar.getByRole('button', { name: 'Reply' }).click();
	await expect(page.getByText('Replying to Ada Lovelace')).toBeVisible();
	await expect(composer).toBeFocused();
	await composer.fill('I am, tonight.');
	await composer.press('Enter');
	await expect(page.getByText('Replying to Ada Lovelace')).toHaveCount(0);
	await expect(list.getByRole('button', { name: /In reply to Ada Lovelace: .*Who is on call tonight/ })).toBeVisible();
	await expect(list).toContainText('I am, tonight.');

	// React with the chip: mine toggles.
	const chip = list.getByRole('button', { name: '👍, 2 reactions' });
	await expect(chip).toHaveAttribute('aria-pressed', 'false');
	await chip.click();
	await expect(list.getByRole('button', { name: '👍, 3 reactions' })).toHaveAttribute('aria-pressed', 'true');

	// Edit my last message: the composer fills, Enter saves, Escape had cancelled.
	await (await bar(page, mine)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Edit' }).click();
	await expect(page.getByText('Editing your message')).toBeVisible();
	await expect(composer).toHaveValue('I am, tonight.');
	await composer.press('Escape');
	await expect(page.getByText('Editing your message')).toHaveCount(0);
	await expect(composer).toHaveValue('');
	await (await bar(page, mine)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Edit' }).click();
	await expect(composer).toHaveValue('I am, tonight.');
	await composer.fill('I am, until midnight.');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(list).toContainText('I am, until midnight.(edited)');

	await (await bar(page, mine)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Delete' }).click();
	await expect(list.getByText('This message was deleted.').last()).toBeVisible();
	await expect(list).not.toContainText('I am, until midnight.');
});

test('others’ messages offer no Delete, unless canDelete allows them, and removing one is confirmed with a reason', async ({ page }) => {
	await page.goto('/chat');
	const list = thread(page);
	await (await bar(page, ada)).bar.getByRole('button', { name: 'More actions' }).click();
	await expect(page.getByRole('menuitem', { name: 'Pin' })).toBeVisible();
	await expect(page.getByRole('menuitem', { name: /^(Delete|Remove…)$/ })).toHaveCount(0);
	await page.keyboard.press('Escape');

	await page.goto('/chat?moderator');
	await expect(list).toContainText('Sounds good. Who is on call tonight?');
	await (await bar(page, ada)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Remove…' }).click();
	const dialog = page.getByRole('alertdialog', { name: 'Remove Ada Lovelace’s message?' });
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toHaveCount(0);
	await expect(list).toContainText('Sounds good. Who is on call tonight?');

	await (await bar(page, ada)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Remove…' }).click();
	await dialog.getByLabel('Reason (optional)').fill('Off topic');
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText('Message removed: Off topic')).toBeVisible();
	await expect(list).not.toContainText('Sounds good. Who is on call tonight?');

	// Pinning toggles the item's label.
	await (await bar(page, mine)).bar.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Pin' }).click();
	await (await bar(page, mine)).bar.getByRole('button', { name: 'More actions' }).click();
	await expect(page.getByRole('menuitem', { name: 'Unpin' })).toBeVisible();
});

test('hovering a message shows its action bar, at the top of its bubble on the bubble’s outer side', async ({ page }) => {
	// Wide, so the rows are much wider than their bubbles.
	await page.setViewportSize({ width: 1400, height: 900 });
	await page.goto('/chat');
	const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name: ada }) }).last();
	const tools = row.getByRole('toolbar', { name: ada });
	await expect(row).toContainText('Sounds good. Who is on call tonight?');
	await expect(tools).toHaveCSS('opacity', '0');
	await row.locator('.bubble').hover();
	await expect(tools).toHaveCSS('opacity', '1');
	expect(await tools.getByRole('button').evaluateAll((els) => els.map((e) => e.getAttribute('aria-label')))).toEqual([
		'React with 👍',
		'React with ❤️',
		'React with 😂',
		'React with 🎉',
		'React with 😮',
		'React with 🙏',
		'Add reaction…',
		'Reply',
		'More actions'
	]);
	const bubble = (await row.locator('.bubble').boundingBox())!;
	const b = (await tools.boundingBox())!;
	// Ada's message is on the start side; the bar starts at her bubble, across the top edge.
	expect(Math.abs(b.x - bubble.x)).toBeLessThan(20);
	expect(b.y).toBeLessThan(bubble.y);
	expect(b.y + b.height).toBeGreaterThan(bubble.y);
	expect(b.y + b.height).toBeLessThan(bubble.y + bubble.height / 2);
	// Mine are on the end side, and their bar ends at my bubble, far from the row's start.
	const own = await bar(page, mine);
	const or = (await own.row.boundingBox())!;
	const obubble = (await own.row.locator('.bubble').boundingBox())!;
	const ob = (await own.bar.boundingBox())!;
	expect(Math.abs(ob.x + ob.width - (obubble.x + obubble.width))).toBeLessThan(20);
	expect(ob.x).toBeGreaterThan(or.x + 200);
	// The bar's buttons are as small as a Menu's icon button in a small toolbar.
	expect(Math.round(ob.height)).toBeLessThanOrEqual(36);
	await page.mouse.move(0, 0);
	await expect(tools).toHaveCSS('opacity', '0');
});

test('Shift+F10 on my message opens its context menu at my bubble’s end', async ({ page }) => {
	await page.setViewportSize({ width: 1400, height: 900 });
	await page.goto('/chat');
	const own = await bar(page, mine);
	await own.bar.getByRole('button').first().focus();
	await page.keyboard.press('Shift+F10');
	const menu = page.getByRole('menu', { name: 'Actions for your message' });
	await expect(menu).toBeVisible();
	const m = (await menu.boundingBox())!;
	const bubble = (await own.row.locator('.bubble').boundingBox())!;
	expect(Math.abs(m.x + m.width - (bubble.x + bubble.width))).toBeLessThan(24);
	await page.keyboard.press('Escape');
});

test('the action bar shows with focus, as one tab stop with arrow keys', async ({ page }) => {
	await page.goto('/chat');
	const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name: ada }) }).last();
	const tools = row.getByRole('toolbar', { name: ada });
	const chip = row.getByRole('button', { name: '👍, 2 reactions' });
	await chip.focus();
	await page.keyboard.press('Shift+Tab');
	await expect(tools.getByRole('button', { name: 'React with 👍' })).toBeFocused();
	await expect(tools).toHaveCSS('opacity', '1');
	await page.keyboard.press('ArrowRight');
	await expect(tools.getByRole('button', { name: 'React with ❤️' })).toBeFocused();
	await page.keyboard.press('End');
	await expect(tools.getByRole('button', { name: 'More actions' })).toBeFocused();
	await page.keyboard.press('ArrowRight');
	await expect(tools.getByRole('button', { name: 'React with 👍' })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(tools.getByRole('button', { name: 'More actions' })).toBeFocused();
	// One tab stop: the one last focused, and Tab leaves the bar.
	await page.keyboard.press('Tab');
	await expect(chip).toBeFocused();
	await page.keyboard.press('Shift+Tab');
	await expect(tools.getByRole('button', { name: 'More actions' })).toBeFocused();
	await expect(tools.locator('button[tabindex="0"]')).toHaveCount(1);
	// ArrowDown opens More, which has no emoji list but has Add reaction….
	await page.keyboard.press('ArrowDown');
	const more = page.getByRole('menu', { name: 'More actions' });
	await expect(more.getByRole('menuitem')).toHaveText(['Add reaction…', 'Copy text', 'Pin']);
	await expect(more.getByRole('menuitem', { name: 'React', exact: true })).toHaveCount(0);
	await expect(more.getByRole('menuitemcheckbox')).toHaveCount(0);
	await page.keyboard.press('Escape');
	await expect(tools.getByRole('button', { name: 'More actions' })).toBeFocused();
});

test('a quick reaction in the bar toggles mine', async ({ page }) => {
	await page.goto('/chat');
	const { row, bar: tools } = await bar(page, ada);
	const party = tools.getByRole('button', { name: 'React with 🎉' });
	await expect(party).toHaveAttribute('aria-pressed', 'false');
	await party.click();
	await expect(row.getByRole('button', { name: '🎉, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');
	await expect(party).toHaveAttribute('aria-pressed', 'true');
	await party.click();
	await expect(row.getByRole('button', { name: /^🎉/ })).toHaveCount(0);
	await expect(party).toHaveAttribute('aria-pressed', 'false');
	// A reaction others gave: mine is added to theirs.
	await tools.getByRole('button', { name: 'React with 👍' }).click();
	await expect(row.getByRole('button', { name: '👍, 3 reactions' })).toHaveAttribute('aria-pressed', 'true');
});

test('the bar’s picker button and More’s Add reaction… open the emoji picker', async ({ page }) => {
	await page.goto('/chat');
	const { row, bar: tools } = await bar(page, ada);
	const button = tools.getByRole('button', { name: 'Add reaction…' });
	await button.click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await expect(button).toHaveAttribute('aria-expanded', 'true');
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('rocket');
	await dialog.getByRole('button', { name: 'rocket' }).click();
	await expect(dialog).toBeHidden();
	await expect(button).toBeFocused();
	await expect(row.getByRole('button', { name: '🚀, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');

	await row.locator('.bubble').hover();
	await tools.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Add reaction…' }).click();
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('pizza');
	await dialog.getByRole('button', { name: 'pizza' }).click();
	await expect(row.getByRole('button', { name: '🍕, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');
});

test('right-click opens the context menu, with a row of reactions', async ({ page }) => {
	await page.goto('/chat');
	const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name: ada }) }).last();
	await row.getByText('Sounds good. Who is on call tonight?').click({ button: 'right' });
	const menu = page.getByRole('menu', { name: ada });
	const reactions = menu.getByRole('group', { name: 'Reactions' });
	await expect(reactions.getByRole('menuitemcheckbox')).toHaveCount(6);
	await expect(reactions.getByRole('menuitemcheckbox', { name: 'React with 👍' })).toBeFocused();
	await expect(reactions.getByRole('menuitemcheckbox', { name: 'React with 👍' })).toHaveAttribute('aria-checked', 'false');
	await expect(menu.getByRole('menuitem')).toHaveText(['', 'Reply', 'Copy text', 'Pin']);
	await page.keyboard.press('ArrowRight');
	await expect(reactions.getByRole('menuitemcheckbox', { name: 'React with ❤️' })).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(menu).toBeHidden();
	await expect(row.getByRole('button', { name: '❤️, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');
	// Mine shows as checked the next time.
	await row.getByText('Sounds good. Who is on call tonight?').click({ button: 'right' });
	await expect(reactions.getByRole('menuitemcheckbox', { name: 'React with ❤️' })).toHaveAttribute('aria-checked', 'true');
	// Add reaction… opens the picker where the menu was.
	const box = (await menu.boundingBox())!;
	await menu.getByRole('menuitem', { name: 'Add reaction…' }).click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await expect(dialog.getByRole('searchbox', { name: 'Search emoji' })).toBeFocused();
	const at = (await dialog.boundingBox())!;
	expect(Math.abs(at.x - box.x)).toBeLessThan(12);
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
	// Not on a deleted message, which has no actions: the browser's own menu stays.
	await expect(thread(page).locator('[data-tern-chat]').filter({ hasText: 'This message was deleted.' }).getByRole('toolbar')).toHaveCount(0);
});

test('Shift+F10 opens the context menu by keyboard, and focus comes back', async ({ page }) => {
	await page.goto('/chat');
	const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name: ada }) }).last();
	const chip = row.getByRole('button', { name: '👍, 2 reactions' });
	await chip.focus();
	await page.keyboard.press('Shift+F10');
	const menu = page.getByRole('menu', { name: ada });
	await expect(menu.getByRole('group', { name: 'Reactions' })).toBeVisible();
	await expect(menu.getByRole('menuitemcheckbox', { name: 'React with 👍' })).toBeFocused();
	await page.keyboard.press('Escape');
	await expect(menu).toBeHidden();
	await expect(chip).toBeFocused();
	// The picker from the row, at the menu, gives focus back too.
	await page.keyboard.press('Shift+F10');
	await page.keyboard.press('ArrowLeft');
	await expect(menu.getByRole('menuitem', { name: 'Add reaction…' })).toBeFocused();
	await page.keyboard.press('Enter');
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await expect(dialog.getByRole('searchbox', { name: 'Search emoji' })).toBeFocused();
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('tada');
	await page.keyboard.press('Enter');
	await expect(dialog).toBeHidden();
	await expect(row.getByRole('button', { name: '🎉, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');
	await expect(chip).toBeFocused();
});

test.describe('touch', () => {
	test.use({ hasTouch: true, viewport: { width: 375, height: 740 } });

	/** Touches with a real touch point through Chrome's DevTools protocol, so the page gets touch pointer events. */
	async function finger(page: Page) {
		const cdp = await page.context().newCDPSession(page);
		const at = (type: 'touchStart' | 'touchMove' | 'touchEnd', x: number, y: number) =>
			cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y, id: 1 }] });
		return { down: (x: number, y: number) => at('touchStart', x, y), up: () => at('touchEnd', 0, 0) };
	}

	test('targets a finger hits: 44px buttons, 17px text, 32px chips', async ({ page }) => {
		await page.goto('/chat');
		const c = page.locator('.tern-chat-composer').first();
		await c.scrollIntoViewIfNeeded();
		for (const name of ['Send', 'Add emoji']) {
			const b = (await c.getByRole('button', { name, exact: true }).boundingBox())!;
			expect(b.width).toBeGreaterThanOrEqual(44);
			expect(b.height).toBeGreaterThanOrEqual(44);
		}
		const field = c.getByRole('textbox');
		expect((await field.boundingBox())!.height).toBeGreaterThanOrEqual(44);
		// 16px or more keeps iOS from zooming into the field.
		expect(parseFloat(await field.evaluate((e) => getComputedStyle(e).fontSize))).toBeGreaterThanOrEqual(16);
		const bubble = thread(page).locator('.bubble').first();
		expect(parseFloat(await bubble.evaluate((e) => getComputedStyle(e).fontSize))).toBe(17);
		const chip = thread(page).locator('button.chip:not(.add)').first();
		await chip.scrollIntoViewIfNeeded();
		expect((await chip.boundingBox())!.height).toBeGreaterThanOrEqual(32);
	});

	test('no bar; a long press opens the context menu, and the picker as a sheet', async ({ page }) => {
		await page.goto('/chat');
		const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name: ada }) }).last();
		const text = row.getByText('Sounds good. Who is on call tonight?');
		await text.scrollIntoViewIfNeeded();
		// Kept for screen readers, not drawn.
		expect((await row.getByRole('toolbar', { name: ada }).boundingBox())!.width).toBeLessThanOrEqual(1);
		const b = (await text.boundingBox())!;
		const f = await finger(page);
		await f.down(b.x + b.width / 2, b.y + b.height / 2);
		await page.waitForTimeout(800);
		await f.up();
		const menu = page.getByRole('menu', { name: ada });
		await expect(menu.getByRole('group', { name: 'Reactions' })).toBeVisible();
		await expect(row.getByRole('button', { name: /^👍/ })).toHaveAttribute('aria-pressed', 'false');
		await menu.getByRole('menuitem', { name: 'Add reaction…' }).click();
		const sheet = page.getByRole('dialog', { name: 'Emoji' });
		await expect(sheet.getByRole('grid')).toBeVisible();
		const box = (await sheet.locator('.panel').boundingBox())!;
		expect(Math.round(box.y + box.height)).toBe(740);
		await sheet.getByRole('button', { name: 'grinning face', exact: true }).click();
		await expect(sheet).toBeHidden();
		await expect(row.getByRole('button', { name: '😀, 1 reaction' })).toHaveAttribute('aria-pressed', 'true');
	});
});

test('the thread’s draft binds, and oninput reports only the user’s typing', async ({ page }) => {
	await page.goto('/chat?draft=Rolling%20back%20the%20canary.');
	const field = page.getByRole('textbox', { name: 'Message' });
	const status = page.getByTestId('window');
	await expect(field).toHaveValue('Rolling back the canary.');
	await expect(status).not.toContainText('you’re typing');
	await field.click();
	await field.press('End');
	await field.pressSequentially(' Now');
	await expect(status).toContainText('you’re typing');
	await field.fill('');
	await expect(status).not.toContainText('you’re typing');
});

test('the composer suggests after @, # and :, by keyboard', async ({ page }) => {
	await page.goto('/chat');
	const field = note(page);
	await field.click();
	await field.pressSequentially('ping @');
	const options = page.getByRole('listbox', { name: 'Suggestions' }).getByRole('option');
	await expect(options).toHaveCount(5);
	await expect(field).toHaveAttribute('aria-activedescendant', /opt-0$/);
	await field.press('ArrowDown');
	await expect(field).toHaveAttribute('aria-activedescendant', /opt-1$/);
	await expect(options.nth(1)).toHaveAttribute('aria-selected', 'true');
	await field.press('Enter');
	await expect(field).toHaveValue('ping @Grace ');
	await expect(options).toHaveCount(0);

	await field.pressSequentially('in #dep');
	await expect(options).toHaveText(['#deploys']);
	await field.press('Tab');
	await expect(field).toHaveValue('ping @Grace in #deploys ');

	await field.pressSequentially(':tad');
	await expect(options).toHaveCount(1);
	await field.press('Escape');
	await expect(options).toHaveCount(0);
	await expect(field).toHaveValue('ping @Grace in #deploys :tad');
	// Closed until that trigger is gone: typing on doesn't open it again.
	await field.pressSequentially('a');
	await expect(options).toHaveCount(0);
	for (let i = 0; i < 5; i++) await field.press('Backspace');
	await field.pressSequentially(':ta');
	await expect(options).toHaveCount(1);
	await field.press('Enter');
	await expect(field).toHaveValue('ping @Grace in #deploys 🎉 ');

	await field.press('Enter');
	await expect(page.getByTestId('sent')).toHaveText('Sent: ping @Grace in #deploys 🎉');
	await expect(field).toHaveValue('');
});

test('the composer’s reply and edit modes', async ({ page }) => {
	await page.goto('/chat');
	const field = note(page);
	await field.fill('a draft');
	await page.getByRole('button', { name: 'Reply to Grace', exact: true }).click();
	await expect(page.getByText('Replying to Grace Hopper')).toBeVisible();
	await field.press('Escape');
	await expect(page.getByText('Replying to Grace Hopper')).toHaveCount(0);

	await page.getByRole('button', { name: 'Reply to Grace', exact: true }).click();
	await page.getByRole('button', { name: 'Cancel: Replying to Grace Hopper' }).click();
	await expect(page.getByText('Replying to Grace Hopper')).toHaveCount(0);

	await page.getByRole('button', { name: 'Reply to Grace', exact: true }).click();
	await field.press('Enter');
	await expect(page.getByTestId('sent')).toHaveText('Replied to Grace Hopper: a draft');

	// Editing fills the field, send becomes save, and the draft comes back after.
	await field.fill('another draft');
	await page.getByRole('button', { name: 'Edit a message' }).click();
	await expect(field).toHaveValue('Shipping now 🚀');
	await expect(page.getByRole('button', { name: 'Save' })).toBeEnabled();
	await field.press('End');
	await field.pressSequentially('!');
	await field.press('Enter');
	await expect(page.getByTestId('sent')).toHaveText('Saved: Shipping now 🚀!');
	await expect(field).toHaveValue('another draft');
});

test('the composer takes files from a paste and removes them', async ({ page }) => {
	await page.goto('/chat');
	const field = note(page);
	await field.click();
	await field.evaluate((el) => {
		const data = new DataTransfer();
		data.items.add(new File(['hello'], 'notes.txt', { type: 'text/plain' }));
		el.dispatchEvent(new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }));
	});
	const files = page.getByRole('list', { name: 'Attachments' });
	await expect(files).toContainText('notes.txt');
	await field.press('Enter');
	await expect(page.getByTestId('sent')).toHaveText('Sent: (no text) with notes.txt');
	await expect(files).toHaveCount(0);

	await page.locator('.composer input[type=file]').setInputFiles([{ name: 'a.png', mimeType: 'image/png', buffer: Buffer.from('x') }]);
	await expect(files).toContainText('a.png');
	await page.getByRole('button', { name: 'Remove a.png' }).click();
	await expect(files).toHaveCount(0);
});

test('a loader that resolves at once with nothing new is not called again until the rows change', async ({ page }) => {
	await page.goto('/chat/short');
	await expect(page.getByRole('region', { name: 'Short' })).toContainText('Third of three.');
	// A page stuck in a loop of calls never answers this.
	const alive = await Promise.race([page.evaluate(() => 1 + 1), new Promise((r) => setTimeout(() => r('hung'), 5000))]);
	expect(alive).toBe(2);
	await page.waitForTimeout(500);
	const calls = Number(await page.getByTestId('calls').innerText());
	expect(calls).toBeGreaterThanOrEqual(1);
	expect(calls).toBeLessThan(10);
});

test('only the bubble shows the action bar, not the empty side of the row, and the pointer can move onto the bar', async ({ page }) => {
	await page.setViewportSize({ width: 1400, height: 900 });
	await page.goto('/chat');
	for (const name of [ada, mine]) {
		const row = thread(page).locator('[data-tern-chat]').filter({ has: page.getByRole('toolbar', { name }) }).last();
		const tools = row.getByRole('toolbar', { name });
		await row.scrollIntoViewIfNeeded();
		const r = (await row.boundingBox())!;
		const bubble = (await row.locator('.bubble').boundingBox())!;
		// The empty side: right of Ada's bubble, left of mine.
		const emptyX = name === ada ? r.x + r.width - 40 : r.x + 40;
		expect(emptyX < bubble.x || emptyX > bubble.x + bubble.width).toBe(true);
		await page.mouse.move(emptyX, bubble.y + bubble.height / 2);
		await page.waitForTimeout(250);
		await expect(tools).toHaveCSS('opacity', '0');
		// Over the bubble it shows, and it stays while the pointer goes up onto the bar.
		await page.mouse.move(bubble.x + bubble.width / 2, bubble.y + bubble.height / 2);
		await expect(tools).toHaveCSS('opacity', '1');
		const b = (await tools.boundingBox())!;
		await page.mouse.move(b.x + b.width / 2, bubble.y + 2, { steps: 5 });
		await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, { steps: 5 });
		await expect(tools).toHaveCSS('opacity', '1');
		await page.mouse.move(emptyX, r.y + r.height / 2);
		await expect(tools).toHaveCSS('opacity', '0');
	}
});

test.describe('composer size', () => {
	test.use({ viewport: { width: 375, height: 740 } });

	test('the composer is one line tall, grows with its text to about six lines, and its send button stays on the last line', async ({ page }) => {
		await page.goto('/chat');
		const field = note(page);
		const composer = page.locator('.composer');
		const send = composer.getByRole('button', { name: 'Send' });
		await field.scrollIntoViewIfNeeded();
		const one = (await field.boundingBox())!;
		const button = (await send.boundingBox())!;
		// As tall as the send button beside it.
		expect(Math.round(one.height)).toBe(36);
		expect(Math.round(button.height)).toBe(36);
		expect(Math.round(button.y + button.height)).toBe(Math.round(one.y + one.height));
		// The placeholder is one line, cut off with an ellipsis, and doesn't make the field taller.
		const ph = composer.locator('.placeholder');
		await expect(ph).toHaveText('Write a note: @ for people, # for channels, : for emoji');
		const p = await ph.evaluate((el) => ({ h: el.getBoundingClientRect().height, cut: el.scrollWidth > el.clientWidth, overflow: getComputedStyle(el).textOverflow }));
		expect(p.h).toBeLessThanOrEqual(22);
		expect(p.cut).toBe(true);
		expect(p.overflow).toBe('ellipsis');
		await expect(field).toHaveAttribute('aria-placeholder', 'Write a note: @ for people, # for channels, : for emoji');

		// It grows a line at a time, with the button on the last line.
		await field.fill('One\ntwo\nthree');
		await expect(ph).toHaveCount(0);
		const three = (await field.boundingBox())!;
		expect(Math.round(three.height)).toBe(36 + 2 * 21);
		const b3 = (await send.boundingBox())!;
		expect(Math.round(b3.y + b3.height)).toBe(Math.round(three.y + three.height));

		// Up to about six lines (9rem), then it scrolls.
		await field.fill(Array.from({ length: 12 }, (_, i) => `Line ${i + 1}`).join('\n'));
		const tall = (await field.boundingBox())!;
		expect(Math.round(tall.height)).toBe(144);
		expect(await field.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
		const b12 = (await send.boundingBox())!;
		expect(Math.round(b12.y + b12.height)).toBe(Math.round(tall.y + tall.height));

		// Empty again: one line, and the placeholder is back.
		await field.fill('');
		await expect(ph).toBeVisible();
		expect(Math.round((await field.boundingBox())!.height)).toBe(36);
	});
});

// The last six messages of the gallery's thread are two minutes apart: a quick exchange.
const exchange = ['Let’s talk about it at standup.', 'Agreed, that was the slow part.', 'This message was deleted.', 'I’ll keep an eye on the error rate.', 'Sounds good. Who is on call tonight?'];
const rowOf = (page: Page, text: string) => thread(page).locator('[data-tern-chat]').filter({ hasText: text }).last();

test('a quick exchange shows one time, under its last message; each message keeps its time for screen readers', async ({ page }) => {
	await page.goto('/chat');
	for (const text of exchange.slice(0, -1)) await expect(rowOf(page, text).locator('.meta')).toHaveCount(0);
	const last = rowOf(page, exchange.at(-1)!);
	await expect(last.locator('.meta time')).toHaveText(/^\d{1,2}:\d{2}/);
	// Screen readers hear the author and time of each message, shown or not.
	await expect(rowOf(page, 'Agreed, that was the slow part.').locator('.bubble')).toContainText(/Grace Hopper, \d{1,2}:\d{2}.*:/);
	await expect(rowOf(page, 'I’ll keep an eye on the error rate.').locator('.bubble')).toContainText(/You, \d{1,2}:\d{2}.*:/);
	// The avatar of a group's last message sits by the bubble when no time is under it.
	const row = rowOf(page, 'Agreed, that was the slow part.');
	const face = (await row.locator('.avatar').boundingBox())!;
	const bubble = (await row.locator('.bubble').boundingBox())!;
	expect(Math.abs(face.y + face.height - (bubble.y + bubble.height))).toBeLessThanOrEqual(1);
});

test('hovering a bubble shows its time beside it', async ({ page }) => {
	await page.goto('/chat');
	const row = rowOf(page, 'Agreed, that was the slow part.');
	const when = row.locator('.when');
	await expect(when).toBeHidden();
	await row.locator('.bubble').hover();
	await expect(when).toBeVisible();
	await expect(when).toHaveText(/^\d{1,2}:\d{2}/);
	// Beside the bubble, at its inner side, not over it.
	const w = (await when.boundingBox())!;
	const b = (await row.locator('.bubble').boundingBox())!;
	expect(w.x).toBeGreaterThanOrEqual(b.x + b.width - 1);
	// The row's own side: mine are at the end, so their time is before the bubble.
	const mineRow = rowOf(page, 'I’ll keep an eye on the error rate.');
	await mineRow.locator('.bubble').hover();
	const mw = (await mineRow.locator('.when').boundingBox())!;
	const mb = (await mineRow.locator('.bubble').boundingBox())!;
	expect(mw.x + mw.width).toBeLessThanOrEqual(mb.x + 1);
	await expect(mineRow.locator('.when')).toHaveCSS('opacity', '1');
});

test('times="group" and times="every" show more times', async ({ page }) => {
	await page.goto('/chat?times=group');
	// Each of the exchange's messages is a group of its own: each shows its time.
	for (const text of exchange) await expect(rowOf(page, text).locator('.meta time')).toHaveCount(1);
	await page.goto('/chat?times=every');
	const rows = thread(page).locator('[data-tern-chat]');
	await expect(rows.first()).toBeVisible();
	expect(await rows.count()).toBe(await thread(page).locator('[data-tern-chat] .meta time').count());
});

test('a reaction chip is not cut off: it lies inside its row and below the bubble', async ({ page }) => {
	await page.goto('/chat');
	const row = rowOf(page, 'Sounds good. Who is on call tonight?');
	const chip = row.getByRole('button', { name: /^👍/ });
	const c = (await chip.boundingBox())!;
	const r = (await row.boundingBox())!;
	const b = (await row.locator('.bubble').boundingBox())!;
	const list = (await thread(page).boundingBox())!;
	expect(c.y).toBeGreaterThanOrEqual(r.y);
	expect(c.y + c.height).toBeLessThanOrEqual(r.y + r.height);
	expect(c.y).toBeGreaterThanOrEqual(b.y + b.height);
	expect(c.y).toBeGreaterThanOrEqual(list.y);
	// Its emoji fits in it, too.
	const e = await chip.locator('span').first().evaluate((el) => {
		const r = el.getBoundingClientRect();
		const p = el.parentElement!.getBoundingClientRect();
		return { top: r.top - p.top, bottom: p.bottom - r.bottom };
	});
	expect(e.top).toBeGreaterThanOrEqual(0);
	expect(e.bottom).toBeGreaterThanOrEqual(0);
});

test.describe('touch: times and reactions', () => {
	test.use({ hasTouch: true, viewport: { width: 375, height: 740 } });

	test('a tap on a bubble shows its time, and another hides it; no add-reaction button is drawn', async ({ page }) => {
		await page.goto('/chat');
		const row = rowOf(page, 'Agreed, that was the slow part.');
		await row.scrollIntoViewIfNeeded();
		await expect(row.locator('.meta')).toHaveCount(0);
		await row.locator('.bubble .text').tap();
		await expect(row.locator('.meta time')).toBeVisible();
		await row.locator('.bubble .text').tap();
		await expect(row.locator('.meta')).toHaveCount(0);
		// The long-press menu adds reactions: the add button is kept for screen readers only.
		const last = rowOf(page, 'Sounds good. Who is on call tonight?');
		const add = last.getByRole('button', { name: 'Add a reaction', exact: true });
		await expect(add).toHaveCount(1);
		expect((await add.boundingBox())!.width).toBeLessThanOrEqual(1);
		// No hover time on touch screens.
		await expect(row.locator('.when')).toBeHidden();
	});
});

test('a pointer keeps the add-reaction button by the reactions', async ({ page }) => {
	await page.goto('/chat');
	const add = rowOf(page, 'Sounds good. Who is on call tonight?').getByRole('button', { name: 'Add a reaction', exact: true });
	await expect(add).toBeVisible();
	expect((await add.boundingBox())!.width).toBeGreaterThan(20);
});

for (const width of [375, 1000]) {
	test.describe(`hard cases at ${width}px`, () => {
		test.use({ viewport: { width, height: 900 } });

		test('long words, a URL, code, a file and many reactions don’t make the thread scroll sideways', async ({ page }) => {
			await page.goto('/chat/edge');
			const list = page.getByRole('region', { name: 'Edge cases' });
			await expect(list.locator('[data-tern-chat]').first()).toBeVisible();
			const w = await list.evaluate((el) => {
				const box = el.getBoundingClientRect();
				const out = [...el.querySelectorAll('.stack, .bubble, .quote, .reactions, .author')].filter((e) => {
					const r = e.getBoundingClientRect();
					return r.width > 0 && (r.left < box.left - 0.5 || r.right > box.right + 0.5);
				});
				return { scroll: el.scrollWidth, client: el.clientWidth, out: out.map((e) => e.className) };
			});
			expect(w.scroll).toBe(w.client);
			expect(w.out).toEqual([]);
			expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
		});

		test('the Latest messages button is a strip across the thread’s foot, over the bubbles and above the composer', async ({ page }) => {
			await page.goto('/chat/edge');
			await page.getByRole('button', { name: 'Show the Latest button' }).click();
			const jump = page.getByRole('button', { name: 'Latest messages' });
			await expect(jump).toBeVisible();
			const b = (await jump.boundingBox())!;
			// At the list's foot, across its width, and not over the composer.
			const list = (await page.getByRole('region', { name: 'Edge cases' }).boundingBox())!;
			const bar = (await page.locator('.jumpbar').boundingBox())!;
			const field = (await page.getByRole('textbox').boundingBox())!;
			expect(Math.round(bar.y + bar.height)).toBe(Math.round(list.y + list.height));
			expect(Math.round(bar.width)).toBe(Math.round(list.width));
			expect(field.y).toBeGreaterThanOrEqual(bar.y + bar.height);
			// And the field is still the field.
			await page.getByRole('textbox').click();
			await expect(page.getByRole('textbox')).toBeFocused();
			// What a tap at the button's points reaches: the button, not a bubble under it.
			for (const [x, y] of [
				[b.x + 4, b.y + b.height / 2],
				[b.x + b.width / 2, b.y + 3],
				[b.x + b.width - 4, b.y + b.height / 2]
			]) {
				expect(await page.evaluate(([x, y]) => !!document.elementFromPoint(x!, y!)?.closest('.jump'), [x, y])).toBe(true);
			}
		});

		test(width < 640 ? 'is edge to edge on a phone' : 'has its border and corners on a wider screen', async ({ page }) => {
			await page.goto('/chat/edge');
			const chat = page.locator('.tern-chat');
			const s = await chat.evaluate((el) => {
				const c = getComputedStyle(el);
				const r = el.getBoundingClientRect();
				return { border: c.borderLeftWidth, radius: c.borderTopLeftRadius, left: r.left, right: r.right };
			});
			if (width < 640) {
				expect(s).toEqual({ border: '0px', radius: '0px', left: 0, right: width });
			} else {
				expect(s.border).toBe('1px');
				expect(s.radius).not.toBe('0px');
			}
		});
	});
}
