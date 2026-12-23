import { expect, test, type Page } from '@playwright/test';

// The Toaster on the Toasts page: the stack, swipes, promises, buttons,
// updates, the hotkey, reduced motion and phone widths.

const region = (page: Page) => page.getByRole('region', { name: 'Notifications' });
const toast = (page: Page, text: string | RegExp) => region(page).locator('li[data-toast]:not([aria-hidden])', { hasText: text });

async function open(page: Page) {
	await page.goto('/toasts');
	await expect(page.getByRole('heading', { name: 'Toasts', level: 1 })).toBeVisible();
}

test('toasts stack, and open into a list on hover', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Stack of four' }).click();
	await expect(toast(page, 'Preview is ready')).toBeVisible();
	await expect(region(page).locator('li[data-toast]')).toHaveCount(4);
	await expect(region(page)).toHaveAttribute('data-expanded', 'false');
	// Three show; the oldest waits behind them, hidden.
	await expect(toast(page, 'Build queued')).toHaveCSS('opacity', '0');
	// The newest is in front; the two behind it are scaled down and peek out above it.
	const front = toast(page, 'Preview is ready');
	await expect(front).toHaveAttribute('data-front', '');
	await expect(toast(page, 'Bundle is 12% larger')).toHaveClass(/behind/);
	await page.waitForTimeout(500);
	const f = (await front.boundingBox())!;
	const b = (await toast(page, 'Bundle is 12% larger').boundingBox())!;
	expect(b.y).toBeLessThan(f.y);
	expect(f.y - b.y).toBeLessThan(20);
	expect(b.width).toBeLessThan(f.width);

	// Hovering opens the stack: the toasts sit one above the other.
	await front.hover();
	await expect(region(page)).toHaveAttribute('data-expanded', 'true');
	await page.waitForTimeout(500);
	const boxes = await Promise.all(['Preview is ready', 'Bundle is 12% larger', 'Tests passed'].map(async (t) => (await toast(page, t).boundingBox())!));
	expect(boxes[1]!.y + boxes[1]!.height).toBeLessThanOrEqual(boxes[0]!.y);
	expect(boxes[2]!.y + boxes[2]!.height).toBeLessThanOrEqual(boxes[1]!.y);
	expect(boxes[1]!.width).toBe(boxes[0]!.width);
	// The timers wait while it is open.
	await page.waitForTimeout(5500);
	await expect(toast(page, 'Tests passed')).toBeVisible();
	await page.mouse.move(10, 10);
	await expect(region(page)).toHaveAttribute('data-expanded', 'false');
});

test('a toast swiped toward its edge is dismissed; a short drag snaps back', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Default' }).click();
	const t = toast(page, 'Event created');
	await expect(t).toBeVisible();
	await page.waitForTimeout(500);
	const box = (await t.boundingBox())!;
	const x = box.x + 40;
	const y = box.y + box.height / 2;
	// Up, away from the bottom edge: it barely moves and comes back.
	await page.mouse.move(x, y);
	await page.mouse.down();
	await page.mouse.move(x, y - 30, { steps: 5 });
	await page.mouse.move(x, y - 60, { steps: 5 });
	await page.mouse.up();
	await expect(t).toBeVisible();
	// A short drag down snaps back too.
	await page.mouse.move(x, y);
	await page.mouse.down();
	await page.mouse.move(x, y + 20, { steps: 10 });
	await page.waitForTimeout(150);
	await page.mouse.up();
	await page.waitForTimeout(300);
	await expect(t).toBeVisible();
	// Down past the threshold throws it off.
	await page.mouse.move(x, y);
	await page.mouse.down();
	await page.mouse.move(x, y + 30, { steps: 5 });
	await page.mouse.move(x, y + 70, { steps: 5 });
	await page.mouse.up();
	await expect(region(page).locator('li[data-toast]', { hasText: 'Event created' })).toHaveCount(0);
});

test('a promise shows loading, then its result', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Promise' }).click();
	const t = region(page).locator('li[data-toast]').first();
	await expect(t).toContainText('Deploying…');
	await expect(t).toHaveAttribute('data-tone', 'loading');
	await expect(t.locator('.spinner')).toBeVisible();
	await expect(t).toContainText('Deployed to preview-1.example.com', { timeout: 8000 });
	await expect(t).toHaveAttribute('data-tone', 'success');
	// The same toast turned into the result.
	await expect(region(page).locator('li[data-toast]')).toHaveCount(1);
});

test('the action and cancel buttons run and close the toast', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Action', exact: true }).click();
	await toast(page, 'Message archived').getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByTestId('last-toast')).toHaveText('Last button: undo');
	await expect(region(page).locator('li[data-toast]', { hasText: 'Message archived' })).toHaveCount(0);

	await page.getByRole('button', { name: 'Action and cancel' }).click();
	await toast(page, 'Delete 3 files?').getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByTestId('last-toast')).toHaveText('Last button: cancel');
	await expect(region(page).locator('li[data-toast]', { hasText: 'Delete 3 files?' })).toHaveCount(0);
});

