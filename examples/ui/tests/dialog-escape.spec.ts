import { expect, test, type Page } from '@playwright/test';

// Escape closes a <dialog> at once, but its close event comes some
// milliseconds later. What opens it in between must win over that event.

/** Makes every dialog's close event come late, so that gap is long enough to act in. */
async function lateClose(page: Page) {
	await page.addInitScript(() => {
		addEventListener(
			'close',
			(e) => {
				if (!e.isTrusted) return;
				e.stopImmediatePropagation();
				const late = (window as any).late;
				if (late) setTimeout(() => (e.target as Element).dispatchEvent(new Event('close')), late);
				(window as any).closes = ((window as any).closes ?? 0) + 1;
			},
			true
		);
		(window as any).late = 600;
	});
}

/** Waits until the late close event is through. */
const settle = (page: Page) => page.waitForTimeout(900);

test('the hotkey opens the palette right after Escape', async ({ page }) => {
	await lateClose(page);
	await page.goto('/inputs');
	const palette = page.getByRole('dialog', { name: 'Command palette' });
	await expect(async () => {
		await page.keyboard.press('ControlOrMeta+k');
		await expect(palette).toBeVisible({ timeout: 500 });
	}).toPass();
	await page.keyboard.press('Escape');
	await expect(palette).toBeHidden({ timeout: 300 });
	await page.keyboard.press('ControlOrMeta+k');
	await expect(palette).toBeVisible();
	await expect(palette.getByRole('combobox')).toBeFocused();
	await settle(page);
	await expect(palette).toBeVisible();
	// And it still closes.
	await page.keyboard.press('ControlOrMeta+k');
	await expect(palette).toBeHidden();
});

test('a dialog opens again right after Escape', async ({ page }) => {
	await lateClose(page);
	await page.goto('/');
	const dialog = page.getByRole('dialog', { name: 'Delete this project?' });
	const opener = page.getByTestId('open-dialog');
	await opener.click();
	await expect(dialog).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden({ timeout: 300 });
	await expect(opener).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(dialog).toBeVisible();
	await settle(page);
	// One Escape is one close.
	expect(await page.evaluate(() => (window as any).closes)).toBe(1);
	await expect(dialog).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
});

test('leaving a file picker without a file keeps the dialog open', async ({ page }) => {
	await page.goto('/');
	const dialog = page.getByRole('dialog', { name: 'Delete this project?' });
	await page.getByTestId('open-dialog').click();
	await expect(dialog).toBeVisible();
	// A file input's cancel event bubbles, unlike a dialog's.
	await dialog.evaluate((d) => {
		const input = document.createElement('input');
		input.type = 'file';
		d.querySelector('.panel')!.append(input);
		input.dispatchEvent(new Event('cancel', { bubbles: true }));
	});
	await page.waitForTimeout(200);
	await expect(dialog).toBeVisible();
});
