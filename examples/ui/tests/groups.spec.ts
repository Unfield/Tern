import { expect, test } from '@playwright/test';

// The groups page's dialog: Create sits in the footer, outside the form,
// and submits it through form="new-group".
test('a footer submit button submits the form it names', async ({ page }) => {
	await page.goto('/groups');
	await page.getByRole('button', { name: 'New group' }).click();
	const dialog = page.getByRole('dialog', { name: 'New group' });
	await dialog.getByLabel('Group name').fill('Crabs');
	await dialog.getByRole('combobox', { name: 'Members' }).fill('gr');
	await page.getByRole('option', { name: 'Grace Hopper' }).click();
	await dialog.getByRole('button', { name: 'Create' }).click();
	await expect(page.getByRole('status')).toHaveText('Made Crabs with 1 person');
	await expect(dialog).toBeHidden();
});
