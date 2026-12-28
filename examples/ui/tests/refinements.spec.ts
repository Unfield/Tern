import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// Page crumbs, phone actions, Tabs scrolling and wrapping, stacked tables,
// the info colour, Empty in a Section, the outlined danger button,
// FieldRow, RadioGroup columns and wrapping key/value items.

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

const phone = { width: 390, height: 844 };

for (const theme of ['light', 'dark'] as const) {
	test(`the pages gallery passes axe on a phone in ${theme} mode`, async ({ page }) => {
		await page.setViewportSize(phone);
		await page.goto('/pages');
		if (theme === 'dark') await page.getByTestId('theme').click();
		// Colours transition to the dark theme: audit them once they have.
		await page.waitForFunction(() => document.getAnimations().length === 0);
		await audit(page);
	});
}

test('page crumbs are the pages above, without the title again', async ({ page }) => {
	await page.goto('/pages');
	const crumbs = page.getByRole('navigation', { name: /breadcrumb/i });
	await expect(crumbs.getByRole('listitem')).toHaveText(['Projects', 'web']);
	await expect(crumbs.getByRole('link')).toHaveCount(2);
	await expect(crumbs.locator('[aria-current]')).toHaveCount(0);
});

test('page actions share the row under the title on phones', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/pages');
	const head = await page.locator('.tern-page > .head').boundingBox();
	const visit = await page.getByRole('button', { name: 'Visit' }).boundingBox();
	const more = await page.getByRole('button', { name: 'More actions' }).boundingBox();
	const title = await page.getByRole('heading', { level: 1 }).boundingBox();
	expect(visit!.y).toBeGreaterThan(title!.y + title!.height);
	expect(Math.abs(visit!.x - head!.x)).toBeLessThan(1);
	expect(Math.abs(more!.x + more!.width - (head!.x + head!.width))).toBeLessThan(1);
	expect(Math.abs(visit!.width - more!.width)).toBeLessThan(2);
});

// How far the selected tab is clear of the row's edges; the fade is 40px wide.
const clearance = (list: import('@playwright/test').Locator) =>
	list.evaluate((el) => {
		const row = el.getBoundingClientRect();
		const tab = el.querySelector('[aria-selected="true"]')!.getBoundingClientRect();
		return Math.floor(Math.min(tab.left - row.left, row.right - tab.right));
	});

test('the selected tab stays clear of the fade, also when the row or its tabs change size', async ({ page }) => {
	await page.emulateMedia({ reducedMotion: 'reduce' });
	await page.setViewportSize({ width: 390, height: 800 });
	await page.goto('/');
	const list = page.locator('.many-tabs').getByRole('tablist');
	const tabs = list.getByRole('tab');
	const n = await tabs.count();
	for (let i = 1; i < n - 1; i++) {
		await tabs.nth(i - 1).focus();
		await page.keyboard.press('ArrowRight');
		await expect(tabs.nth(i)).toHaveAttribute('aria-selected', 'true');
		// The first and last few tabs can't scroll further than the row does.
		const free = await list.evaluate((el) => el.scrollLeft > 1 && el.scrollLeft + el.clientWidth < el.scrollWidth - 1);
		if (free) expect(await clearance(list), `tab ${i}`).toBeGreaterThanOrEqual(39);
	}
	// A narrower row, and wider tabs as when a font loads late.
	const mid = tabs.nth(Math.floor(n / 2));
	await mid.click();
	await page.setViewportSize({ width: 300, height: 800 });
	await expect.poll(() => clearance(list)).toBeGreaterThanOrEqual(39);
	await list.evaluate((el) => el.querySelectorAll('button').forEach((b) => (b.style.letterSpacing = '3px')));
	await expect.poll(() => clearance(list)).toBeGreaterThanOrEqual(39);
	// A row the user scrolled away stays where they left it.
	await list.hover();
	await page.mouse.wheel(-2000, 0);
	await expect.poll(() => list.evaluate((el) => el.scrollLeft)).toBe(0);
	await page.setViewportSize({ width: 280, height: 800 });
	await page.waitForTimeout(200);
	expect(await list.evaluate((el) => el.scrollLeft)).toBe(0);
});

