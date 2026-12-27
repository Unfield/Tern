import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// The AppBar, a Sidebar under it, menus with icons and links, one menu at
// a time, and the context menu attached to table rows and list items.

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

const phone = { width: 390, height: 844 };
const bar = (page: Page) => page.getByRole('banner');

for (const [name, viewport] of [
	['desktop', { width: 1280, height: 800 }],
	['phone', phone]
] as const) {
	for (const theme of ['light', 'dark'] as const) {
		test(`the app shell passes axe on a ${name} in ${theme} mode, with the account menu open`, async ({ page }) => {
			await page.setViewportSize(viewport);
			await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
			await page.goto('/shell');
			await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
			await audit(page);
			await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).click();
			await expect(page.getByRole('menu')).toBeVisible();
			await audit(page);
		});
	}
}

test('the bar is 56px, sticky, on whole pixels, and the sidebar starts under it', async ({ page }) => {
	await page.goto('/shell');
	const box = (await bar(page).boundingBox())!;
	expect(box.height).toBe(56);
	expect(box.y).toBe(0);
	expect(await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--tern-appbar-height').trim())).toContain('56px');
	const aside = (await page.locator('aside.sidebar').boundingBox())!;
	expect(aside.y).toBe(56);
	await page.mouse.wheel(0, 400);
	await expect.poll(async () => (await bar(page).boundingBox())!.y).toBe(0);
	// No header of the Sidebar's own under the bar.
	await expect(page.locator('aside .header')).toHaveCount(0);
	// The collapse button sits at the bottom, above the footer, not in a row of its own above the nav.
	const collapse = (await page.getByRole('button', { name: 'Collapse sidebar' }).boundingBox())!;
	const nav = (await page.locator('aside.sidebar nav').boundingBox())!;
	const footer = (await page.locator('aside.sidebar .footer').boundingBox())!;
	expect(nav.y).toBeLessThan(aside.y + 20);
	expect(collapse.y).toBeGreaterThan(nav.y + nav.height - 1);
	expect(collapse.y + collapse.height).toBeLessThanOrEqual(footer.y + 1);
	// Collapsing still works, and the footer is there.
	await page.getByRole('button', { name: 'Collapse sidebar' }).click();
	await expect(page.getByRole('button', { name: 'Expand sidebar' })).toHaveAttribute('aria-pressed', 'true');
	await page.getByRole('button', { name: 'Expand sidebar' }).click();
	await expect(page.locator('aside.sidebar').getByText('Builds this month')).toBeVisible();
});

test('the app switcher lists the apps with the current one checked, by keyboard', async ({ page }) => {
	await page.goto('/shell');
	const apps = bar(page).getByRole('button', { name: 'Apps' });
	await expect(apps.locator('svg')).toHaveCount(1); // the grid, no chevron
	await apps.focus();
	await page.keyboard.press('Enter');
	const menu = page.getByRole('menu', { name: 'Apps' });
	await expect(menu.getByRole('menuitem')).toHaveText(['Dashboard', 'Office', 'Mail', 'Calendar', 'Chat']);
	await expect(menu.getByRole('menuitem', { name: 'Dashboard' })).toHaveAttribute('aria-current', 'page');
	await expect(menu.getByRole('menuitem', { name: 'Dashboard' })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await expect(menu.getByRole('menuitem', { name: 'Office' })).toBeFocused();
	await page.keyboard.press('Escape');
	await expect(menu).toBeHidden();
	await expect(apps).toBeFocused();
});

test('the account menu: user, app items, appearance, language, then sign out', async ({ page }) => {
	await page.goto('/shell');
	await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).click();
	const menu = page.getByRole('menu', { name: 'Account: Ada Lovelace' });
	await expect(menu.locator('.header')).toContainText('Ada Lovelace');
	await expect(menu.locator('.header')).toContainText('ada@example.com');
	const names = await menu.locator('[role^=menuitem]').evaluateAll((els) => els.map((e) => e.getAttribute('aria-label') ?? e.textContent!.trim()));
	expect(names).toEqual(['Acme GmbH', 'Ada (personal)', 'Account settings', 'Help and support', 'Light', 'Dark', 'System', 'Language English', 'Sign out']);
	// A link that opens a new tab is safe from the page it opens.
	await expect(menu.getByRole('menuitem', { name: 'Help and support' })).toHaveAttribute('target', '_blank');
	await expect(menu.getByRole('menuitem', { name: 'Help and support' })).toHaveAttribute('rel', 'noopener noreferrer');
	// Appearance: picking dark sets it.
	await menu.getByRole('menuitemradio', { name: 'Dark' }).click();
	await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
	await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).click();
	await expect(menu.getByRole('menuitemradio', { name: 'Dark' })).toHaveAttribute('aria-checked', 'true');
	// Language is a submenu.
	await menu.getByRole('menuitem', { name: /Language/ }).press('ArrowRight');
	await page.getByRole('menuitemradio', { name: 'Deutsch' }).press('Enter');
	await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).click();
	await expect(menu.getByRole('menuitem', { name: /Language/ })).toContainText('Deutsch');
});

