import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

const ready = (page: Page) => expect(page.locator('.tern-code-editor.ready')).toHaveCount(3);

for (const theme of ['light', 'dark'] as const) {
	test(`the code editor passes axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/editor');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await ready(page);
		await audit(page);
	});
}

test('the label focuses the editor, which edits, highlights and posts the code', async ({ page }) => {
	await page.goto('/editor');
	await ready(page);
	await page.getByText('tern.json', { exact: true }).click();
	const editor = page.getByRole('textbox', { name: 'tern.json' });
	await expect(editor).toBeFocused();
	await expect(editor).toHaveAttribute('aria-describedby', /hint/);
	await expect(editor.locator('.cm-line').first()).toBeVisible();
	// CodeMirror highlights: the property names get a color class.
	expect(await editor.locator('span[class^="ͼ"]').count()).toBeGreaterThan(3);

	await page.keyboard.press('ControlOrMeta+End');
	await page.keyboard.type('\n');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByTestId('posted')).toContainText('Posted');
});

test('problems are marked on their line, and Escape then Tab leaves the editor', async ({ page }) => {
	await page.goto('/editor');
	await ready(page);
	const editor = page.getByRole('textbox', { name: 'tern.json' });
	await editor.click();
	await page.keyboard.press('ControlOrMeta+End');
	await page.keyboard.type(',');
	await expect(page.locator('.tern-code-editor.invalid')).toHaveCount(1);
	await expect(page.locator('.cm-lintRange-error')).toHaveCount(1);
	await expect(page.locator('.tern-code-editor .tern-sr-only li')).toContainText('This is not valid JSON.');

	// Tab indents instead of moving focus …
	await page.keyboard.press('Tab');
	await expect(editor).toBeFocused();
	// … until Escape: then Tab moves on.
	await page.keyboard.press('Escape');
	await page.keyboard.press('Tab');
	await expect(editor).not.toBeFocused();
});

test('search opens with the keyboard and its texts are translated strings', async ({ page }) => {
	await page.goto('/editor');
	await ready(page);
	await page.getByRole('textbox', { name: 'Environment file' }).click();
	await page.keyboard.press('ControlOrMeta+f');
	const find = page.getByRole('textbox', { name: 'Find' });
	await expect(find).toBeFocused();
	await page.keyboard.type('fra');
	await page.keyboard.press('Enter');
	await expect(page.locator('.cm-searchMatch-selected')).toHaveCount(1);
	await page.keyboard.press('Escape');
	await expect(find).toHaveCount(0);
});

test('read-only editors can be read and selected but not changed', async ({ page }) => {
	await page.goto('/editor');
	await ready(page);
	const query = page.getByRole('textbox', { name: 'Query' });
	await expect(query).toHaveAttribute('contenteditable', 'false');
});

test('without JavaScript the editor is a textarea that posts', async ({ browser }) => {
	const context = await browser.newContext({ javaScriptEnabled: false });
	const page = await context.newPage();
	await page.goto('/editor');
	const area = page.getByRole('textbox', { name: 'tern.json' });
	await expect(area).toBeVisible();
	await expect(area).toHaveJSProperty('tagName', 'TEXTAREA');
	await expect(area).toHaveValue(/"provider": "acme"/);
	await context.close();
});
