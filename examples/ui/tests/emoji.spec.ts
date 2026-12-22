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

	test('a composer’s sheet closes with its close button and with Escape, and leaves nothing behind', async ({ page }) => {
		await page.goto('/emoji');
		const add = page.getByRole('button', { name: 'Add emoji' }).first();
		const sheet = page.getByRole('dialog', { name: 'Emoji' });
		for (const how of ['button', 'Escape'] as const) {
			await add.click();
			await expect(sheet.getByRole('grid')).toBeVisible();
			if (how === 'button') await sheet.getByRole('button', { name: 'Close', exact: true }).first().click();
			else await page.keyboard.press('Escape');
			await expect(sheet).toBeHidden();
			await expect(add).toHaveAttribute('aria-expanded', 'false');
			// The closed picker draws no emoji: none is in the page or the accessibility tree.
			await expect(page.getByRole('button', { name: 'grinning face', exact: true })).toHaveCount(0);
			await expect(page.locator('dialog[open]')).toHaveCount(0);
		}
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

test('emoji the system can’t draw are left out', async ({ page }) => {
	// A system whose font stops at Emoji 13.1: the canvas check draws Emoji 14 and later as a gray box.
	await page.addInitScript(() => {
		const missing = new Set(['🫠', '🫨', '🙂‍↔️', '🫩', '🫪', '🫫']);
		const proto = CanvasRenderingContext2D.prototype;
		let last = '';
		const fill = proto.fillText;
		proto.fillText = function (text: string, x: number, y: number) {
			last = text;
			return fill.call(this, text, x, y);
		};
		proto.getImageData = function (sx: number, sy: number, w: number, h: number) {
			const data = new Uint8ClampedArray(w * h * 4);
			for (let i = 0; i < data.length; i += 4) {
				// Color where an emoji is drawn, gray where it is missing.
				data[i] = missing.has(last) ? 128 : 250;
				data[i + 1] = missing.has(last) ? 128 : 180;
				data[i + 2] = missing.has(last) ? 128 : 20;
				data[i + 3] = 255;
			}
			return new ImageData(data, w, h);
		};
		proto.measureText = function () {
			return { width: 20 } as TextMetrics;
		};
	});
	await page.goto('/emoji');
	await open(page);
	// 🥲 (Emoji 13) is there; 🫠 (14) isn't, not even by search.
	await expect(picker(page).getByRole('button', { name: 'smiling face with tear', exact: true })).toBeVisible();
	await expect(picker(page).getByRole('button', { name: 'melting face', exact: true })).toHaveCount(0);
	await search(page).fill('melting');
	await expect(picker(page)).toContainText('No emoji found');
});

test('the footer previews the emoji under the pointer on a desktop', async ({ page }) => {
	await page.goto('/emoji');
	await open(page);
	await picker(page).getByRole('button', { name: 'grinning face', exact: true }).hover();
	await expect(picker(page).locator('.footer .preview')).toContainText(':grinning:');
});

test.describe('the footer on a phone', () => {
	test.use({ viewport: { width: 375, height: 812 }, hasTouch: true });
	test('has no preview, only the skin tones', async ({ page }) => {
		await page.goto('/emoji');
		await page.getByRole('button', { name: 'Pick an emoji' }).click();
		const sheet = page.getByRole('dialog', { name: 'Emoji' });
		await expect(sheet.getByRole('grid')).toBeVisible();
		await expect(sheet.getByRole('radiogroup', { name: 'Skin tone' })).toBeVisible();
		await expect(sheet.locator('.footer .preview')).toBeEmpty();
		await expect(sheet).not.toContainText(':grinning:');
	});
});

test('a German page labels the picker in German', async ({ page, context, baseURL }) => {
	await context.addCookies([{ name: 'locale', value: 'de', url: baseURL! }]);
	await page.goto('/emoji');
	await page.getByRole('button', { name: 'Pick an emoji' }).click();
	const dialog = page.getByRole('dialog', { name: 'Emoji' });
	await expect(dialog.getByRole('searchbox', { name: 'Emoji suchen' })).toHaveAttribute('placeholder', 'Emoji suchen');
	await expect(dialog.getByRole('tablist', { name: 'Emoji-Kategorien' })).toBeVisible();
	for (const name of ['Smileys & Emotionen', 'Menschen & Körper', 'Tiere & Natur', 'Essen & Trinken', 'Reisen & Orte', 'Aktivitäten', 'Objekte', 'Symbole', 'Flaggen'])
		await expect(dialog.getByRole('tab', { name })).toBeVisible();
	const tones = dialog.getByRole('radiogroup', { name: 'Hautfarbe' });
	await expect(tones.getByRole('radio', { name: 'Standard-Hautfarbe' })).toBeChecked();
	await expect(tones.getByRole('radio', { name: 'Dunkle Hautfarbe', exact: true })).toBeVisible();
	await dialog.getByRole('searchbox', { name: 'Emoji suchen' }).fill('xyzzy');
	await expect(dialog.getByRole('region', { name: 'Suchergebnisse' })).toContainText('Kein Emoji gefunden');
	await expect(dialog.getByRole('status')).toHaveText('Kein Emoji gefunden');
});
