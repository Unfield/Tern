import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

const to = (page: Page) => page.getByRole('combobox', { name: 'To' });
const reviewers = (page: Page) => page.getByRole('combobox', { name: 'Reviewers' });
/** The picker whose field is labelled name. */
const picker = (page: Page, name: string) => page.locator('.tern-multicombobox').filter({ has: page.getByRole('combobox', { name }) });
/** Its chips: the chosen people's names. */
const chips = (page: Page, name: string) => picker(page, name).getByRole('list', { name: 'Chosen' }).getByRole('listitem').locator('.chip-label');

test.beforeEach(async ({ page }) => {
	await page.goto('/people');
	await expect(to(page)).toBeVisible();
});

test('typing searches the endpoint, and arrow keys and Enter pick', async ({ page }) => {
	const searched: string[] = [];
	page.on('request', (r) => r.url().includes('/api/people') && searched.push(new URL(r.url()).searchParams.get('q') ?? ''));
	await to(page).click();
	await to(page).pressSequentially('ada');
	const list = page.getByRole('listbox', { name: 'To' });
	await expect(list.getByRole('option')).toHaveText([/Ada Lovelace/]);
	expect(searched.at(-1)).toBe('ada');
	await expect(list.getByRole('option').first()).toContainText('@ada:example.org');
	await to(page).press('Enter');
	await expect(page.getByTestId('to')).toHaveText('To: grace, ada');
	// The text clears and the list stays open for the next pick, without the chosen ones.
	await expect(to(page)).toHaveValue('');
	await expect(to(page)).toHaveAttribute('aria-expanded', 'true');
	await expect(list.getByRole('option').first()).toBeVisible();
	await expect(list.getByRole('option', { name: /Ada Lovelace/ })).toHaveCount(0);
	await expect(list.getByRole('option', { name: /Grace Hopper/ })).toHaveCount(0);
	// ArrowDown moves to the second option.
	const second = (await list.getByRole('option').nth(1).locator('.label').innerText()).trim();
	await to(page).press('ArrowDown');
	await expect(to(page)).toHaveAttribute('aria-activedescendant', (await list.getByRole('option').nth(1).getAttribute('id'))!);
	await to(page).press('Enter');
	await expect(chips(page, 'To')).toHaveText(['Grace Hopper', 'Ada Lovelace', second]);
	// Added and removed people are announced.
	await expect(page.getByRole('status').filter({ hasText: `Added ${second}` })).toBeAttached();
	// Escape closes the list.
	await to(page).press('Escape');
	await expect(to(page)).toHaveAttribute('aria-expanded', 'false');
});

test('a chip keeps its label, and its × removes it', async ({ page }) => {
	// Grace came from selected, before any search.
	await expect(chips(page, 'To')).toHaveText(['Grace Hopper']);
	await to(page).click();
	await to(page).pressSequentially('lin');
	await page.getByRole('option', { name: /Linus Torvalds/ }).click();
	await expect(to(page)).toBeFocused();
	// A new search drops Linus from the results; his chip keeps its name.
	await to(page).pressSequentially('ken');
	await expect(page.getByRole('option')).toHaveText([/Ken Thompson/]);
	await expect(chips(page, 'To')).toHaveText(['Grace Hopper', 'Linus Torvalds']);
	await page.getByRole('button', { name: 'Remove Grace Hopper' }).click();
	await expect(chips(page, 'To')).toHaveText(['Linus Torvalds']);
	await expect(page.getByTestId('to')).toHaveText('To: linus');
	await expect(to(page)).toBeFocused();
	await expect(page.getByRole('status').filter({ hasText: 'Removed Grace Hopper' })).toBeAttached();
});

