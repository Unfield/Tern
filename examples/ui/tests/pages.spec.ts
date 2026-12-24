import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`page layout passes axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/pages');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
	});
}

test('the page has a title, crumbs to the pages above it, and named sections', async ({ page }) => {
	await page.goto('/pages');
	await expect(page.getByRole('heading', { level: 1, name: 'Settings' })).toBeVisible();
	const crumbs = page.getByRole('navigation', { name: /breadcrumb/i });
	await expect(crumbs.getByRole('link', { name: 'Projects' })).toBeVisible();
	await expect(crumbs.getByRole('link', { name: 'web' })).toBeVisible();
	await expect(crumbs.locator('[aria-current=page]')).toHaveCount(0);
	for (const name of ['General', 'Preview deployments', 'Domains', 'Members', 'Invite', 'Webhooks', 'Delete project']) {
		await expect(page.getByRole('region', { name })).toBeVisible();
		await expect(page.getByRole('heading', { level: 2, name })).toBeVisible();
	}
});

test('key/value pairs are a description list with copy buttons', async ({ page, context }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/pages');
	const general = page.getByTestId('general');
	await expect(general.locator('dt')).toHaveText(['Project ID', 'Region', 'Created']);
	await expect(general.locator('dd').first()).toContainText('prj_7f3c9a1e44b2d0c8f1a6e5b3c2d9f0a1');
	await general.getByRole('button', { name: 'Copy Project ID' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('prj_7f3c9a1e44b2d0c8f1a6e5b3c2d9f0a1');
});

test('labels sit beside values on wide screens and above them on phones', async ({ page }) => {
	await page.setViewportSize({ width: 1200, height: 900 });
	await page.goto('/pages');
	const dt = page.getByTestId('general').locator('dt').first();
	const dd = page.getByTestId('general').locator('dd').first();
	let [a, b] = [await dt.boundingBox(), await dd.boundingBox()];
	expect(b!.x).toBeGreaterThan(a!.x + a!.width);
	expect(Math.abs(b!.y + b!.height / 2 - (a!.y + a!.height / 2))).toBeLessThan(4);

	await page.setViewportSize({ width: 375, height: 800 });
	[a, b] = [await dt.boundingBox(), await dd.boundingBox()];
	expect(b!.y).toBeGreaterThanOrEqual(a!.y + a!.height - 1);
	expect(Math.abs(b!.x - a!.x)).toBeLessThan(2);
	// Nothing is wider than the phone.
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
});

test('header actions wrap under the title when there is no room', async ({ page }) => {
	await page.setViewportSize({ width: 1200, height: 900 });
	await page.goto('/pages');
	const domains = page.getByTestId('domains');
	const title = domains.getByRole('heading', { name: 'Domains' });
	const add = domains.getByRole('button', { name: 'Add domain' });
	let [t, b] = [await title.boundingBox(), await add.boundingBox()];
	expect(b!.y).toBeLessThan(t!.y + t!.height);

	await page.setViewportSize({ width: 300, height: 800 });
	[t, b] = [await title.boundingBox(), await add.boundingBox()];
	expect(b!.y).toBeGreaterThanOrEqual(t!.y + t!.height);
});

test('a flush section puts its table against the edges', async ({ page }) => {
	await page.goto('/pages');
	const domains = page.getByTestId('domains');
	const [s, table] = [await domains.boundingBox(), await domains.locator('table').boundingBox()];
	expect(Math.abs(table!.x - s!.x)).toBeLessThanOrEqual(2);
	expect(Math.abs(table!.x + table!.width - (s!.x + s!.width))).toBeLessThanOrEqual(2);
});

test('a page width is its content column, with the padding outside', async ({ page }) => {
	await page.setViewportSize({ width: 1200, height: 900 });
	await page.goto('/pages');
	const body = page.locator('.tern-page > .body');
	expect(Math.round((await body.boundingBox())!.width)).toBe(768);
});

test('hidden text in a scrolling section does not widen the page', async ({ page }) => {
	await page.setViewportSize({ width: 375, height: 800 });
	await page.goto('/pages');
	// A table wider than the phone, with visually hidden text at its far end.
	await page.getByTestId('domains').locator('table').evaluate((t) => {
		t.style.minWidth = '700px';
		const last = t.querySelector('tbody tr td:last-child')!;
		const s = document.createElement('span');
		s.className = 'tern-sr-only';
		s.textContent = 'hidden';
		last.append(s);
	});
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
});

test('a small menu button matches a small button beside it', async ({ page }) => {
	await page.goto('/pages');
	const visit = await page.getByRole('button', { name: 'Visit' }).boundingBox();
	const more = await page.getByRole('button', { name: 'More actions' }).boundingBox();
	expect(more!.height).toBe(visit!.height);
	expect(more!.y).toBe(visit!.y);
});

test('on a phone a long action label does not wrap and make its button taller', async ({ page }) => {
	await page.setViewportSize({ width: 375, height: 800 });
	await page.goto('/pages');
	const actions = page.locator('.tern-page > .head > .actions');
	// A label just too long for an equal share of the row beside Visit.
	await actions.getByRole('button', { name: 'Visit' }).evaluate((v) => {
		const c = v.cloneNode(true) as HTMLElement;
		c.textContent = 'Rechnung hinzufügen';
		v.after(c);
	});
	const boxes = await Promise.all(['Visit', 'Rechnung hinzufügen', 'More actions'].map((name) => actions.getByRole('button', { name }).boundingBox()));
	for (const b of boxes) expect(Math.round(b!.height)).toBe(Math.round(boxes[0]!.height));
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
});
