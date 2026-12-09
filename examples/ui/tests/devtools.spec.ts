import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`dev tools pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/devtools');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
	});
}

test('code blocks are highlighted on the server and copy their code', async ({ page, context }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/devtools');
	const code = page.getByRole('region', { name: 'src/routes/items/page.server.go' });
	await expect(code.locator('.t-keyword', { hasText: 'func' })).toBeVisible();
	await expect(code.locator('.marked')).toHaveCount(2);
	await page.getByRole('button', { name: 'Copy code' }).first().click();
	await expect(page.getByRole('status').filter({ hasText: 'Copied' })).toHaveCount(1);
	expect(await page.evaluate(() => navigator.clipboard.readText())).toContain('func Load(c *kit.Ctx)');
});

test('the diff marks added and removed lines', async ({ page }) => {
	await page.goto('/devtools');
	const diff = page.getByRole('region', { name: 'tern.json' });
	await expect(diff.locator('ins')).toHaveCount(2);
	await expect(diff.locator('del')).toHaveCount(1);
	await expect(diff.locator('del')).toContainText('Removed: "regions": ["fra"]');
});

test('the timeline marks the current step', async ({ page }) => {
	await page.goto('/devtools');
	const steps = page.getByRole('list', { name: 'Deployment steps' });
	await expect(steps.locator('[aria-current=step]')).toContainText('Upload, in progress');
});

test('the log renders only what is in view, searches and follows', async ({ page }) => {
	await page.goto('/devtools');
	const log = page.getByRole('region', { name: 'Build output' }).last();
	const rows = log.getByRole('listitem');
	expect(await rows.count()).toBeLessThan(60);
	await expect(log.getByText('GET /items?page=10 200 39ms')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Follow' })).toHaveAttribute('aria-pressed', 'true');

	await log.evaluate((el) => (el.scrollTop = 0));
	await expect(page.getByRole('button', { name: 'Follow' })).toHaveAttribute('aria-pressed', 'false');
	await expect(log.getByText('go tool tern build -out')).toBeVisible();
	await page.getByRole('button', { name: 'Stream new lines' }).click();
	// A line arrives every 400ms: any count past the 307 it started with.
	await expect(page.getByText(/^3(0[89]|[1-9]\d) lines$/)).toBeVisible();
	await expect(log.getByText('/health')).toHaveCount(0);
	await page.getByRole('button', { name: 'Jump to latest' }).click();
	await expect(log.getByText('/health').first()).toBeVisible();
	await page.getByRole('button', { name: 'Stop streaming' }).click();

	await page.getByRole('searchbox', { name: 'Search the log' }).fill('warning');
	await expect(page.getByRole('status').filter({ hasText: '1 match' })).toBeVisible();
	await expect(log.locator('mark')).toHaveText('warning');
});

test('the tree moves with the arrow keys', async ({ page }) => {
	await page.goto('/devtools');
	const tree = page.getByRole('tree', { name: 'Project files' });
	await tree.getByRole('treeitem', { name: '+page.svelte' }).focus();
	await page.keyboard.press('ArrowLeft');
	await expect(tree.getByRole('treeitem', { name: /^routes/ })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(tree.getByRole('treeitem', { name: /^routes/ })).toHaveAttribute('aria-expanded', 'false');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('file')).toHaveText('app');
	await page.keyboard.press('t');
	await expect(tree.getByRole('treeitem', { name: 'tern.json' })).toBeFocused();
	await page.keyboard.press('Home');
	await expect(tree.getByRole('treeitem', { name: /^src/ })).toBeFocused();
});

test('settings controls post as form fields', async ({ page }) => {
	await page.goto('/devtools');
	const domains = page.getByRole('textbox', { name: 'Domains' });
	await domains.fill('api.example.com,');
	await expect(page.getByTestId('summary')).toContainText('3 domains');
	await domains.press('Backspace');
	await expect(domains).toHaveValue('api.example.com');
	// Leaving the field keeps what was typed, so the click adds it back first.
	await page.getByRole('button', { name: 'Remove example.com', exact: true }).click();
	await expect(page.getByTestId('summary')).toContainText('2 domains');

	await page.getByRole('button', { name: 'Show value 1' }).click();
	await expect(page.getByRole('textbox', { name: 'Value of DATABASE_URL' })).toHaveValue('postgres://app@db/app');
	await page.getByRole('button', { name: 'Add another' }).click();
	await expect(page.getByRole('textbox', { name: 'Key 3' })).toBeFocused();
	await page.getByRole('textbox', { name: 'Key 3' }).fill('1BAD');
	await expect(page.getByText('Use letters, digits and underscores')).toBeVisible();
	await page.getByRole('button', { name: 'Remove row 3' }).click();

	const replicas = page.getByRole('spinbutton', { name: 'Replicas' });
	await page.getByRole('button', { name: 'Increase' }).first().click();
	await expect(replicas).toHaveValue('3');
	await replicas.fill('10');
	await expect(page.getByRole('button', { name: 'Increase' }).first()).toBeDisabled();

	const form = page.locator('form.settings');
	const posted = await form.evaluate((f: HTMLFormElement) => [...new FormData(f).entries()].filter(([, v]) => typeof v === 'string'));
	expect(posted).toEqual([
		['env_key', 'DATABASE_URL'],
		['env_value', 'postgres://app@db/app'],
		['env_key', 'SESSION_SECRET'],
		['env_value', 'not-a-real-secret'],
		['domains', 'www.example.com'],
		['domains', 'api.example.com']
	]);
});

test('the file upload lists, checks and removes files', async ({ page }) => {
	await page.goto('/devtools');
	const input = page.getByLabel('Static files');
	await input.setInputFiles([
		{ name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello') },
		{ name: 'app.exe', mimeType: 'application/octet-stream', buffer: Buffer.from('MZ') }
	]);
	const list = page.getByRole('list', { name: 'Chosen files' });
	await expect(list.getByRole('listitem')).toHaveCount(1);
	await expect(list).toContainText('notes.txt');
	await expect(page.getByRole('listitem').filter({ hasText: 'app.exe isn’t a type this takes.' })).toBeVisible();
	expect(await input.evaluate((el: HTMLInputElement) => el.files?.length)).toBe(1);
	await page.getByRole('button', { name: 'Remove notes.txt' }).click();
	await expect(list).toHaveCount(0);
	expect(await input.evaluate((el: HTMLInputElement) => el.files?.length)).toBe(0);
});
