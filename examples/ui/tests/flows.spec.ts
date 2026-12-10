import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`flows pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/flows');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
		// The stepper's later steps and the saved banner, too.
		await page.getByLabel('Project name').fill('web');
		await page.getByRole('button', { name: 'Next' }).click();
		await page.getByRole('button', { name: 'Save settings' }).click();
		await audit(page);
	});
}

test('the stepper moves on, back and jumps to done steps', async ({ page }) => {
	await page.goto('/flows');
	const steps = page.getByRole('list', { name: 'Project setup' });
	await expect(steps.locator('[aria-current=step]')).toContainText('Project, step 1 of 4, current');
	const next = page.getByRole('button', { name: 'Next' });
	await expect(next).toBeDisabled();
	await expect(page.getByRole('button', { name: 'Back' })).toHaveCount(0);

	await page.getByLabel('Project name').fill('web');
	await next.click();
	await expect(page.getByRole('heading', { name: 'Domain', level: 3 })).toBeFocused();
	await expect(steps.locator('[aria-current=step]')).toContainText('Domain, step 2 of 4, current');
	await expect(steps.getByRole('listitem').first()).toContainText('Project, step 1 of 4, done');

	await page.getByRole('button', { name: 'Back' }).click();
	await expect(page.getByRole('heading', { name: 'Project', level: 3 })).toBeFocused();
	await expect(page.getByLabel('Project name')).toHaveValue('web');

	await next.click();
	await page.getByRole('textbox', { name: 'Domain' }).fill('app.example.com');
	await next.click();
	await expect(page.getByRole('heading', { name: 'Environment', level: 3 })).toBeFocused();
	// Done steps are buttons when the stepper isn't linear; upcoming ones aren't.
	await expect(steps.getByRole('button')).toHaveCount(2);
	await steps.getByRole('button', { name: /^Project/ }).click();
	await expect(page.getByRole('heading', { name: 'Project', level: 3 })).toBeFocused();

	for (let i = 0; i < 3; i++) await next.click();
	await expect(page.getByRole('heading', { name: 'Review', level: 3 })).toBeFocused();
	await page.getByRole('button', { name: 'Finish' }).click();
	await expect(page.getByTestId('finished')).toHaveText('Project web is set up at app.example.com.');
});

test('a linear stepper reads errors and shrinks to a bar when narrow', async ({ page }) => {
	await page.goto('/flows');
	const vertical = page.getByRole('list', { name: 'Deployment steps' });
	await expect(vertical.locator('[aria-current=step]')).toContainText('Health check, step 3 of 4, needs attention, current');
	await expect(vertical.getByRole('button')).toHaveCount(0);

	const narrow = page.getByTestId('narrow');
	await expect(narrow.getByText('Step 3 of 4: Health check')).toBeVisible();
	await expect(narrow.getByRole('list')).toBeHidden();
});

test('the checklist counts, collapses and is dismissed when done', async ({ page }) => {
	await page.goto('/flows');
	const card = page.getByRole('region', { name: 'Get started' });
	await expect(card.getByText('2 of 5 done')).toBeVisible();
	await expect(card.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '2');
	await expect(card.getByRole('listitem').first()).toContainText('Create your account, done');
	await expect(card.getByRole('listitem').nth(2)).toContainText('Add a domain, next');
	await expect(card.getByRole('link', { name: /^Create a project\s*, done$/ })).toHaveAttribute('href', '#stepper');
	await expect(card.getByRole('listitem').nth(4)).toContainText('Invite your team, not done');
	await expect(card.getByRole('button', { name: 'Dismiss' })).toHaveCount(0);

	const toggle = card.getByRole('button', { name: 'Get started' });
	await expect(toggle).toHaveAttribute('aria-expanded', 'true');
	await toggle.click();
	await expect(toggle).toHaveAttribute('aria-expanded', 'false');
	await expect(card.getByRole('list')).toBeHidden();
	await expect(card.getByText('2 of 5 done')).toBeVisible();
	await toggle.press('Enter');
	await expect(card.getByRole('list')).toBeVisible();

	await card.getByRole('button', { name: 'Add domain' }).click();
	await expect(card.getByText('3 of 5 done')).toBeVisible();
	await expect(card.getByRole('listitem').nth(3)).toContainText('Deploy your first app, next');
	await card.getByRole('button', { name: 'Deploy' }).click();
	await expect(card.getByText('4 of 5 done')).toBeVisible();
	await expect(card.getByRole('button', { name: 'Dismiss' })).toHaveCount(0);
	await card.getByRole('button', { name: 'Invite' }).click();
	await expect(card.getByText('5 of 5 done')).toBeVisible();
	await card.getByRole('button', { name: 'Dismiss' }).click();
	await expect(card).toHaveCount(0);
	await expect(page.getByTestId('checklist-gone')).toBeVisible();
	// Focus moves on to what follows the checklist, not to <body>.
	await expect(page.getByRole('link', { name: 'Billing' })).toBeFocused();
});

test('a dismissed banner stays dismissed after a reload', async ({ page }) => {
	await page.goto('/flows');
	const banner = page.locator('[data-tern-banner="flows-maintenance"]');
	await expect(banner).toContainText('Maintenance on Sunday');
	await expect(banner).not.toHaveAttribute('role');
	await banner.getByRole('button', { name: 'Dismiss' }).click();
	await expect(banner).toHaveCount(0);
	await expect.poll(() => page.evaluate(() => document.activeElement?.tagName)).not.toMatch(/^(BODY|HTML)$/);
	expect(await page.evaluate(() => localStorage.getItem('tern.banner.flows-maintenance'))).toBe('1');

	// The server still renders it; the script in <head> hides it before paint.
	let seen = '';
	await page.exposeFunction('reportBanner', (state: string) => (seen = state));
	await page.addInitScript(() => {
		document.addEventListener('DOMContentLoaded', () => {
			const el = document.querySelector<HTMLElement>('[data-tern-banner="flows-maintenance"]');
			(window as unknown as { reportBanner: (s: string) => void }).reportBanner(!el ? 'missing' : el.offsetParent === null ? 'hidden' : 'shown');
		});
	});
	await page.reload();
	await expect(page.getByRole('heading', { name: 'Flows', level: 1 })).toBeVisible();
	await expect(banner).toHaveCount(0);
	await expect.poll(() => seen).toBe('hidden');
});

test('an announced banner is a status message', async ({ page }) => {
	await page.goto('/flows');
	await page.getByRole('button', { name: 'Save settings' }).click();
	const status = page.getByRole('status').filter({ hasText: 'Settings saved.' });
	await expect(status).toBeVisible();
	await status.getByRole('button', { name: 'Dismiss' }).click();
	await expect(status).toHaveCount(0);
	await expect.poll(() => page.evaluate(() => document.activeElement?.tagName)).not.toMatch(/^(BODY|HTML)$/);
	// Nothing focusable follows it, so focus goes back to the closest one before.
	await expect(page.getByRole('button', { name: 'Save settings' })).toBeFocused();
});

test('a link button is as tall as a button', async ({ page }) => {
	await page.goto('/flows');
	const banner = page.locator('.tern-banner').first();
	const link = await banner.getByRole('link', { name: 'Details' }).evaluate((e) => e.getBoundingClientRect().height);
	// A small button: the same size as the banner's action.
	const button = await page.evaluate(() => {
		const b = document.createElement('button');
		b.className = document.querySelector('.tern-banner .tern-btn')!.className;
		document.querySelector('.tern-banner')!.append(b);
		b.textContent = 'x';
		return b.getBoundingClientRect().height;
	});
	expect(link).toBe(button);
});
