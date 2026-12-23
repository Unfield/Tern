import { expect, test } from '@playwright/test';

// The account page in a browser: what the native app is checked against
// (tests/native/10-account.txt). The page is a 100dvh grid whose lower row
// scrolls on its own; ListRow's fields show their values at the row's
// end, and a long value keeps its row one line high.
for (const touch of [false, true]) {
	test(`account fields are right-aligned and one line high${touch ? ' on touch' : ''}`, async ({ browser }) => {
		const ctx = await browser.newContext(touch ? { hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } } : {});
		const page = await ctx.newPage();
		await page.goto('/chat/account');
		const name = page.getByRole('textbox', { name: 'Name' });
		const email = page.getByRole('textbox', { name: 'Email' });
		await expect(name).toHaveValue('Ada Lovelace');
		for (const f of [name, email]) {
			expect(await f.evaluate((el) => getComputedStyle(el).textAlign)).toBe('end');
		}
		const [nh, eh] = await Promise.all([name.boundingBox(), email.boundingBox()]);
		expect(Math.abs(nh!.height - eh!.height)).toBeLessThan(1);
		// The grid is as tall as the viewport; its list scrolls inside.
		const scrolls = await page.locator('.list').evaluate((el) => el.scrollHeight > el.clientHeight + 1);
		expect(scrolls).toBe(true);
		await ctx.close();
	});
}
