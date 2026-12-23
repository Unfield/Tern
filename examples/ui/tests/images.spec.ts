import { expect, test } from '@playwright/test';

// The images page in a browser: what the native app is checked against
// (tests/native/7-images.txt). PNGs from a Blob load, and an image without
// a size in a flex figure is as tall as its picture.
test('blob images load and an unsized image takes its picture’s size', async ({ page }) => {
	const problems: string[] = [];
	page.on('pageerror', (e) => problems.push(e.message));
	await page.goto('/images');
	for (const name of ['Tiny', 'Avatar', 'Gradient']) {
		await expect(page.getByText(`${name} blob loaded`)).toBeVisible();
	}
	await expect(page.getByText('img.src = … loaded')).toBeVisible();
	await expect(page.getByText('Unsized image loaded')).toBeVisible();
	const unsized = await page.getByAltText('Unsized avatar').boundingBox();
	expect(unsized!.width).toBeGreaterThan(100);
	expect(Math.abs(unsized!.height - unsized!.width)).toBeLessThan(1); // a square picture
	const sized = page.getByAltText('Gradient with a size');
	await expect.poll(() => sized.evaluate((i: HTMLImageElement) => i.complete && i.naturalWidth)).toBe(160);
	const box = await sized.boundingBox();
	expect(Math.abs(box!.height - box!.width)).toBeLessThan(1); // the picture's ratio, once loaded
	const contained = await page.getByAltText('Contained gradient').boundingBox();
	expect(Math.round(contained!.height)).toBe(120);
	expect(problems).toEqual([]);
});

test('a tall picture in a figure with aspect-ratio and max-height fills the capped height', async ({ page }) => {
	await page.goto('/images');
	await expect(page.getByText('Tall image loaded')).toBeVisible();
	// The figure: 17rem wide, its ratio's height (1182px) capped at 20rem.
	const fig = (await page.getByTestId('tall').boundingBox())!;
	expect(Math.round(fig.width)).toBe(272 + 2);
	expect(Math.round(fig.height)).toBe(320 + 2);
	// The image fills it; object-fit: contain shows the picture about 4.6rem wide.
	const img = (await page.getByAltText('A tall gradient').boundingBox())!;
	expect(Math.round(img.width)).toBe(272);
	expect(Math.round(img.height)).toBe(320);
});
