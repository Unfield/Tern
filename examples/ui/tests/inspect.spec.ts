import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`inspect components pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/inspect');
		if (theme === 'dark') await page.getByTestId('theme').click();
		// With a row focused, its copy buttons, and a span chosen, its details.
		await page.getByRole('treeitem', { name: 'id: "dep_4f2a9c"', exact: true }).focus();
		await page.getByRole('treeitem', { name: /^SELECT items,/ }).click();
		await page.getByRole('textbox', { name: 'Command' }).fill('help');
		await page.getByRole('textbox', { name: 'Command' }).press('Enter');
		await audit(page);
	});
}

test('the JSON tree opens with the arrow keys and pages long arrays', async ({ page }) => {
	await page.goto('/inspect');
	const tree = page.getByRole('tree', { name: 'Deployment' });
	const build = tree.getByRole('treeitem', { name: 'build: { 3 keys }', exact: true });
	await expect(build).toHaveAttribute('aria-expanded', 'true');
	await expect(tree.getByRole('treeitem', { name: 'duration: 38.2', exact: true })).toBeVisible();
	await expect(tree.getByRole('treeitem', { name: '"created at": "2026-12-01T14:02:11Z"', exact: true })).toBeVisible();
	await expect(tree.getByRole('treeitem', { name: 'domain: null', exact: true })).toBeVisible();

	await build.focus();
	await page.keyboard.press('ArrowLeft');
	await expect(build).toHaveAttribute('aria-expanded', 'false');
	await expect(tree.getByRole('treeitem', { name: 'duration: 38.2', exact: true })).toHaveCount(0);
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await expect(tree.getByRole('treeitem', { name: 'duration: 38.2', exact: true })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(build).toBeFocused();
	await page.keyboard.press('Home');
	await expect(tree.getByRole('treeitem', { name: 'id: "dep_4f2a9c"', exact: true })).toBeFocused();

	const items = tree.getByRole('treeitem', { name: 'items: [ 150 items ]', exact: true });
	await expect(tree.locator('[aria-level="2"][aria-setsize="101"]')).toHaveCount(101);
	await tree.getByRole('treeitem', { name: 'Show 50 more', exact: true }).click();
	await expect(tree.getByRole('treeitem', { name: '100: { 3 keys }', exact: true })).toBeFocused();
	await expect(tree.getByRole('treeitem', { name: '149: { 3 keys }', exact: true })).toBeVisible();
	await expect(tree.getByRole('treeitem', { name: /^Show/ })).toHaveCount(0);

	await page.getByRole('button', { name: 'Collapse all' }).click();
	await expect(items).toHaveAttribute('aria-expanded', 'false');
	await expect(build).toHaveAttribute('aria-expanded', 'false');
	await page.getByRole('button', { name: 'Expand all' }).click();
	await expect(tree.getByRole('treeitem', { name: 'hit: true', exact: true })).toBeVisible();
});

test('a JSON row copies its value and its path', async ({ page, context }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/inspect');
	const tree = page.getByRole('tree', { name: 'Deployment' });
	const first = tree.getByRole('treeitem', { name: '0: { 3 keys }', exact: true });
	// A click opens it, and ArrowRight moves into it.
	await first.click();
	await expect(first).toHaveAttribute('aria-expanded', 'true');
	await page.keyboard.press('ArrowRight');
	const id = tree.getByRole('treeitem', { name: 'id: 1', exact: true });
	await expect(id).toBeFocused();
	await id.getByRole('button', { name: 'Copy path' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('$.items[0].id');

	// Hovering a row shows its buttons too.
	const created = tree.getByRole('treeitem', { name: /^"created at"/ });
	await created.hover();
	await created.getByRole('button', { name: 'Copy path' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('$["created at"]');
	await created.getByRole('button', { name: 'Copy value' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('2026-12-01T14:02:11Z');
	// Copying doesn't open or close a row.
	const cache = tree.getByRole('treeitem', { name: 'cache: { 2 keys }', exact: true });
	await cache.hover();
	await cache.getByRole('button', { name: 'Copy value' }).click();
	await expect(cache).toHaveAttribute('aria-expanded', 'false');
	expect(JSON.parse(await page.evaluate(() => navigator.clipboard.readText()))).toEqual({ hit: true, size: 48213 });
});

test('the waterfall nests spans, chooses one and shows its attributes', async ({ page }) => {
	await page.goto('/inspect');
	const tree = page.getByRole('tree', { name: 'Trace of GET /items' });
	const root = tree.getByRole('treeitem', { name: 'GET /items, web, 120 ms, starts at 0 ms', exact: true });
	await expect(root).toHaveAttribute('aria-level', '1');
	const db = tree.getByRole('treeitem', { name: 'SELECT items, postgres, error, 42 ms, starts at 13 ms', exact: true });
	await expect(db).toHaveAttribute('aria-level', '3');
	await expect(db).toContainText('postgres');
	await expect(db).toContainText('error');
	await expect(page.getByText('Choose a span to see its attributes.')).toBeVisible();

	await db.click();
	await expect(page.getByTestId('span')).toHaveText('db');
	await expect(db).toHaveAttribute('aria-selected', 'true');
	const detail = page.getByRole('region', { name: 'SELECT items' });
	await expect(detail).toContainText('SELECT * FROM items LIMIT $1');
	await expect(detail).toContainText('postgres');

	await root.focus();
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('ArrowDown');
	const api = tree.getByRole('treeitem', { name: /^items\.List,/ });
	await expect(api).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('span')).toHaveText('api');
	await expect(page.getByRole('region', { name: 'items.List' })).toContainText('items.limit');
	await page.keyboard.press('ArrowLeft');
	await expect(api).toHaveAttribute('aria-expanded', 'false');
	await expect(db).toHaveCount(0);
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await expect(tree.getByRole('treeitem', { name: /^GET items:list,/ })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(api).toBeFocused();
});

test('snippets share the chosen variant, on the page and across visits', async ({ page, context }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/inspect');
	const lists = page.getByRole('tablist', { name: 'Package manager' });
	await expect(lists).toHaveCount(2);
	const panels = page.getByRole('tabpanel');
	await expect(panels.nth(0)).toContainText('pnpm add @ternkit/tern');

	await lists.nth(0).getByRole('tab', { name: 'npm', exact: true }).click();
	await expect(panels.nth(0)).toContainText('npm install @ternkit/tern');
	await expect(panels.nth(1)).toContainText('npm create tern@latest my-app');
	await expect(lists.nth(1).getByRole('tab', { name: 'npm', exact: true })).toHaveAttribute('aria-selected', 'true');

	await page.getByRole('tab', { name: 'npm', exact: true }).nth(1).focus();
	await page.keyboard.press('ArrowRight');
	await expect(lists.nth(1).getByRole('tab', { name: 'bun', exact: true })).toBeFocused();
	await expect(panels.nth(0)).toContainText('bun add @ternkit/tern');

	// The prompt is not copied.
	await panels.nth(0).getByRole('button', { name: 'Copy command' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('bun add @ternkit/tern');

	await page.reload();
	await expect(page.getByRole('tabpanel').nth(1)).toContainText('bun create tern my-app');

	// The long one scrolls, so it takes focus.
	const long = page.getByRole('group', { name: 'Command' });
	await expect(long).toHaveAttribute('tabindex', '0');
	await expect(long).toContainText('go tool tern deploy production');
});

test('the terminal runs commands, streams output, keeps history and cancels', async ({ page }) => {
	await page.goto('/inspect');
	const input = page.getByRole('textbox', { name: 'Command' });
	const log = page.getByRole('log', { name: 'Console' });
	await expect(log).toContainText('Type help to see the commands.');

	await input.fill('echo hello there');
	await input.press('Enter');
	await expect(log).toContainText('hello there');
	await expect(input).toHaveValue('');

	await input.fill('nope');
	await input.press('Enter');
	await expect(log).toContainText('nope: command not found');

	await input.press('ArrowUp');
	await expect(input).toHaveValue('nope');
	await input.press('ArrowUp');
	await expect(input).toHaveValue('echo hello there');
	await input.press('ArrowDown');
	await input.press('ArrowDown');
	await expect(input).toHaveValue('');

	await input.fill('build');
	await input.press('Enter');
	await expect(input).toHaveAttribute('readonly', '');
	await expect(page.getByRole('status').filter({ hasText: 'Running…' })).toHaveCount(1);
	await expect(log).toContainText('64 modules transformed');
	await expect(log).toContainText('✓ built in 0.6s');
	await expect(input).not.toHaveAttribute('readonly', '');

	await input.fill('watch');
	await input.press('Enter');
	await expect(log).toContainText('/health 200 2ms');
	await input.press('Control+c');
	await expect(page.getByTestId('cancelled')).toHaveText('1');
	await expect(log).toContainText('^C');
	await expect(input).not.toHaveAttribute('readonly', '');
	const count = await log.locator('.ln').count();
	await page.waitForTimeout(500);
	expect(await log.locator('.ln').count()).toBe(count);

	await input.fill('fail');
	await input.press('Enter');
	await expect(log).toContainText('fail: something went wrong');

	await input.press('Control+l');
	await expect(log.locator('.ln')).toHaveCount(0);
});
