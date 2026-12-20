import { expect, test, type Page } from '@playwright/test';

// Two goto() calls to the same place from one click, as a capturing click
// listener and the link's own handler make: the second joins the first, so
// the page loads its data once and gets one history entry.

/** Counts the data requests the page makes from now on. */
function countData(page: Page) {
	const seen: string[] = [];
	page.on('request', (r) => r.url().includes('/__data.json') && seen.push(r.url()));
	return seen;
}

test('two gotos to the same URL load it once', async ({ page }) => {
	await page.goto('/router');
	const length = await page.evaluate(() => history.length);
	const data = countData(page);
	await page.getByRole('button', { name: 'Next, with two gotos' }).click();
	await expect(page.getByTestId('step')).toHaveText('Step 2');
	await expect(page).toHaveURL(/\/router\?step=2$/);
	expect(data).toHaveLength(1);
	expect(await page.evaluate(() => history.length)).toBe(length + 1);
	// And the page goes on navigating.
	await page.getByRole('button', { name: 'Next, with two gotos' }).click();
	await expect(page.getByTestId('step')).toHaveText('Step 3');
});

test('a link that a capturing listener, its onclick and the router all navigate goes there once', async ({ page }) => {
	await page.goto('/router');
	const length = await page.evaluate(() => history.length);
	await page.getByRole('link', { name: 'Next, navigated twice' }).click();
	await expect(page.getByTestId('step')).toHaveText('Step 2');
	expect(await page.evaluate(() => history.length)).toBe(length + 1);
	await page.goBack();
	await expect(page.getByTestId('step')).toHaveText('Step 1');
});

test('two gotos to another route of the same component, with a query, go there once', async ({ page }) => {
	await page.goto('/router?server=127.0.0.1%3A8448');
	const length = await page.evaluate(() => history.length);
	await page.getByRole('link', { name: 'Room !team:dev' }).click();
	await expect(page.getByTestId('room')).toHaveText('!team:dev');
	await expect(page).toHaveURL(/\/router\/r\/!team%3Adev\?server=127\.0\.0\.1%3A8448$/);
	expect(await page.evaluate(() => history.length)).toBe(length + 1);
	await page.getByRole('link', { name: 'Room !ops:dev' }).click();
	await expect(page.getByTestId('room')).toHaveText('!ops:dev');
});

test('two gotos with a view transition in onNavigate finish', async ({ page }) => {
	await page.goto('/router?vt=1');
	await page.getByRole('button', { name: 'To the end, with two gotos' }).click();
	await expect(page).toHaveURL(/#end$/);
	await page.getByRole('button', { name: 'Next, with two gotos' }).click();
	await expect(page.getByTestId('step')).toHaveText('Step 2');
	expect(await page.evaluate(() => document.title)).toBe('Router · Tern UI');
});
