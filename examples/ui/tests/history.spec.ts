import { expect, test } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

// The history page works in a browser as it does in the app: pushState
// adds entries that back() returns through, and the alerts' onconfirm
// navigates once it has waited.
test('pushState and back() go through entries', async ({ page }) => {
	const problems: string[] = [];
	page.on('pageerror', (e) => problems.push(e.message));
	await page.goto('/more');
	await page.getByRole('link', { name: /^History/ }).click();
	await expect(page.getByTestId('entry')).toHaveText('Entry: none');
	await page.getByRole('button', { name: 'Push an entry' }).click();
	await expect(page.getByTestId('entry')).toHaveText('Entry: 1');
	await expect(page).toHaveURL(/\/history\?entry=1$/);
	await page.getByRole('button', { name: 'Push an entry' }).click();
	await expect(page.getByTestId('entry')).toHaveText('Entry: 2');
	await page.getByRole('button', { name: 'Go back' }).click();
	await expect(page.getByTestId('entry')).toHaveText('Entry: 1');
	await page.getByRole('button', { name: 'Go back' }).click();
	await expect(page.getByTestId('entry')).toHaveText('Entry: none');
	await page.getByRole('button', { name: 'Go back' }).click();
	await expect(page).toHaveURL(/\/more$/);
	expect(problems).toEqual([]);
});

test('an alert whose onconfirm navigates', async ({ page }) => {
	await page.goto('/more');
	await page.getByRole('link', { name: /^History/ }).click();
	await page.getByRole('button', { name: 'Add people after asking' }).click();
	await page.getByRole('alertdialog', { name: 'Add people?' }).getByRole('button', { name: 'Add people' }).click();
	await expect(page).toHaveURL(/\/history\/people$/);
	await expect(page.getByRole('checkbox')).toHaveCount(6);
	await page.getByRole('searchbox', { name: 'Search people' }).fill('gr');
	await expect(page.getByRole('checkbox')).toHaveCount(1);
	await page.getByRole('checkbox').check();
	await page.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(page.getByRole('status')).toHaveText('Added Grace Hopper');
	await page.getByRole('button', { name: 'Cancel' }).click();
	await expect(page).toHaveURL(/\/history$/);
	await page.getByRole('button', { name: 'Leave this page' }).click();
	await page.getByRole('alertdialog', { name: 'Leave this page?' }).getByRole('button', { name: 'Leave' }).click();
	await expect(page).toHaveURL(/\/more$/);
});
