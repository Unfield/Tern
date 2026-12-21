import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

// The data's chunks, emoji-en-[hash].js and emoji-de-[hash].js.
const data = (url: string) => /\/emoji-(en|de)[-.]/.test(url);

const picker = (page: Page) => page.getByRole('dialog', { name: 'Emoji' });
const search = (page: Page) => picker(page).getByRole('searchbox', { name: 'Search emoji' });

async function open(page: Page) {
	await page.getByRole('button', { name: 'Pick an emoji' }).click();
	await expect(search(page)).toBeFocused();
	// The grid shows once the data is in.
	await expect(picker(page).getByRole('grid')).toBeVisible();
}

test('loads the emoji data only when a picker opens', async ({ page }) => {
	const requested: string[] = [];
	page.on('request', (r) => data(r.url()) && requested.push(r.url()));
	await page.goto('/emoji');
	await expect(page.getByRole('button', { name: 'Pick an emoji' })).toBeVisible();
	// The embedded picker is below the fold; the thread and composer pickers are closed.
	await page.waitForLoadState('networkidle');
	expect(requested).toEqual([]);
	await open(page);
	expect(requested.length).toBe(1);
	expect(requested[0]).toMatch(/emoji-en/);
});

test('searches by name, tag and shortcode', async ({ page }) => {
	await page.goto('/emoji');
	await open(page);
	await search(page).fill('pizza');
	await expect(picker(page).getByRole('gridcell').first().getByRole('button')).toHaveAccessibleName('pizza');
	await expect(picker(page).getByRole('status')).toHaveText(/^\d+ emoji$/);
	await search(page).fill(':+1:');
	await expect(picker(page).getByRole('gridcell').first().getByRole('button')).toHaveAccessibleName('thumbs up');
	await search(page).fill('xyzzy');
	await expect(picker(page)).toContainText('No emoji found');
	// Escape clears the search first, then closes.
	await search(page).press('Escape');
	await expect(search(page)).toHaveValue('');
	await expect(picker(page).getByRole('tab', { name: 'Smileys & emotion' })).toHaveAttribute('aria-selected', 'true');
	await search(page).press('Escape');
	await expect(picker(page)).toBeHidden();
	await expect(page.getByRole('button', { name: 'Pick an emoji' })).toBeFocused();
});