test('only one menu is open at a time, by pointer and by keyboard', async ({ page }) => {
	await page.goto('/shell');
	await bar(page).getByRole('button', { name: 'Apps' }).click();
	await expect(page.getByRole('menu')).toHaveCount(1);
	await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).click();
	await expect(page.getByRole('menu')).toHaveCount(1);
	await expect(page.getByRole('menu', { name: 'Account: Ada Lovelace' })).toBeVisible();
	// A context menu opened by the keyboard closes it too.
	await page.locator('[data-testid=projects] tbody tr').first().getByRole('button', { name: 'Actions for shop-web' }).focus();
	await page.keyboard.press('Shift+F10');
	await expect(page.getByRole('menu')).toHaveCount(1);
	await expect(page.getByRole('menu', { name: 'Actions for shop-web' })).toBeVisible();
});

test('a context menu on a table row: the same items as its ⋯ button, without a wrapper', async ({ page }) => {
	await page.goto('/shell');
	const row = page.locator('[data-testid=projects] tbody tr').nth(1);
	// The tr is the table's row itself: no element around it.
	expect(await row.evaluate((tr) => tr.parentElement!.tagName)).toBe('TBODY');
	await row.getByRole('cell').first().click({ button: 'right' });
	const menu = page.getByRole('menu', { name: 'Actions for billing-api' });
	await expect(menu).toBeVisible();
	const items = await menu.getByRole('menuitem').allTextContents();
	await page.keyboard.press('Escape');
	await expect(menu).toBeHidden();
	await row.getByRole('button', { name: 'Actions for billing-api' }).click();
	await expect(page.getByRole('menu').getByRole('menuitem')).toHaveText(items.map((t) => t.trim()));
	await page.keyboard.press('Escape');
	// Arrow keys and Enter, as in any menu.
	await row.getByRole('cell').first().click({ button: 'right' });
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('ArrowDown');
	await expect(menu.getByRole('menuitem', { name: 'Rename' })).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('last')).toHaveText('Rename billing-api');
	// The icon column lines up the item without an icon.
	await row.getByRole('cell').first().click({ button: 'right' });
	const [a, b] = await Promise.all(['Open', 'Open in a new tab'].map((n) => menu.getByRole('menuitem', { name: n, exact: true }).locator('.label').boundingBox()));
	expect(Math.abs(a!.x - b!.x)).toBeLessThan(1);
});

test('a context menu on a list item, and its exceptions: text fields, links, selected text and Shift', async ({ page }) => {
	await page.goto('/shell');
	const li = page.locator('.recent li').first();
	await li.click({ button: 'right' });
	await expect(page.getByRole('menu', { name: 'Actions for shop-web' })).toBeVisible();
	await page.keyboard.press('Escape');

	// Each exception: the event isn't cancelled, so the browser's own menu shows.
	const prevented = async (target: ReturnType<Page['locator']>, init: MouseEventInit = {}) =>
		target.evaluate((el, init) => {
			const e = new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 10, clientY: 10, ...init });
			el.dispatchEvent(e);
			return e.defaultPrevented;
		}, init);
	expect(await prevented(li)).toBe(true);
	await page.keyboard.press('Escape');
	expect(await prevented(li, { shiftKey: true })).toBe(false);
	expect(await prevented(page.locator('[data-testid=projects] tbody tr').first().getByRole('textbox'))).toBe(false);
	// A link keeps the browser's menu: open in a new tab, copy the link.
	expect(await prevented(li.getByRole('link'))).toBe(false);
	await expect(page.getByRole('menu')).toHaveCount(0);
	await li.getByRole('link').click({ button: 'right' });
	await expect(page.getByRole('menu')).toHaveCount(0);
	await li.evaluate((el) => getSelection()!.selectAllChildren(el));
	expect(await prevented(li)).toBe(false);
	await expect(page.getByRole('menu')).toHaveCount(0);
});

