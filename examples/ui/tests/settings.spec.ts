import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`settings pass axe in ${theme} mode`, async ({ page }) => {
		const problems: string[] = [];
		page.on('pageerror', (e) => problems.push(e.message));
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/settings');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await expect(page.getByRole('group', { name: 'Notifications' })).toBeVisible();
		await audit(page);
		expect(problems).toEqual([]);
	});
}

test('each row is one control with its role', async ({ page }) => {
	await page.goto('/settings');
	const notifications = page.getByRole('group', { name: 'Notifications' });
	// A group is a list of its rows, with the header as its name and the footer under it.
	await expect(notifications.getByRole('listitem')).toHaveCount(4);
	await expect(notifications).toContainText('Previews show a message');
	// Switch rows are switches named by their label; the whole row toggles it.
	const allow = page.getByRole('switch', { name: 'Allow notifications' });
	const sounds = page.getByRole('switch', { name: 'Sounds' });
	await expect(allow).toBeChecked();
	await expect(sounds).not.toBeChecked();
	await page.getByText('Sounds', { exact: true }).click();
	await expect(sounds).toBeChecked();
	await allow.press('Space');
	await expect(allow).not.toBeChecked();
	// Sounds depends on notifications: disabled with them off.
	await expect(sounds).toBeDisabled();
	// A link row is one link, its value in its name, with a chevron.
	const language = page.getByRole('link', { name: 'Language English' });
	await expect(language).toHaveAttribute('href', '/rtl');
	await expect(language.locator('svg.chevron')).toHaveCount(1);
	// A field row: a text field named by its label.
	const name = page.getByRole('textbox', { name: 'Name' });
	await expect(name).toHaveValue('Ada Lovelace');
	await name.fill('Grace Hopper');
	await expect(page.getByRole('link', { name: /^Grace Hopper/ })).toBeVisible();
	await page.getByRole('textbox', { name: 'Email' }).fill('grace@example.com');
	// A field fills its row's height, also empty and without a placeholder.
	const status = page.getByRole('textbox', { name: 'Status' });
	await expect(status).toHaveValue('');
	const [field, row] = await status.evaluate((el) => [el.getBoundingClientRect().height, el.closest('.row')!.getBoundingClientRect().height]);
	expect(field).toBeGreaterThanOrEqual(row - 1);
	await page.getByText('Status', { exact: true }).click();
	await expect(status).toBeFocused();
	// Buttons: a destructive one is red and has no chevron; a disabled one can't be pressed.
	const out = page.getByRole('button', { name: 'Sign out' });
	await expect(out.locator('svg.chevron')).toHaveCount(0);
	const red = await out.locator('.label').evaluate((el) => getComputedStyle(el).color);
	const plain = await page.getByRole('button', { name: 'Help' }).locator('.label').evaluate((el) => getComputedStyle(el).color);
	expect(red).not.toBe(plain);
	await expect(page.getByRole('button', { name: /Export data/ })).toBeDisabled();
	await out.click();
	await expect(page.getByRole('status').filter({ hasText: 'Signed out' })).toBeVisible();
	// Static rows: the device, from deviceInfo() in a browser.
	await expect(page.getByRole('group', { name: 'About this device' })).toContainText(/Platform\s*web/);
});

test('the rows have hairlines between them, inset past the icon', async ({ page }) => {
	await page.goto('/settings');
	const rows = page.getByRole('group', { name: 'Notifications' }).getByRole('listitem');
	const first = await rows.nth(0).locator('.body').evaluate((el) => getComputedStyle(el).borderTopWidth);
	const second = await rows.nth(1).locator('.body').evaluate((el) => ({ width: getComputedStyle(el).borderTopWidth, left: el.getBoundingClientRect().left }));
	const rowLeft = await rows.nth(1).evaluate((el) => el.getBoundingClientRect().left);
	expect(first).toBe('0px');
	expect(parseFloat(second.width)).toBeGreaterThan(0);
	expect(second.left - rowLeft).toBeGreaterThan(30);
});

test('a chat list: search filters, Return fires search, the header has the account and compose', async ({ page }) => {
	await page.goto('/chat/list');
	const search = page.getByRole('searchbox', { name: 'Search chats' });
	await expect(page.getByRole('link', { name: 'Ada Lovelace' })).toHaveAttribute('href', '/settings');
	await expect(page.getByRole('link', { name: 'New chat' })).toHaveAttribute('href', '/chat/room');
	const chats = page.getByRole('list', { name: 'Chats' }).getByRole('listitem');
	await expect(chats).toHaveCount(6);
	await search.fill('grace');
	await expect(chats).toHaveCount(1);
	await expect(chats.first()).toContainText('Grace Hopper');
	await search.press('Enter');
	await expect(page.getByRole('status')).toHaveText('Searched for “grace”');
	await search.fill('nobody');
	await expect(page.getByText('No chats match “nobody”')).toBeVisible();
	await audit(page);
});

test('a details page: switches start as their state, the page is its own scroll container', async ({ page }) => {
	await page.goto('/chat/details');
	await expect(page.getByRole('switch', { name: 'Pinned' })).toBeChecked();
	await expect(page.getByRole('switch', { name: 'Muted' })).not.toBeChecked();
	// On once the page's data comes in, after the first render.
	await expect(page.getByRole('switch', { name: 'Synced' })).toBeChecked();
	await expect(page.getByRole('switch', { name: 'Notify me' })).toBeChecked();
	await page.getByRole('switch', { name: 'Muted' }).click();
	await expect(page.getByRole('switch', { name: 'Muted' })).toBeChecked();
	await audit(page);
});

test('signing in replaces the sign-in page with the chat list', async ({ page }) => {
	await page.goto('/more');
	await page.goto('/chat/signin');
	await page.getByRole('button', { name: /sign in/i }).click();
	await expect(page).toHaveURL(/\/chat\/list\?large/);
	await expect(page.getByRole('heading', { level: 1, name: 'Chats' })).toBeVisible();
	await page.goBack();
	await expect(page).toHaveURL(/\/more$/);
});
