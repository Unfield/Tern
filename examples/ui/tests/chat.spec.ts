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
		await page.getByRole('button', { name: 'Actions for Ada Lovelace’s message' }).last().click();
		await expect(page.getByRole('menu')).toBeVisible();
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
	await expect(thread(page).locator('.flash').locator('[tabindex="-1"]')).toBeFocused();
});

test('a reply to my own message is read out as one, not as “You”', async ({ page }) => {
	await page.goto('/chat');
	const composer = page.getByRole('textbox', { name: 'Message' });
	await page.getByRole('button', { name: 'Actions for your message' }).last().click();
	await page.getByRole('menuitem', { name: 'Reply' }).click();
	await composer.fill('And on the latency.');
	await composer.press('Enter');
	await expect(thread(page).getByRole('button', { name: /^In reply to your message: .*keep an eye on the error rate/ })).toBeVisible();
});

test('reply, react, edit and delete from a message’s menu', async ({ page }) => {
	await page.goto('/chat');
	const list = thread(page);
	const composer = page.getByRole('textbox', { name: 'Message' });

	await page.getByRole('button', { name: 'Actions for Ada Lovelace’s message' }).last().click();
	await page.getByRole('menuitem', { name: 'Reply' }).click();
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
	await page.getByRole('button', { name: 'Actions for your message' }).last().click();
	await page.getByRole('menuitem', { name: 'Edit' }).click();
	await expect(page.getByText('Editing your message')).toBeVisible();
	await expect(composer).toHaveValue('I am, tonight.');
	await composer.press('Escape');
	await expect(page.getByText('Editing your message')).toHaveCount(0);
	await expect(composer).toHaveValue('');
	await page.getByRole('button', { name: 'Actions for your message' }).last().click();
	await page.getByRole('menuitem', { name: 'Edit' }).click();
	await expect(composer).toHaveValue('I am, tonight.');
	await composer.fill('I am, until midnight.');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(list).toContainText('I am, until midnight.(edited)');

	await page.getByRole('button', { name: 'Actions for your message' }).last().click();
	await page.getByRole('menuitem', { name: 'Delete' }).click();
	await expect(list.getByText('This message was deleted.').last()).toBeVisible();
	await expect(list).not.toContainText('I am, until midnight.');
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