test('a toast updated by its id changes in place', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Update by id' }).click();
	const t = region(page).locator('li[data-toast="upload"]');
	await expect(t).toContainText('Uploading 3 files…');
	await expect(t).toContainText('Uploading 2 of 3…');
	await expect(t).toContainText('Uploaded 3 files');
	await expect(t).toHaveAttribute('data-tone', 'success');
	await expect(region(page).locator('li[data-toast]')).toHaveCount(1);
});

test('dismiss all closes every toast; errors and important toasts are assertive', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'Success' }).click();
	await page.getByRole('button', { name: 'Error' }).click();
	await page.getByRole('button', { name: 'Info' }).click();
	await page.getByRole('button', { name: 'Important' }).click();
	await expect(region(page).locator('li[data-toast]')).toHaveCount(4);
	const urgent = region(page).locator('ol[aria-live="assertive"]');
	await expect(urgent).toContainText('Could not save');
	await expect(urgent).toContainText('Payment failed');
	await expect(region(page).locator('ol[aria-live="polite"]')).toContainText('A new version is available');
	await page.getByRole('button', { name: 'Dismiss all' }).click();
	await expect(region(page).locator('li[data-toast]')).toHaveCount(0);
});

test('Alt+T focuses the newest toast, and Escape closes it', async ({ page }) => {
	await open(page);
	await expect(region(page)).toHaveAttribute('aria-keyshortcuts', 'Alt+T');
	await page.getByRole('button', { name: 'Success' }).click();
	await page.getByRole('button', { name: 'Warning' }).click();
	await expect(toast(page, 'Your trial ends in 3 days')).toBeVisible();
	await page.keyboard.press('Alt+t');
	await expect(toast(page, 'Your trial ends in 3 days')).toBeFocused();
	await expect(region(page)).toHaveAttribute('data-expanded', 'true');
	await page.keyboard.press('Escape');
	await expect(region(page).locator('li[data-toast]', { hasText: 'Your trial ends in 3 days' })).toHaveCount(0);
	// The focus moves on to the next toast.
	await expect(toast(page, 'Changes saved')).toBeFocused();
	await page.keyboard.press('Escape');
	await expect(region(page).locator('li[data-toast]')).toHaveCount(0);
});

test.describe('reduced motion', () => {
	test.use({ reducedMotion: 'reduce' });
	test('toasts fade rather than move', async ({ page }) => {
		await open(page);
		await page.getByRole('button', { name: 'Default' }).click();
		const t = toast(page, 'Event created');
		await expect(t).toBeVisible();
		await expect(t).toHaveCSS('transition-property', 'opacity');
	});
});

test.describe('phone width', () => {
	test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });
	test('toasts span the screen, and a tap opens the stack', async ({ page }) => {
		await open(page);
		await page.getByRole('button', { name: 'Success' }).click();
		await page.getByRole('button', { name: 'Info' }).click();
		const t = toast(page, 'A new version is available');
		await expect(t).toBeVisible();
		await page.waitForTimeout(500);
		const box = (await t.boundingBox())!;
		expect(box.x).toBe(16);
		expect(box.width).toBe(390 - 32);
		await t.locator('.message').tap();
		await expect(region(page)).toHaveAttribute('data-expanded', 'true');
		// A tap elsewhere closes it again.
		await page.getByRole('heading', { name: 'Toasts', level: 1 }).tap();
		await expect(region(page)).toHaveAttribute('data-expanded', 'false');
	});
});

test('positions, rich colours and the close button follow the Toaster props', async ({ page }) => {
	await open(page);
	await page.getByRole('button', { name: 'top-center' }).click();
	const t = toast(page, 'Shown top center');
	await expect(t).toBeVisible();
	await page.waitForTimeout(500);
	const box = (await t.boundingBox())!;
	expect(box.y).toBeLessThan(40);
	expect(Math.abs(box.x + box.width / 2 - 640)).toBeLessThan(2);
	await page.getByRole('switch', { name: 'Rich colours' }).click();
	await page.getByRole('switch', { name: 'Close button' }).click();
	await page.getByRole('button', { name: 'Success' }).click();
	const s = toast(page, 'Changes saved');
	await expect(s).toHaveClass(/rich/);
	await expect(s.getByRole('button', { name: 'Dismiss' })).toHaveCount(0);
	expect(await s.evaluate((el) => getComputedStyle(el).backgroundColor)).not.toBe(await page.evaluate(() => getComputedStyle(document.body).backgroundColor));
});
