import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`dashboards pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/dashboards?status=failed&status=error&region=fra');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
		// With a list of values and a menu open, too.
		await page.getByRole('button', { name: 'Status: Failed, Error' }).click();
		await expect(page.getByRole('listbox', { name: 'Status' })).toBeFocused();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.getByRole('button', { name: 'Add filter' }).click();
		await expect(page.getByRole('menu')).toBeVisible();
		await audit(page);
	});
}

test('filters are chosen with the keyboard and post as a GET form', async ({ page }) => {
	await page.goto('/dashboards');
	const add = page.getByRole('button', { name: 'Add filter' });
	await add.focus();
	await page.keyboard.press('Enter');
	await expect(page.getByRole('menuitem', { name: 'Status' })).toBeFocused();
	await page.keyboard.press('Enter');

	const status = page.getByRole('listbox', { name: 'Status' });
	await expect(status).toBeFocused();
	await expect(status).toHaveAttribute('aria-multiselectable', 'true');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press(' ');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(status.getByRole('option', { selected: true })).toHaveText(['Failed', 'Error']);
	await expect(page.getByRole('status').filter({ hasText: 'Status: Failed, Error' })).toHaveCount(1);
	await page.keyboard.press('Escape');
	const chip = page.getByRole('button', { name: 'Status: Failed, Error' });
	await expect(chip).toBeFocused();
	await expect(chip).toHaveAttribute('aria-expanded', 'false');

	// A single-choice filter closes when a value is picked; typing jumps to it.
	await add.focus();
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('r');
	await expect(page.getByRole('menuitem', { name: 'Region' })).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(page.getByRole('listbox', { name: 'Region' })).toBeFocused();
	await page.keyboard.press('f');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('listbox', { name: 'Region' })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Region: Frankfurt' })).toBeFocused();
	await expect(page.getByTestId('filter-value')).toHaveText('{"status":["failed","error"],"region":["fra"]}');

	await page.getByRole('searchbox', { name: 'Search' }).fill('dpl_8');
	await page.getByRole('button', { name: 'Apply' }).click();
	await expect(page).toHaveURL(/\/dashboards\?q=dpl_8&status=failed&status=error&region=fra$/);
	// The server renders the chips from the query.
	await expect(page.getByRole('button', { name: 'Status: Failed, Error' })).toBeVisible();
	await expect(page.getByRole('list', { name: 'Deployments' }).getByRole('listitem')).toHaveCount(1);

	// Editing a chip reopens its values.
	await page.getByRole('button', { name: 'Status: Failed, Error' }).click();
	await page.getByRole('option', { name: 'Ready' }).click();
	await expect(page.getByRole('button', { name: 'Status: Ready, Failed and 1 more' })).toBeVisible();
	await page.keyboard.press('Escape');

	await page.getByRole('button', { name: 'Remove filter Status' }).click();
	await expect(page.getByRole('button', { name: /^Status:/ })).toHaveCount(0);
	await expect(page.getByRole('status').filter({ hasText: 'Removed filter Status' })).toHaveCount(1);
	await expect(page.getByRole('button', { name: 'Add filter' })).toBeFocused();
	await page.getByRole('button', { name: 'Clear all' }).click();
	await expect(page.getByTestId('filter-value')).toHaveText('{}');
	await expect(page.getByRole('button', { name: 'Clear all' })).toHaveCount(0);
});

test('usage meters give their values, tone and state in words', async ({ page }) => {
	await page.goto('/dashboards');
	const bandwidth = page.getByRole('meter', { name: 'Bandwidth' });
	await expect(bandwidth).toHaveAttribute('aria-valuenow', '40');
	await expect(bandwidth).toHaveAttribute('aria-valuetext', '40 of 100 GB');

	const storage = page.getByRole('meter', { name: 'Storage' });
	await expect(storage).toHaveAttribute('aria-valuenow', '82');
	await expect(storage).toHaveAttribute('aria-valuemax', '100');
	await expect(storage).toHaveAttribute('aria-valuetext', '82 of 100 GB, Near limit');
	await expect(storage.locator('xpath=..')).toHaveClass(/\bwarn\b/);
	await expect(storage.locator('xpath=..').getByText('Near limit')).toBeVisible();

	await expect(page.getByRole('meter', { name: 'Build minutes' }).locator('xpath=..')).toHaveClass(/\bdanger\b/);

	const seats = page.getByRole('meter', { name: 'Seats' });
	await expect(seats).toHaveAttribute('aria-valuenow', '10');
	await expect(seats).toHaveAttribute('aria-valuetext', '12 of 10 seats, Over limit');
	await expect(seats.locator('xpath=..').getByText('Over limit')).toBeVisible();

	await expect(page.getByRole('list', { name: 'Database breakdown' }).getByRole('listitem')).toHaveText(['Tables 48 GB', 'Indexes 18 GB', 'Backups 8 GB']);
	await expect(page.getByRole('meter', { name: 'api requests' })).toHaveAttribute('aria-valuetext', '9.7 of 10 M, Near limit');
});

test('the heatmap is a grid the arrow keys move through', async ({ page }) => {
	await page.goto('/dashboards');
	const grid = page.getByRole('grid', { name: 'Deploys' });
	await expect(grid.locator('td[tabindex="0"]')).toHaveCount(1);
	await expect(grid.locator('td[tabindex="0"]')).toHaveAttribute('data-date', '2026-11-28');

	const cell = grid.getByRole('gridcell', { name: '12 deploys on March 3, 2026' });
	await cell.click();
	await expect(cell).toBeFocused();
	await expect(cell).toHaveAttribute('tabindex', '0');
	await expect(page.locator('.tooltip')).toContainText('12 deploys');
	await expect(page.locator('.tooltip')).toContainText('March 3, 2026');

	await page.keyboard.press('ArrowRight');
	await expect(grid.getByRole('gridcell', { name: /on March 10, 2026$/ })).toBeFocused();
	await page.keyboard.press('ArrowUp');
	await expect(grid.getByRole('gridcell', { name: /on March 9, 2026$/ })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(grid.getByRole('gridcell', { name: /on March 2, 2026$/ })).toBeFocused();
	await expect(page.locator('.tooltip')).toContainText('March 2, 2026');
	await page.keyboard.press('Escape');
	await expect(page.locator('.tooltip')).toHaveCount(0);
	await page.keyboard.press('Control+End');
	await expect(grid.getByRole('gridcell', { name: /on November 28, 2026$/ })).toBeFocused();
	await page.keyboard.press('Home');
	await expect(grid.locator('td:focus')).toHaveAttribute('data-date', '2025-11-29');
	await expect(grid.locator('td[tabindex="0"]')).toHaveCount(1);

	await page.getByRole('button', { name: 'Show data' }).click();
	await expect(page.getByRole('row', { name: 'March 3, 2026 12 deploys' })).toBeVisible();
});