test('links: true opens the app\'s menu on a link in a row; fields and Shift keep the browser\'s', async ({ page }) => {
	await page.goto('/shell');
	const row = page.locator('[data-testid=projects] tbody tr').first();
	await row.getByRole('link').click({ button: 'right' });
	await expect(page.getByRole('menu', { name: /^Actions for / })).toBeVisible();
	await page.keyboard.press('Escape');
	const prevented = async (target: ReturnType<Page['locator']>, init: MouseEventInit = {}) =>
		target.evaluate((el, init) => {
			const e = new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 10, clientY: 10, ...init });
			el.dispatchEvent(e);
			return e.defaultPrevented;
		}, init);
	expect(await prevented(row.getByRole('link'), { shiftKey: true })).toBe(false);
	expect(await prevented(row.getByRole('textbox'))).toBe(false);

	// ContextMenu takes the same prop.
	await page.goto('/overlays');
	await page.getByTestId('context-link').click({ button: 'right' });
	await expect(page.getByRole('menu', { name: 'Link actions' })).toBeVisible();
});

test('a sign-out function: its item is disabled while it runs, and a failure leaves the rest alone', async ({ page }) => {
	await page.goto('/shell');
	const account = bar(page).getByRole('button', { name: 'Account: Ada Lovelace' });
	await account.click();
	await page.getByRole('menuitem', { name: 'Sign out' }).click();
	await account.click();
	await expect(page.getByRole('menuitem', { name: 'Sign out' })).toHaveAttribute('aria-disabled', 'true');
	await expect(page.getByTestId('last')).toHaveText('Sign-out failed');
	await expect(page.getByRole('menuitem', { name: 'Sign out' })).not.toHaveAttribute('aria-disabled', 'true');
	// The menu stayed as it was: open, the user still there.
	await expect(page.getByRole('menu', { name: 'Account: Ada Lovelace' })).toBeVisible();
	await page.getByRole('menuitem', { name: 'Sign out' }).click();
	await expect(page.getByTestId('last')).toHaveText('Signed out');
	await expect(page.locator('form[action]')).toHaveCount(0);
});

test('a menu opened by the pointer shows no highlight on its focused first item; by the keyboard it does', async ({ page }) => {
	await page.goto('/shell');
	const account = bar(page).getByRole('button', { name: 'Account: Ada Lovelace' });
	const first = page.getByRole('menu').getByRole('menuitemradio').first();
	const bg = () => first.evaluate((el) => getComputedStyle(el).backgroundColor);
	await account.click();
	await expect(first).toBeFocused();
	await page.mouse.move(0, 400);
	expect(await bg()).toBe('rgba(0, 0, 0, 0)');
	await page.keyboard.press('Escape');
	await account.press('Enter');
	await expect(first).toBeFocused();
	const keyboard = await bg();
	expect(keyboard).not.toBe('rgba(0, 0, 0, 0)');
	// A neutral tone, not the accent of what is current.
	const accentSoft = await page.evaluate(() => {
		const d = document.createElement('div');
		d.style.background = 'var(--tern-accent-soft)';
		document.body.append(d);
		const c = getComputedStyle(d).backgroundColor;
		d.remove();
		return c;
	});
	expect(keyboard).not.toBe(accentSoft);
	// The Appearance row is as tall as the items.
	const heights = await page.getByRole('menu').evaluate((m) =>
		[...m.querySelectorAll(':scope > .item, :scope > [role=group] > .item, .row.labelled')].map((e) => Math.round(e.getBoundingClientRect().height))
	);
	expect(heights.length).toBeGreaterThan(4);
	expect(new Set(heights).size).toBe(1);
});

test('on a phone the menu button opens the sidebar as a drawer, bound from outside', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/shell');
	await expect(page.locator('aside.sidebar')).toBeHidden();
	await expect(page.locator('.mobilebar')).toBeHidden();
	const menu = bar(page).getByRole('button', { name: 'Open navigation' });
	await expect(menu).toHaveAttribute('aria-expanded', 'false');
	await menu.click();
	const drawer = page.getByRole('dialog', { name: 'Navigation' });
	await expect(drawer).toBeVisible();
	await expect(drawer.getByRole('link', { name: /Projects/ })).toBeVisible();
	await expect(drawer.getByText('Builds this month')).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(drawer).toBeHidden();
	await expect(menu).toHaveAttribute('aria-expanded', 'false');
});

