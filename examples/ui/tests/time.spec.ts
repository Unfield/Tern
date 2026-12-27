import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`time components pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/time');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
		// Open, with the presets and the calendar, and with an error showing.
		await page.getByRole('button', { name: /^Period/ }).click();
		await expect(page.getByRole('dialog')).toBeVisible();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.getByRole('textbox', { name: 'Schedule', exact: true }).fill('61 * * * *');
		await page.getByRole('textbox', { name: 'Schedule', exact: true }).blur();
		await expect(page.getByRole('alert')).toBeVisible();
		await audit(page);
	});
}

test('the title of a week across two years fits a phone', async ({ page }) => {
	await page.clock.install({ time: new Date('2026-12-29T12:00:00') });
	await page.setViewportSize({ width: 375, height: 800 });
	await page.goto('/time');
	const title = page.locator('.tern-eventcalendar .title');
	await expect(title).toHaveText(/2026.*2027/);
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
	const box = (await title.boundingBox())!;
	const calendar = (await page.locator('.tern-eventcalendar').boundingBox())!;
	expect(box.x + box.width).toBeLessThanOrEqual(calendar.x + calendar.width + 1);
	// Whole buttons beside it.
	const next = (await page.getByRole('button', { name: 'Next week' }).boundingBox())!;
	expect(Math.abs(next.width - next.height)).toBeLessThanOrEqual(1);
});

/** A local date as YYYY-MM-DD, n days from today. */
const day = (page: Page, n: number) =>
	page.evaluate((n) => {
		const d = new Date();
		d.setDate(d.getDate() + n);
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
	}, n);

const posted = (page: Page, form: string) => page.locator(form).evaluate((f: HTMLFormElement) => [...new FormData(f).entries()].map(([k, v]) => [k, String(v)]));

test('a date range comes from a preset, with the keyboard', async ({ page }) => {
	await page.goto('/time');
	const trigger = page.getByRole('button', { name: /^Period/ });
	await expect(trigger).toContainText('Pick dates');
	await trigger.click();
	const dialog = page.getByRole('dialog', { name: 'Choose dates' });
	const presets = dialog.getByRole('list', { name: 'Ranges' });
	await expect(presets.getByRole('button', { name: 'Today' })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await expect(presets.getByRole('button', { name: 'Last 7 days' })).toBeFocused();
	await page.keyboard.press('End');
	await expect(presets.getByRole('button', { name: 'Last 90 days' })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await expect(presets.getByRole('button', { name: 'Today' })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');

	await expect(dialog).toHaveCount(0);
	await expect(trigger).toBeFocused();
	await expect(trigger).toContainText('Last 7 days');
	const [start, end] = [await day(page, -6), await day(page, 0)];
	await expect(page.getByTestId('period')).toHaveText(`${start} – ${end}`);
	expect(await posted(page, 'form.time-form')).toEqual([
		['period', start],
		['period_end', end],
		['billing', '2026-03-03'],
		['billing_end', '2026-03-09']
	]);

	// The chosen preset is marked when it opens again.
	await trigger.click();
	await expect(presets.getByRole('button', { name: 'Last 7 days' })).toHaveAttribute('aria-pressed', 'true');
	await page.keyboard.press('Escape');
	await expect(dialog).toHaveCount(0);
	await expect(trigger).toBeFocused();
});

test('a date range comes from the calendar, and changes only once complete', async ({ page }) => {
	await page.goto('/time');
	const trigger = page.getByRole('button', { name: /^Billing period/ });
	await expect(trigger).toHaveText('Mar 3 – Mar 9, 2026');
	await trigger.click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('button', { name: 'November 2026' })).toHaveAttribute('aria-pressed', 'false');
	const grid = dialog.getByRole('grid');
	await expect(grid).toHaveAccessibleName('March 2026');
	await grid.locator('[data-date="2026-03-10"]').click();
	// Half a range: the value hasn't changed yet.
	await page.keyboard.press('Escape');
	await expect(trigger).toHaveText('Mar 3 – Mar 9, 2026');

	await trigger.click();
	await grid.locator('[data-date="2026-03-10"]').click();
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(dialog).toHaveCount(0);
	await expect(trigger).toHaveText('Mar 10 – Mar 18, 2026');

	await trigger.click();
	await dialog.getByRole('button', { name: 'Q4 2026' }).click();
	await expect(trigger).toHaveText('Q4 2026');
	const form = await posted(page, 'form.time-form');
	expect(form.slice(2)).toEqual([
		['billing', '2026-10-01'],
		['billing_end', '2026-12-31']
	]);
});

test('relative times read from now and show the exact time on hover and focus', async ({ page }) => {
	await page.goto('/time');
	const times = page.getByTestId('relative').locator('time');
	await expect(times).toHaveText(['42 seconds ago', '3 minutes ago', 'in 2 hours', '2 days ago', 'just now', '3 minutes ago']);
	await expect(times.first()).toHaveAttribute('datetime', '2026-11-10T11:59:18.000Z');

	const tip = page.getByRole('tooltip').first();
	await times.first().focus();
	await expect(tip).toBeVisible();
	await expect(tip).toContainText('2026');
	await expect(times.first()).toHaveAttribute('aria-describedby', (await tip.getAttribute('id'))!);
	await page.keyboard.press('Escape');
	await expect(tip).toBeHidden();

	await times.nth(2).hover();
	await expect(page.locator('[role=tooltip]').nth(2)).toBeVisible();
});

test('relative times share one timer and keep up with the clock', async ({ page }) => {
	await page.clock.install({ time: new Date('2026-11-10T12:00:00Z') });
	await page.goto('/time');
	const live = page.getByTestId('relative').locator('time').last();
	await expect(live).toHaveText('3 minutes ago');
	await page.clock.runFor(2 * 60_000);
	await expect(live).toHaveText('5 minutes ago');
	// The ones with a fixed now don't move.
	await expect(page.getByTestId('relative').locator('time').first()).toHaveText('42 seconds ago');
});

test('durations are compact, with ISO datetimes and full words for screen readers', async ({ page }) => {
	await page.goto('/time');
	const times = page.getByTestId('durations').locator('time');
	await expect(times.locator('[aria-hidden=true]')).toHaveText(['380 ms', '4.2 s', '1m 42s', '2h 5m', '3d 4h']);
	await expect(times.locator('.tern-sr-only')).toHaveText(['380 milliseconds', '4.2 seconds', '1 minute 42 seconds', '2 hours 5 minutes', '3 days 4 hours']);
	const datetimes = await times.evaluateAll((els) => els.map((e) => e.getAttribute('datetime')));
	expect(datetimes).toEqual(['PT0.38S', 'PT4.2S', 'PT1M42S', 'PT2H5M', 'P3DT4H']);
});

test('the cron input describes the schedule, lists next runs and shows errors', async ({ page }) => {
	await page.goto('/time');
	const input = page.getByRole('textbox', { name: 'Schedule', exact: true });
	await expect(input).toHaveAccessibleDescription(/At 09:00 on Monday/);
	const runs = page.getByRole('list', { name: 'Next runs (UTC)' }).first();
	await expect(runs.locator('time')).toHaveCount(3);
	await expect(runs.locator('time').first()).toHaveAttribute('datetime', '2026-11-16T09:00:00.000Z');

	await input.fill('*/15 9-17 * * mon-fri');
	await expect(page.getByText('Every 15 minutes between 09:00 and 17:59 on Monday through Friday')).toBeVisible();
	await expect(page.getByTestId('schedule')).toHaveText('*/15 9-17 * * mon-fri');

	await input.fill('0 25 * * *');
	await expect(page.getByRole('alert')).toHaveText('Hour: “25” is not between 0 and 23.');
	await expect(input).toHaveAttribute('aria-invalid', 'true');
	await expect(input).toHaveAccessibleDescription(/Hour: “25” is not between 0 and 23\./);
	expect(await input.evaluate((el: HTMLInputElement) => el.validity.valid)).toBe(false);

	await input.fill('@every 90s');
	await expect(page.getByRole('alert')).toHaveCount(0);
	await expect(input).not.toHaveAttribute('aria-invalid', 'true');
	await expect(page.getByText('Every 90 seconds')).toBeVisible();

	await input.fill('* * *');
	await input.press('Tab');
	await expect(page.getByRole('alert')).toContainText('A cron expression has 5 fields');
});

test('cron presets fill the input from a menu', async ({ page }) => {
	await page.goto('/time');
	await page.getByRole('button', { name: 'Presets' }).click();
	await page.getByRole('menuitem', { name: /Every hour/ }).click();
	const input = page.getByRole('textbox', { name: 'Schedule', exact: true });
	await expect(input).toHaveValue('0 * * * *');
	await expect(input).toHaveAccessibleDescription(/Every hour$/);

	await page.getByRole('button', { name: 'Presets' }).focus();
	await page.keyboard.press('ArrowDown');
	// The menu opens on the next frame; keys before that go to the button.
	await expect(page.locator('[role=menuitem]:focus')).toHaveCount(1);
	await page.keyboard.press('End');
	await page.keyboard.press('Enter');
	await expect(input).toHaveValue('0 0 1 * *');
	expect(await posted(page, 'form.cron-form')).toEqual([
		['schedule', '0 0 1 * *'],
		['backup', '30 2 * * *']
	]);
});

test('a menu opened by keyboard under a resting pointer keeps keyboard focus', async ({ page }) => {
	await page.goto('/time');
	const presets = page.getByRole('button', { name: 'Presets' });
	const input = page.getByRole('textbox', { name: 'Schedule', exact: true });
	for (let i = 0; i < 5; i++) {
		// The pointer rests on an item, and the menu closes under it.
		await presets.click();
		await page.getByRole('menuitem', { name: /Every hour/ }).click();
		await expect(input).toHaveValue('0 * * * *');
		// Reopened by keyboard while the pointer stays put, during the exit.
		await presets.focus();
		await page.keyboard.press('ArrowDown');
		await expect(page.locator('[role=menuitem]:focus')).toHaveCount(1);
		await page.keyboard.press('End');
		await expect(page.locator('[role=menuitem]:focus')).toHaveAttribute('data-label', /first of every month/);
		await page.keyboard.press('Enter');
		await expect(input).toHaveValue('0 0 1 * *');
	}
});

test('cron next runs follow the time zone', async ({ page }) => {
	await page.goto('/time');
	const backup = page.getByRole('textbox', { name: 'Backup schedule' });
	await expect(backup).toHaveAccessibleDescription('At 02:30');
	const runs = page.getByRole('list', { name: 'Next runs (Europe/Berlin)' });
	// 02:30 in Berlin is 01:30 UTC in winter.
	await expect(runs.locator('time').first()).toHaveAttribute('datetime', '2026-11-11T01:30:00.000Z');
});
