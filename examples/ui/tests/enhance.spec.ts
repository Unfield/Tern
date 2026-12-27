import { expect, test } from '@playwright/test';

// enhance and pan as attachments, and as the actions they were before.

test.beforeEach(async ({ page }) => {
	await page.goto('/enhance');
	// Gone if the browser loads the page again, as a form without enhance does.
	await page.evaluate(() => ((window as unknown as { __same: boolean }).__same = true));
});

for (const id of ['attach', 'use']) {
	test(`enhance posts in the background and resets the form (${id})`, async ({ page }) => {
		const form = page.getByTestId(id);
		await form.getByRole('textbox').fill('milk');
		await form.getByRole('button').click();
		await expect(page.getByTestId('saved')).toHaveText('Saved: milk');
		await expect(form.getByRole('textbox')).toHaveValue('');
		expect(await page.evaluate(() => (window as unknown as { __same?: boolean }).__same)).toBe(true);
	});

	test(`enhance runs the submit function, and a new one after a change (${id})`, async ({ page }) => {
		const form = page.getByTestId(`${id}-submit`);
		await form.getByRole('textbox').fill('milk');
		await form.getByRole('button').click();
		await expect(page.getByTestId('saved')).toHaveText('Saved: first milk');
		await page.getByRole('button', { name: 'Swap the function' }).click();
		await form.getByRole('textbox').fill('bread');
		await form.getByRole('button').click();
		await expect(page.getByTestId('saved')).toHaveText('Saved: second bread');
		await expect(page.getByTestId('ran')).toHaveText('Function ran: 2');
	});

	test(`pan reports a drag (${id})`, async ({ page }) => {
		const target = page.getByTestId(`pan-${id}`);
		await target.scrollIntoViewIfNeeded();
		const box = (await target.boundingBox())!;
		await page.mouse.move(box.x + 20, box.y + 20);
		await page.mouse.down();
		await page.mouse.move(box.x + 70, box.y + 20, { steps: 3 });
		await expect(page.getByTestId('dragged')).toHaveText('Dragged: move 50');
		await page.mouse.up();
		await expect(page.getByTestId('dragged')).toHaveText('Dragged: end 50');
	});
}

test('the forms can go and come back', async ({ page }) => {
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(e.message));
	await page.getByRole('button', { name: 'Remove the forms' }).click();
	await expect(page.getByTestId('attach')).toHaveCount(0);
	await page.getByRole('button', { name: 'Show the forms' }).click();
	const form = page.getByTestId('attach');
	await form.getByRole('textbox').fill('eggs');
	await form.getByRole('button').click();
	await expect(page.getByTestId('saved')).toHaveText('Saved: eggs');
	expect(errors).toEqual([]);
});