test('on a phone search sits behind a button and opens across the bar', async ({ page }) => {
	await page.setViewportSize(phone);
	await page.goto('/shell');
	const field = bar(page).getByRole('searchbox', { name: 'Search projects' });
	await expect(field).toBeHidden();
	await bar(page).getByRole('button', { name: 'Search', exact: true }).click();
	await expect(field).toBeVisible();
	await expect(field).toBeFocused();
	expect((await field.boundingBox())!.width).toBeGreaterThan(280);
	await page.keyboard.press('Escape');
	await expect(field).toBeHidden();
	await expect(bar(page).getByRole('button', { name: 'Search', exact: true })).toBeFocused();
});

test('the bar lays out by its own width, not the window', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto('/shell');
	const menu = bar(page).getByRole('button', { name: 'Open navigation' });
	const field = bar(page).getByRole('searchbox', { name: 'Search projects' });
	await expect(menu).toBeHidden();
	await expect(field).toBeVisible();
	// The same bar in a 360px panel of a wide window, as beside a chat.
	await bar(page).evaluate((el) => (el.style.width = '360px'));
	await expect(menu).toBeVisible();
	await expect(field).toBeHidden();
	await expect(bar(page).getByRole('button', { name: 'Search', exact: true })).toBeVisible();
	const box = (await bar(page).boundingBox())!;
	const avatar = (await bar(page).getByRole('button', { name: 'Account: Ada Lovelace' }).boundingBox())!;
	expect(avatar.x + avatar.width).toBeLessThanOrEqual(box.x + box.width);
});

test('a menu link opens in a new tab with target', async ({ page, context }) => {
	await page.goto('/shell');
	await page.locator('[data-testid=projects] tbody tr').first().getByRole('button', { name: 'Actions for shop-web' }).click();
	const [tab] = await Promise.all([context.waitForEvent('page'), page.getByRole('menuitem', { name: 'Open in a new tab' }).click()]);
	await tab.waitForLoadState();
	expect(tab.url()).toContain('/shell#shop-web');
	expect(await tab.evaluate(() => window.opener)).toBeNull();
});

// A live list: rows and menu items arrive while a menu is open (/shell?live
// adds both every half second). The menu stays open, updates in place and
// keeps focus on the same item.
for (const [what, open] of [
	['a context menu attached with an array', (page: Page) => page.locator('[data-testid=projects] tbody tr').first().getByRole('cell').nth(1).click({ button: 'right' })],
	['a context menu attached with a function', (page: Page) => page.locator('.recent li').first().click({ button: 'right', position: { x: 200, y: 8 } })],
	['the ⋯ Menu', (page: Page) => page.getByRole('button', { name: 'Actions for shop-web' }).press('Enter')]
] as const) {
	test(`in a live list, ${what} stays open and keeps focus as items and rows arrive`, async ({ page }) => {
		await page.goto('/shell?live');
		const rows = page.locator('[data-testid=projects] tbody tr');
		await expect(rows).toHaveCount(4);
		await open(page);
		const menu = page.getByRole('menu', { name: 'Actions for shop-web' });
		await expect(menu).toBeVisible();
		const rename = menu.getByRole('menuitem', { name: 'Rename' });
		await rename.focus();
		const before = await rows.count();
		const latest = await menu.getByRole('menuitem', { name: /^Latest/ }).textContent();
		// New rows and a new first item arrive while it is open.
		await expect.poll(() => rows.count()).toBeGreaterThan(before + 1);
		await expect(menu.getByRole('menuitem', { name: /^Latest/ })).not.toHaveText(latest!);
		await expect(menu).toBeVisible();
		await expect(page.getByRole('menu')).toHaveCount(1);
		await expect(rename).toBeFocused();
		// The keyboard still works in it.
		await page.keyboard.press('ArrowDown');
		await expect(page.locator('[role=menu] [data-tern-menuitem]:focus')).toHaveText('Delete');
		await page.keyboard.press('Escape');
		await expect(page.getByRole('menu')).toHaveCount(0);
	});
}

const side = (page: Page) => page.locator('aside.sidebar');
const fold = (page: Page, name: string) => side(page).getByRole('button', { name, exact: true });

for (const theme of ['light', 'dark'] as const) {
	test(`foldable sidebar groups pass axe in ${theme} mode, folded around the current page`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
		await page.goto('/shell/groups/email');
		await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
		await audit(page);
		await fold(page, 'Services').click();
		await expect(fold(page, 'Services')).toHaveAttribute('aria-current', 'true');
		await audit(page);
	});
}