test('Backspace in the empty field reaches the last chip, then removes it', async ({ page }) => {
	await page.getByTestId('set-to').click();
	await expect(chips(page, 'To')).toHaveText(['Ada Lovelace', 'Linus Torvalds']);
	await to(page).focus();
	// Text in the field: Backspace deletes text, not chips.
	await to(page).pressSequentially('x');
	await to(page).press('Backspace');
	await expect(to(page)).toHaveValue('');
	await expect(chips(page, 'To')).toHaveCount(2);
	// First press: focus on the last chip's remove button.
	await to(page).press('Backspace');
	const linus = page.getByRole('button', { name: 'Remove Linus Torvalds' });
	await expect(linus).toBeFocused();
	await expect(chips(page, 'To')).toHaveCount(2);
	// Second press removes it and goes back to the field.
	await page.keyboard.press('Backspace');
	await expect(chips(page, 'To')).toHaveText(['Ada Lovelace']);
	await expect(to(page)).toBeFocused();
	// Left and Right move among the chips and back to the field.
	await page.getByTestId('set-to').click();
	await to(page).focus();
	await to(page).press('ArrowLeft');
	await expect(page.getByRole('button', { name: 'Remove Linus Torvalds' })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(page.getByRole('button', { name: 'Remove Ada Lovelace' })).toBeFocused();
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await expect(to(page)).toBeFocused();
	// Typing on a chip types into the field.
	await to(page).press('ArrowLeft');
	await page.keyboard.type('k');
	await expect(to(page)).toBeFocused();
	await expect(to(page)).toHaveValue('k');
});

test('max stops offering options and says so', async ({ page }) => {
	await reviewers(page).click();
	const list = page.getByRole('listbox', { name: 'Reviewers' });
	await expect(list.getByRole('option')).toHaveCount(5);
	await reviewers(page).pressSequentially('tur');
	await expect(list.getByRole('option')).toHaveText([/Alan Turing/]);
	await reviewers(page).press('Enter');
	await reviewers(page).press('Enter');
	await expect(page.getByTestId('reviewers')).toHaveText('Reviewers: alan, ada');
	await expect(list.getByRole('option')).toHaveCount(0);
	await expect(list).toContainText('You can choose up to 2.');
	await expect(reviewers(page)).toHaveAttribute('readonly', '');
	// Removing one offers options again.
	await page.getByRole('button', { name: 'Remove Ada Lovelace' }).click();
	await expect(reviewers(page)).toBeFocused();
	await expect(list.getByRole('option')).toHaveCount(4);
});

test('bind:value works both ways', async ({ page }) => {
	await page.getByTestId('set-to').click();
	await expect(chips(page, 'To')).toHaveText(['Ada Lovelace', 'Linus Torvalds']);
	await page.getByTestId('clear-to').click();
	await expect(chips(page, 'To')).toHaveCount(0);
	await expect(to(page)).toHaveAttribute('placeholder', 'Search people');
	await to(page).click();
	await to(page).pressSequentially('radia');
	await expect(page.getByRole('option')).toHaveText([/Radia Perlman/]);
	await to(page).press('Enter');
	await expect(page.getByTestId('to')).toHaveText('To: radia');
	// The hidden inputs post each value.
	await expect(page.locator('input[type=hidden][name=to]')).toHaveCount(1);
	await expect(page.locator('input[type=hidden][name=to]')).toHaveValue('radia');
});

for (const theme of ['light', 'dark'] as const) {
	test(`the page passes axe in ${theme} mode, with a list open and chips`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/people');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
		await to(page).click();
		await to(page).pressSequentially('a');
		await expect(page.getByRole('listbox', { name: 'To' }).getByRole('option').first()).toBeVisible();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.getByTestId('open-new-chat').click();
		await expect(page.getByRole('dialog', { name: 'New chat' }).getByRole('option').first()).toBeVisible();
		await audit(page);
	});
}