test("a link beside a button in Empty's actions is centred on it", async ({ page }) => {
	await page.goto('/layout');
	const actions = page.locator('.tern-empty .actions').first();
	const mids = await actions.evaluate((el) => {
		const a = document.createElement('a');
		a.href = '#';
		a.textContent = 'Read the docs';
		el.append(a);
		return [...el.children].map((c) => {
			// The text, not the box: a stretched box hides a crooked link.
			const range = document.createRange();
			range.selectNodeContents(c);
			const r = range.getBoundingClientRect();
			return r.top + r.height / 2;
		});
	});
	expect(mids.length).toBeGreaterThan(1);
	expect(Math.max(...mids) - Math.min(...mids)).toBeLessThan(2);
});

test('the selected tab scrolls into view, and the row fades where tabs are hidden', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/');
	const tabs = page.locator('.many-tabs');
	const list = tabs.getByRole('tablist');
	await expect(list).toHaveClass(/fade-end/);
	await expect(list).not.toHaveClass(/fade-start/);
	await tabs.getByRole('tab', { name: 'Deployments' }).focus();
	await page.keyboard.press('End');
	const last = tabs.getByRole('tab', { name: 'Audit log' });
	await expect(last).toHaveAttribute('aria-selected', 'true');
	await expect(list).toHaveClass(/fade-start/);
	await expect(list).not.toHaveClass(/fade-end/);
	const [l, t] = [await list.boundingBox(), await last.boundingBox()];
	expect(t!.x + t!.width).toBeLessThanOrEqual(l!.x + l!.width + 1);
	await page.keyboard.press('Home');
	await expect(list).not.toHaveClass(/fade-start/);
	expect(await list.evaluate((e) => e.scrollLeft)).toBe(0);
});

test('wrapped tabs stay in view on several lines', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/');
	const list = page.locator('.wrapped-tabs').getByRole('tablist');
	expect(await list.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBe(true);
	const ys = new Set(await list.getByRole('tab').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().y))));
	expect(ys.size).toBeGreaterThan(1);
	await list.getByRole('tab', { name: 'Usage' }).click();
	await expect(list.getByRole('tab', { name: 'Usage' })).toHaveAttribute('aria-selected', 'true');
});