test('a sidebar group folds, its links leave the tab order, and the server renders it folded', async ({ page, browser, baseURL }) => {
	await page.goto('/shell/groups');
	const access = fold(page, 'Access');
	await expect(access).toHaveAttribute('aria-expanded', 'true');
	await expect(side(page).getByRole('list', { name: 'Access' })).toBeVisible();
	// A group without collapsible keeps its plain label.
	await expect(fold(page, 'Help')).toHaveCount(0);
	await expect(async () => {
		await access.press('Enter');
		await expect(access).toHaveAttribute('aria-expanded', 'false', { timeout: 500 });
	}).toPass();
	await expect(side(page).getByRole('link', { name: 'Team' })).toBeHidden();
	await expect(access).not.toHaveAttribute('aria-current');
	await access.focus();
	await page.keyboard.press('Tab');
	await expect(side(page).getByRole('link', { name: 'Support' })).toBeFocused();

	// The same cookie without JavaScript: what the server sends is folded already.
	const plain = await browser.newContext({ baseURL, javaScriptEnabled: false, storageState: await page.context().storageState() });
	const still = await plain.newPage();
	await still.goto('/shell/groups');
	await expect(fold(still, 'Access')).toHaveAttribute('aria-expanded', 'false');
	await expect(side(still).getByRole('link', { name: 'Team' })).toBeHidden();
	await expect(fold(still, 'Services')).toHaveAttribute('aria-expanded', 'true');
	// On a page of the folded group, the server opens it.
	await still.goto('/shell/groups/team');
	await expect(fold(still, 'Access')).toHaveAttribute('aria-expanded', 'true');
	await expect(side(still).getByRole('link', { name: 'Team' })).toBeVisible();
	await plain.close();
});

test('arriving in a folded sidebar group opens it, and it can be folded around the current page', async ({ page, context, baseURL }) => {
	await context.addCookies([{ name: 'closed_groups', value: 'services%2Caccess', url: baseURL! }]);
	await page.goto('/shell/groups');
	await expect(fold(page, 'Services')).toHaveAttribute('aria-expanded', 'false');
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'false');
	await page.getByRole('link', { name: 'Go to the team' }).click();
	await expect(page).toHaveURL(/\/team$/);
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'true');
	await expect(fold(page, 'Services')).toHaveAttribute('aria-expanded', 'false');
	// It stays open after leaving it.
	await side(page).getByRole('link', { name: 'Overview' }).click();
	await expect(page).toHaveURL(/\/groups$/);
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'true');

	await page.goto('/shell/groups/team');
	await fold(page, 'Access').click();
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'false');
	await expect(fold(page, 'Access')).toHaveAttribute('aria-current', 'true');
	await page.reload();
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'true');
});

test('icons only shows the links of folded sidebar groups, and the drawer shares the state', async ({ page, context, baseURL }) => {
	await context.addCookies([{ name: 'closed_groups', value: 'access', url: baseURL! }]);
	await page.goto('/shell/groups');
	await expect(side(page).getByRole('link', { name: 'Team' })).toBeHidden();
	await page.getByRole('button', { name: 'Collapse sidebar' }).click();
	await expect(side(page).getByRole('link', { name: 'Team' })).toBeVisible();
	await expect(fold(page, 'Access')).toHaveCount(0);
	await page.getByRole('button', { name: 'Expand sidebar' }).click();

	await page.setViewportSize(phone);
	await bar(page).getByRole('button', { name: 'Open navigation' }).click();
	const drawer = page.getByRole('dialog', { name: 'Navigation' });
	const access = drawer.getByRole('button', { name: 'Access' });
	await expect(access).toHaveAttribute('aria-expanded', 'false');
	await access.click();
	await expect(drawer.getByRole('link', { name: 'Team' })).toBeVisible();
	await page.keyboard.press('Escape');
	await page.setViewportSize({ width: 1280, height: 800 });
	await expect(fold(page, 'Access')).toHaveAttribute('aria-expanded', 'true');
});

test('foldable sidebar groups sit on whole pixels', async ({ page }) => {
	await page.goto('/shell/groups/email');
	await fold(page, 'Access').click();
	await page.waitForTimeout(400);
	const off = await side(page).evaluate((el) =>
		[...el.querySelectorAll('.group, .group-label, .group-toggle, .fold, li')].flatMap((e) => {
			const r = e.getBoundingClientRect();
			return [r.top, r.height].some((v) => Math.abs(v - Math.round(v)) > 0.01) ? [`${e.className || e.tagName} ${r.top} ${r.height}`] : [];
		})
	);
	expect(off).toEqual([]);
	expect((await fold(page, 'Access').boundingBox())!.height).toBe(34);
});