test('a hotkey fires outside fields and not inside them', async ({ page }) => {
	const dialog = page.getByRole('dialog', { name: 'New chat' });
	await page.locator('h1').click();
	await page.keyboard.press('c');
	await expect(dialog).toBeVisible();
	await expect(page.getByTestId('shortcuts')).toHaveText('Shortcut used 1 time');
	// In the sheet's field, C is typed.
	await expect(dialog.getByRole('combobox', { name: 'People' })).toBeFocused();
	await page.keyboard.type('c');
	await expect(dialog.getByRole('combobox', { name: 'People' })).toHaveValue('c');
	await expect(page.getByTestId('shortcuts')).toHaveText('Shortcut used 1 time');
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();

	await page.getByTestId('notes').fill('');
	await page.getByTestId('notes').pressSequentially('cc');
	await expect(page.getByTestId('notes')).toHaveValue('cc');
	await expect(dialog).toBeHidden();
	await expect(page.getByTestId('shortcuts')).toHaveText('Shortcut used 1 time');
	// A combo with mod and alt fires even in a field.
	// mod is ⌘ where the browser says it runs on an Apple device, as hotkey decides.
	const apple = await page.evaluate(() => {
		const nav = navigator as Navigator & { userAgentData?: { platform?: string } };
		return /mac|iphone|ipad|ipod/i.test(nav.userAgentData?.platform || nav.platform || nav.userAgent || '');
	});
	await page.getByTestId('notes').press(apple ? 'Meta+Alt+KeyN' : 'Control+Alt+KeyN');
	await expect(dialog).toBeVisible();
	await expect(page.getByTestId('shortcuts')).toHaveText('Shortcut used 2 times');
});

test.describe('on a phone', () => {
	test.use({ viewport: { width: 375, height: 812 }, hasTouch: true });

	test('the pickers fit, and in a sheet the list fills it under the field', async ({ page }) => {
		const width = await page.evaluate(() => document.documentElement.scrollWidth);
		expect(width).toBeLessThanOrEqual(375);
		await page.getByTestId('set-to').click();
		const field = to(page);
		const box = (await picker(page, 'To').locator('.box').boundingBox())!;
		expect(box.x + box.width).toBeLessThanOrEqual(375);
		await field.tap();
		await expect(page.getByRole('listbox', { name: 'To' })).toBeVisible();
		const list = (await page.getByRole('listbox', { name: 'To' }).boundingBox())!;
		expect(list.x).toBeGreaterThanOrEqual(0);
		expect(list.x + list.width).toBeLessThanOrEqual(375);

		await page.keyboard.press('Escape');
		await page.getByTestId('open-new-chat').tap();
		const dialog = page.getByRole('dialog', { name: 'New chat' });
		const input = dialog.getByRole('combobox', { name: 'People' });
		const sheetList = dialog.getByRole('listbox', { name: 'People' });
		await expect(sheetList.getByRole('option')).toHaveCount(9);
		// In the flow, not a popover, and always open.
		await expect(sheetList).not.toHaveAttribute('popover');
		await expect(input).toHaveAttribute('aria-expanded', 'true');
		const f = (await dialog.locator('.box').boundingBox())!;
		const l = (await sheetList.boundingBox())!;
		const footer = (await dialog.getByRole('button', { name: 'Start chat' }).boundingBox())!;
		expect(l.y).toBeGreaterThanOrEqual(f.y + f.height);
		expect(l.width).toBeGreaterThan(300);
		// It fills the sheet down to the footer, and scrolls inside.
		expect(footer.y - (l.y + l.height)).toBeLessThan(40);
		expect(await sheetList.evaluate((e) => e.scrollHeight > e.clientHeight)).toBe(true);
		// Tapping people adds them as chips, and the list stays.
		await sheetList.getByRole('option', { name: /Alan Turing/ }).tap();
		await sheetList.getByRole('option', { name: /Ken Thompson/ }).tap();
		await expect(chips(page, 'People')).toHaveText(['Alan Turing', 'Ken Thompson']);
		await expect(sheetList.getByRole('option')).toHaveCount(7);
		await input.pressSequentially('rad');
		await expect(sheetList.getByRole('option')).toHaveText([/Radia Perlman/]);
		// Escape clears the text first, and only then closes the sheet.
		await input.press('Escape');
		await expect(input).toHaveValue('');
		await expect(dialog).toBeVisible();
		await dialog.getByRole('button', { name: 'Start chat' }).tap();
		await expect(page.getByTestId('started')).toHaveText('Chat started with 2 people.');
	});
});