test('a stacked table is cards with column names on phones and a table on desktops', async ({ page }) => {
	await page.goto('/pages');
	const members = page.getByTestId('members');
	const label = members.locator('.tern-cell-label').first();
	await expect(label).toBeHidden();
	await expect(members.locator('thead')).toBeVisible();

	await page.setViewportSize(phone);
	await expect(label).toBeVisible();
	await expect(label).toHaveText('Name');
	await expect(members.locator('tbody tr').first().locator('.tern-cell-label')).toHaveText(['Name', 'Email', 'Role']);
	// Still a table to screen readers: rows, cells and column headers.
	await expect(members.getByRole('table')).toBeAttached();
	await expect(members.getByRole('row')).toHaveCount(3);
	await expect(members.getByRole('columnheader', { name: 'Email' })).toBeAttached();
	await expect(members.getByRole('cell', { name: 'grace.hopper@example.com' })).toBeVisible();
	const [a, b] = [await members.locator('tbody tr').nth(0).boundingBox(), await members.locator('tbody tr').nth(1).boundingBox()];
	expect(b!.y).toBeGreaterThan(a!.y + a!.height);
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

test('a stacked DataTable keeps its sort buttons on phones', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/data');
	const table = page.locator('.tern-datatable').first();
	await expect(table.locator('.tern-cell-label').first()).toBeVisible();
	const sort = table.locator('thead button.sort').first();
	await expect(sort).toBeVisible();
	await sort.click();
	await expect(table.locator('th[aria-sort=ascending]')).toHaveCount(1);
});

test('info alerts are blue, not the accent', async ({ page }) => {
	await page.goto('/');
	const info = page.locator('.tern-alert.info').first();
	const [color, accent] = await info.evaluate((e) => {
		const probe = document.createElement('span');
		probe.style.color = 'var(--tern-accent)';
		e.append(probe);
		const r = [getComputedStyle(e).color, getComputedStyle(probe).color];
		probe.remove();
		return r;
	});
	expect(color).not.toBe(accent);
	// oklch with a hue around 255: blue.
	expect(await info.evaluate((e) => getComputedStyle(e).getPropertyValue('--tern-info').trim())).toMatch(/oklch\(.* 25\d\)/);
});

test('an Empty inside a Section has no frame of its own', async ({ page }) => {
	await page.goto('/pages');
	const empty = page.getByTestId('webhooks').locator('.tern-empty');
	await expect(empty).toHaveCSS('border-top-width', '0px');
	await page.goto('/layout');
	await expect(page.locator('.tern-empty').first()).not.toHaveCSS('border-top-width', '0px');
});

test('the outlined danger button is quiet: a red label and border on the surface', async ({ page }) => {
	await page.goto('/pages');
	const remove = page.getByRole('button', { name: 'Remove Ada Lovelace' });
	const danger = page.getByRole('button', { name: 'Delete project' });
	const [bg, fg, border] = await remove.evaluate((e) => [getComputedStyle(e).backgroundColor, getComputedStyle(e).color, getComputedStyle(e).borderTopColor]);
	expect(bg).not.toBe(await danger.evaluate((e) => getComputedStyle(e).backgroundColor));
	expect(fg).toBe(await danger.evaluate((e) => getComputedStyle(e).backgroundColor));
	expect(border).not.toBe('rgba(0, 0, 0, 0)');
});

test('a FieldRow lines its controls and button up, and wraps on phones', async ({ page }) => {
	await page.goto('/pages');
	const row = page.getByTestId('invite');
	const email = row.getByRole('textbox', { name: 'Email address' });
	const role = row.getByRole('combobox', { name: 'Role' });
	const invite = row.getByRole('button', { name: 'Invite' });
	const boxes = async () => Promise.all([email.boundingBox(), role.boundingBox(), invite.boundingBox()]);
	let [e, r, b] = await boxes();
	for (const x of [r, b]) {
		expect(Math.abs(x!.y - e!.y)).toBeLessThan(1);
		expect(Math.abs(x!.height - e!.height)).toBeLessThan(1);
	}
	// An error under one field moves nothing.
	await invite.click();
	await expect(row.getByRole('alert')).toHaveText('Enter an email address.');
	[e, r, b] = await boxes();
	expect(Math.abs(b!.y - e!.y)).toBeLessThan(1);
	expect(Math.abs(r!.y - e!.y)).toBeLessThan(1);

	await page.setViewportSize(phone);
	[e, r, b] = await boxes();
	expect(r!.y).toBeGreaterThan(e!.y + e!.height);
	expect(b!.y).toBeGreaterThan(r!.y + r!.height);
	expect(Math.abs(b!.width - e!.width)).toBeLessThan(1);
});

test('RadioGroup columns lay the options side by side, one column on phones', async ({ page }) => {
	await page.goto('/');
	const group = page.getByRole('group', { name: 'Build machine' });
	const [a, b] = [await group.getByRole('radio', { name: 'Standard' }).boundingBox(), await group.getByRole('radio', { name: 'Performance' }).boundingBox()];
	expect(Math.abs(a!.y - b!.y)).toBeLessThan(1);
	expect(b!.x).toBeGreaterThan(a!.x + 100);
	await group.getByRole('radio', { name: 'Turbo' }).check();
	await expect(group.getByRole('radio', { name: 'Turbo' })).toBeChecked();

	await page.setViewportSize(phone);
	const [c, d] = [await group.getByRole('radio', { name: 'Standard' }).boundingBox(), await group.getByRole('radio', { name: 'Performance' }).boundingBox()];
	expect(d!.y).toBeGreaterThan(c!.y + c!.height);
});

test('a key/value item with badges and a button wraps inside the list', async ({ page }) => {
	await page.setViewportSize({ width: 320, height: 800 });
	await page.goto('/pages');
	const dd = page.locator('.tern-kv-item', { hasText: 'Branch protection' }).locator('dd');
	const box = await dd.boundingBox();
	const button = await dd.getByRole('button', { name: 'Change rules' }).boundingBox();
	expect(button!.x + button!.width).toBeLessThanOrEqual(box!.x + box!.width + 1);
	expect(await dd.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBe(true);
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
});

for (const [locale, showData, collapse] of [
	['en', 'Show data', 'Collapse sidebar'],
	['de', 'Daten anzeigen', 'Seitenleiste einklappen']
] as const) {
	test(`Show data and the sidebar's collapse button are in the locale's language (${locale})`, async ({ page, context, baseURL }) => {
		await context.addCookies([{ name: 'locale', value: locale, url: baseURL! }]);
		await page.goto('/data');
		await expect(page.getByRole('button', { name: showData }).first()).toBeVisible();
		await page.goto('/layout');
		await expect(page.getByRole('button', { name: collapse })).toBeVisible();
	});
}