test('works with the keyboard: tabs, arrow keys in the grid and Enter', async ({ page }) => {
	await page.goto('/emoji');
	await page.getByRole('button', { name: 'Pick an emoji' }).focus();
	await page.keyboard.press('Enter');
	await expect(search(page)).toBeFocused();
	await expect(picker(page).getByRole('grid')).toBeVisible();
	await page.keyboard.press('Tab');
	const smileys = picker(page).getByRole('tab', { name: 'Smileys & emotion' });
	await expect(smileys).toBeFocused();
	await page.keyboard.press('ArrowRight');
	const people = picker(page).getByRole('tab', { name: 'People & body' });
	await expect(people).toBeFocused();
	await expect(people).toHaveAttribute('aria-selected', 'true');
	await expect(picker(page).getByRole('grid')).toHaveAccessibleName('People & body');
	await page.keyboard.press('Tab');
	await expect(picker(page).getByRole('button', { name: 'waving hand' })).toBeFocused();
	await page.keyboard.press('ArrowRight');
	await expect(picker(page).getByRole('button', { name: 'raised back of hand' })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await page.keyboard.press('ArrowDown');
	// Eight to a row.
	const ninth = picker(page).getByRole('row').nth(1).getByRole('button').first();
	await expect(ninth).toBeFocused();
	const name = await ninth.getAttribute('aria-label');
	const emoji = (await ninth.textContent())!.trim();
	expect(name).toBeTruthy();
	await page.keyboard.press('ArrowUp');
	await expect(picker(page).getByRole('button', { name: 'waving hand' })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(picker(page)).toBeHidden();
	await expect(page.getByTestId('picked')).toHaveText(`Picked: ${emoji}`);
	await expect(page.getByRole('button', { name: 'Pick an emoji' })).toBeFocused();
});

test('typing in the grid searches, and Enter in the search picks the first match', async ({ page }) => {
	await page.goto('/emoji');
	await open(page);
	await search(page).press('ArrowDown');
	await expect(picker(page).getByRole('gridcell').first().getByRole('button')).toBeFocused();
	await page.keyboard.type('rocket');
	await expect(search(page)).toBeFocused();
	await expect(search(page)).toHaveValue('rocket');
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('picked')).toHaveText('Picked: 🚀');
});

test('skin tones change the emoji and are remembered', async ({ page }) => {
	await page.goto('/emoji');
	await open(page);
	const tones = picker(page).getByRole('radiogroup', { name: 'Skin tone' });
	await expect(tones.getByRole('radio', { name: 'Default skin tone' })).toHaveAttribute('aria-checked', 'true');
	await tones.getByRole('radio', { name: 'Default skin tone' }).focus();
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await expect(tones.getByRole('radio', { name: 'Medium skin tone' })).toHaveAttribute('aria-checked', 'true');
	await expect(tones.getByRole('radio', { name: 'Medium skin tone' })).toBeFocused();
	await search(page).fill('thumbs up');
	await picker(page).getByRole('button', { name: 'thumbs up' }).click();
	await expect(page.getByTestId('picked')).toHaveText('Picked: 👍🏽');
	await page.reload();
	await open(page);
	await expect(picker(page).getByRole('radio', { name: 'Medium skin tone' })).toHaveAttribute('aria-checked', 'true');
	// Recents hold the emoji without its tone, and show it in the current one.
	await expect(picker(page).getByRole('tab', { name: 'Recently used' })).toHaveAttribute('aria-selected', 'true');
	await expect(picker(page).getByRole('button', { name: 'thumbs up' })).toHaveText('👍🏽');
	expect(await page.evaluate(() => localStorage.getItem('tern.emoji.recent'))).toBe('["👍"]');
});

test('recently used emoji persist across reloads', async ({ page }) => {
	await page.goto('/emoji');
	const embedded = page.getByRole('group', { name: 'Status emoji' });
	await embedded.scrollIntoViewIfNeeded();
	await expect(embedded.getByRole('tab', { name: 'Recently used' })).toHaveCount(0);
	const find = embedded.getByRole('searchbox', { name: 'Search emoji' });
	await find.fill('rocket');
	await embedded.getByRole('button', { name: 'rocket' }).click();
	await find.fill('pizza');
	await embedded.getByRole('button', { name: 'pizza' }).click();
	await expect(page.getByTestId('embedded-picked')).toHaveText('Picked: 🍕');
	await page.reload();
	await embedded.scrollIntoViewIfNeeded();
	const recent = embedded.getByRole('tab', { name: 'Recently used' });
	await expect(recent).toHaveAttribute('aria-selected', 'true');
	await expect(embedded.getByRole('grid', { name: 'Recently used' }).getByRole('button')).toHaveText(['🍕', '🚀']);
	// The other pickers on the page share them.
	await open(page);
	await expect(picker(page).getByRole('grid', { name: 'Recently used' }).getByRole('button')).toHaveText(['🍕', '🚀']);
});

test('inserts at the caret in a composer', async ({ page }) => {
	await page.goto('/emoji');
	const field = page.getByRole('textbox', { name: 'Emoji message' });
	await field.fill('Hello world');
	for (let i = 0; i < 6; i++) await field.press('ArrowLeft');
	await page.getByRole('button', { name: 'Add emoji' }).first().click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('wave');
	await dialog.getByRole('button', { name: 'waving hand' }).click();
	await expect(field).toHaveValue('Hello👋 world');
	await expect(field).toBeFocused();
	await page.keyboard.type('!');
	await expect(field).toHaveValue('Hello👋! world');
});

test('adds a reaction in a chat thread, from the add button and from the More menu', async ({ page }) => {
	await page.goto('/emoji');
	const thread = page.getByRole('region', { name: 'Release' });
	const add = thread.getByRole('button', { name: 'Add a reaction' }).first();
	await add.click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('rocket');
	await dialog.getByRole('button', { name: 'rocket' }).click();
	await expect(dialog).toBeHidden();
	await expect(add).toBeFocused();
	await expect(thread.getByRole('button', { name: /🚀/ })).toHaveAttribute('aria-pressed', 'true');

	// More in the message's action bar: no list of emoji, Add reaction… opens the picker.
	const row = thread.locator('[data-tern-chat]').first();
	await row.locator('.bubble').hover();
	await row.getByRole('toolbar', { name: 'Actions for Ada Lovelace’s message' }).getByRole('button', { name: 'More actions' }).click();
	await expect(page.getByRole('menuitem', { name: 'React', exact: true })).toHaveCount(0);
	await page.getByRole('menuitem', { name: 'Add reaction…' }).click();
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('pizza');
	await dialog.getByRole('button', { name: 'pizza' }).click();
	await expect(thread.getByRole('button', { name: /🍕/ })).toHaveAttribute('aria-pressed', 'true');
});

test('opens from a context menu', async ({ page }) => {
	await page.goto('/emoji');
	await page.getByTestId('emoji-context').focus();
	await page.keyboard.press('Shift+F10');
	// The row of reactions: ArrowLeft from the first wraps to More reactions….
	await expect(page.getByRole('group', { name: 'Reactions' }).getByRole('menuitem', { name: 'React with 👍' })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await page.getByRole('menuitem', { name: 'More reactions…' }).press('Enter');
	const dialog = page.getByRole('dialog', { name: 'React to the message' });
	await expect(dialog.getByRole('searchbox', { name: 'Search emoji' })).toBeFocused();
	await dialog.getByRole('searchbox', { name: 'Search emoji' }).fill('tada');
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('reaction')).toHaveText('Reaction: 🎉');
	await expect(page.getByTestId('emoji-context')).toBeFocused();
});

test.describe('on a phone', () => {
	test.use({ viewport: { width: 375, height: 812 }, hasTouch: true });
	test('opens as a bottom sheet', async ({ page }) => {
		await page.goto('/emoji');
		await page.getByRole('button', { name: 'Pick an emoji' }).click();
		const sheet = page.getByRole('dialog', { name: 'Emoji' });
		await expect(sheet.getByRole('heading', { name: 'Emoji' })).toBeVisible();
		await expect(sheet.getByRole('grid')).toBeVisible();
		const box = (await sheet.locator('.panel').boundingBox())!;
		expect(Math.round(box.y + box.height)).toBe(812);
		expect(Math.round(box.width)).toBe(375);
		await sheet.getByRole('button', { name: 'grinning face', exact: true }).click();
		await expect(sheet).toBeHidden();
		await expect(page.getByTestId('picked')).toHaveText('Picked: 😀');
	});
});

test('a German page names and searches in German, and English still matches', async ({ page, context, baseURL }) => {
	await context.addCookies([{ name: 'locale', value: 'de', url: baseURL! }]);
	const requested: string[] = [];
	page.on('request', (r) => data(r.url()) && requested.push(r.url()));
	await page.goto('/emoji');
	await expect(page.locator('html')).toHaveAttribute('lang', 'de');
	await page.getByRole('button', { name: 'Pick an emoji' }).click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	const find = dialog.getByRole('searchbox', { name: 'Emoji suchen' });
	await expect(find).toBeFocused();
	await expect(dialog.getByRole('tab', { name: 'Smileys & Emotionen' })).toHaveAttribute('aria-selected', 'true');
	await expect(dialog.getByRole('button', { name: 'grinsendes Gesicht', exact: true })).toBeVisible();
	expect(requested.map((u) => u.match(/emoji-(en|de)/)![1]).sort()).toEqual(['de', 'en']);
	await find.fill('Daumen hoch');
	await expect(dialog.getByRole('gridcell').first().getByRole('button')).toHaveAccessibleName('Daumen hoch');
	await find.fill('thumbs up');
	await expect(dialog.getByRole('gridcell').first().getByRole('button')).toHaveAccessibleName('Daumen hoch');
	await find.fill('fröhlich');
	await expect(dialog.getByRole('status')).toContainText('Emoji');
	await find.fill('xyzzy');
	await expect(dialog).toContainText('Kein Emoji gefunden');
});

for (const theme of ['light', 'dark'] as const) {
	test(`passes axe in ${theme} mode, open and embedded`, async ({ page }) => {
		const problems: string[] = [];
		page.on('console', (m) => (m.type() === 'error' || m.type() === 'warning') && problems.push(m.text()));
		page.on('pageerror', (e) => problems.push(e.message));
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/emoji');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await page.getByRole('group', { name: 'Status emoji' }).scrollIntoViewIfNeeded();
		await expect(page.getByRole('group', { name: 'Status emoji' }).getByRole('grid')).toBeVisible();
		await audit(page);
		await page.getByRole('button', { name: 'Pick an emoji' }).scrollIntoViewIfNeeded();
		await open(page);
		await audit(page);
		await search(page).fill('heart');
		await audit(page);
		expect(problems).toEqual([]);
	});
}
