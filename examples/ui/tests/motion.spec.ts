import { expect, test, type Locator, type Page } from '@playwright/test';

// Floating surfaces open and close with a short motion (.tern-float): a
// fade, a small scale and a slide from the anchor's side. Closing never
// waits for it: focus returns and the surface leaves the accessibility
// tree at once. Under prefers-reduced-motion there is no motion at all.

const motion = (l: Locator) =>
	l.evaluate((el) => {
		const c = getComputedStyle(el);
		return { duration: c.transitionDuration, property: c.transitionProperty, side: (el as HTMLElement).dataset.side, origin: c.transformOrigin };
	});

// How many elements match, read right away, without Playwright's retries.
const countNow = (page: Page, selector: string) => page.evaluate((s) => document.querySelectorAll(s).length, selector);

test('a menu opens out of its button and closes at once for the keyboard', async ({ page }) => {
	await page.goto('/overlays');
	const button = page.getByRole('button', { name: 'View options' });
	await button.click();
	const menu = page.getByRole('menu');
	await expect(menu).toBeVisible();
	const m = await motion(menu);
	expect(m.property).toContain('opacity');
	expect(m.property).toContain('transform');
	expect(m.duration).not.toMatch(/^0s(, 0s)*$/);
	expect(['top', 'bottom']).toContain(m.side);

	await page.keyboard.press('Escape');
	// Focus is back on the button and the menu is out of the accessibility
	// tree before its exit has finished.
	await expect(button).toBeFocused({ timeout: 50 });
	expect(await page.evaluate(() => document.activeElement?.closest('[role="menu"]') ?? null)).toBeNull();
	const closing = page.locator('.tern-menu-list[data-closing]');
	expect(await countNow(page, '.tern-menu-list[data-closing][aria-hidden="true"]')).toBe(1);
	await expect(page.getByRole('menu')).toHaveCount(0, { timeout: 50 });
	// Then it goes.
	await expect(closing).toHaveCount(0);

	// Opened again during its exit, it is the open menu again.
	await button.click();
	await page.keyboard.press('Escape');
	await button.click();
	await expect(page.getByRole('menu')).toBeVisible();
	await page.waitForTimeout(250);
	await expect(page.getByRole('menu')).toBeVisible();
	await expect(page.locator('.tern-menu-list[data-closing]')).toHaveCount(0);
	await expect(page.getByRole('menu').locator('[data-tern-menuitem]').first()).toBeFocused();
});

test('one menu at a time: opening another starts the first one\'s exit', async ({ page }) => {
	await page.goto('/shell');
	await page.getByRole('button', { name: /^Account/ }).click();
	await expect(page.getByRole('menu')).toBeVisible();
	await page.getByRole('button', { name: 'Apps' }).click();
	// Only the new menu is in the accessibility tree.
	await expect(page.getByRole('menu')).toHaveCount(1);
	await expect(page.getByRole('menuitem', { name: 'Mail' })).toBeVisible();
	await expect(page.locator('.tern-menu-list')).toHaveCount(1);
});

test('the select menu, combobox, popover and tooltip all use the motion', async ({ page }) => {
	await page.goto('/inputs');
	const select = page.locator('.tern-selectmenu').first();
	await select.click();
	const list = page.locator('.tern-selectmenu-list.open');
	await expect(list).toBeVisible();
	expect((await motion(list)).property).toContain('transform');
	await page.keyboard.press('Escape');
	await expect(select).toBeFocused({ timeout: 50 });
	await expect(page.locator('.tern-selectmenu-list[aria-hidden="true"]')).toHaveCount(1, { timeout: 50 });
	await expect(list).toHaveCount(0);

	// Opened again while it is still closing, it is open, not closing.
	await select.click();
	await page.keyboard.press('Escape');
	await select.click();
	await expect(page.locator('.tern-selectmenu-list.open:not([data-closing])')).toBeVisible();
	await page.waitForTimeout(250);
	await expect(page.locator('.tern-selectmenu-list.open:not([data-closing])')).toBeVisible();
	await page.keyboard.press('Escape');

	const combo = page.getByPlaceholder('Search languages');
	await combo.click();
	await combo.fill('g');
	const options = page.locator('.tern-combobox .list.open');
	await expect(options).toBeVisible();
	expect((await motion(options)).duration).not.toBe('0s');
	await page.keyboard.press('Escape');
	await expect(options).toHaveCount(0);

	await page.goto('/overlays');
	await page.getByTestId('popover-trigger').click();
	const dialog = page.getByRole('dialog', { name: 'Dimensions' });
	await expect(dialog).toBeVisible();
	expect((await motion(dialog)).property).toContain('opacity');
	await page.keyboard.press('Escape');
	await expect(page.getByTestId('popover-trigger')).toBeFocused({ timeout: 50 });
	await expect(page.getByRole('dialog', { name: 'Dimensions' })).toHaveCount(0, { timeout: 50 });
	await expect(page.locator('.tern-popover')).toHaveCount(0);

	await page.goto('/');
	await page.getByRole('button', { name: 'Copy link' }).focus();
	const tip = page.getByRole('tooltip', { name: 'Copies the link to this project' });
	await expect(tip).toBeVisible();
	expect((await motion(tip)).property).toContain('transform');
	await page.keyboard.press('Escape');
	await expect(tip).toBeHidden();
});

test('a context menu from the attachment plays its exit and goes', async ({ page }) => {
	await page.goto('/shell');
	const row = page.getByTestId('projects').getByRole('row').nth(1);
	await row.click({ button: 'right' });
	const menu = page.getByRole('menu');
	await expect(menu).toBeVisible();
	expect((await motion(menu)).duration).not.toBe('0s');
	await page.keyboard.press('Escape');
	await expect(page.getByRole('menu')).toHaveCount(0, { timeout: 50 });
	await expect(page.locator('.tern-menu-list')).toHaveCount(0);
});

test.describe('with reduced motion', () => {
	test.use({ reducedMotion: 'reduce' });

	test('floating surfaces have no motion and leave at once', async ({ page }) => {
		await page.goto('/overlays');
		await page.getByRole('button', { name: 'View options' }).click();
		const menu = page.getByRole('menu');
		await expect(menu).toBeVisible();
		expect((await motion(menu)).duration).toMatch(/^0s(, 0s)*$/);
		await page.keyboard.press('Escape');
		expect(await countNow(page, '.tern-menu-list')).toBe(0);

		await page.goto('/inputs');
		await page.locator('.tern-selectmenu').first().click();
		const list = page.locator('.tern-selectmenu-list.open');
		await expect(list).toBeVisible();
		expect((await motion(list)).duration).toMatch(/^0s(, 0s)*$/);
		await page.keyboard.press('Escape');
		await expect(list).toHaveCount(0, { timeout: 50 });
	});
});
