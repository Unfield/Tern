// Screenshot tests: every region of every demo page, in light and dark
// mode, at desktop and phone width. A changed pixel shows up as a diff.
//
// Fonts render differently on macOS and Linux, and CI runs on Linux, so the
// baselines in __screenshots__ come from Linux and these tests skip
// elsewhere. Regenerate them with the "UI snapshots" workflow, or with
// `make ui-snapshots` on Linux.
import { existsSync, readdirSync } from 'node:fs';
import { expect, test, type Locator, type Page } from '@playwright/test';

test.skip(process.platform !== 'linux', 'baselines are Linux screenshots');

// Until the first baselines are committed there is nothing to compare with,
// unless this run writes them.
const baselines = new URL('./__screenshots__/', import.meta.url);
const hasBaselines = existsSync(baselines) && readdirSync(baselines).some((f) => f.endsWith('.png'));
test.beforeEach(({}, info) => {
	info.skip(!hasBaselines && !['all', 'changed'].includes(info.config.updateSnapshots), 'no baselines yet: run the UI snapshots workflow');
});

type Target = { name: string; at: (page: Page) => Locator };

// Each page's regions: its top-level sections, found by their headings, and
// the extra targets listed here for pages that are not split into sections.
const pages: { path: string; name: string; extra?: Target[]; mask?: (page: Page) => Locator[] }[] = [
	{ path: '/', name: 'components', extra: [{ name: 'site-header', at: (p) => p.locator('body header').first() }] },
	{ path: '/inputs', name: 'inputs' },
	{ path: '/layout', name: 'layout' },
	{ path: '/sizes', name: 'sizes' },
	{
		path: '/data',
		name: 'data',
		extra: [
			{ name: 'stats', at: (p) => p.locator('main .stats') },
			...['traffic', 'visitors', 'sources', 'visits-by-source', 'stacked', 'browsers'].map((name, i) => ({ name: `chart-${name}`, at: (p: Page) => p.locator('main .charts > *').nth(i) })),
			{ name: 'table', at: (p) => p.locator('main .tern-datatable') }
		]
	},
	{ path: '/overlays', name: 'overlays' },
	{ path: '/devtools', name: 'devtools' },
	{ path: '/flows', name: 'flows', extra: [{ name: 'banner', at: (p) => p.locator('main > :first-child') }] },
	{ path: '/dashboards', name: 'dashboards' },
	{ path: '/inspect', name: 'inspect' },
	{ path: '/chat', name: 'chat' },
	{ path: '/chat/edge', name: 'chat-edge', extra: [{ name: 'thread', at: (p) => p.locator('main .frame') }] },
	// "Page opened" counts from the real time the page loaded.
	{ path: '/time', name: 'time', mask: (p) => [p.getByTestId('relative').locator('li').last()] },
	{
		path: '/pages',
		name: 'pages',
		extra: [
			{ name: 'header', at: (p) => p.locator('main header').first() },
			...['General', 'Preview deployments', 'Domains', 'Members', 'Invite', 'Webhooks', 'Delete project'].map((name) => ({ name: `section-${name.toLowerCase().replace(/ /g, '-')}`, at: (p: Page) => p.getByRole('region', { name }) }))
		]
	},
	{ path: '/auth/signin', name: 'signin', extra: [{ name: 'form', at: (p) => p.locator('main .center > *').first() }] },
	{ path: '/auth/signup', name: 'signup', extra: [{ name: 'form', at: (p) => p.locator('main .center > *').first() }] },
	{ path: '/auth/consent', name: 'consent', extra: [{ name: 'form', at: (p) => p.locator('main .center > *').first() }] },
	{ path: '/form', name: 'form', extra: [{ name: 'card', at: (p) => p.locator('main > section').first() }] },
	{
		path: '/editor',
		name: 'editor',
		extra: [
			{ name: 'form', at: (p) => p.locator('main form') },
			{ name: 'environment', at: (p) => p.locator('main .tern-code-editor').nth(1) },
			{ name: 'read-only', at: (p) => p.locator('main .tern-code-editor').nth(2) }
		]
	}
];

const widths = { desktop: { width: 1280, height: 800 }, phone: { width: 390, height: 844 } };

for (const [width, viewport] of Object.entries(widths)) {
	for (const theme of ['light', 'dark'] as const) {
		test.describe(`${width} ${theme}`, () => {
			test.use({ viewport, colorScheme: theme, reducedMotion: 'reduce' });

			for (const p of pages) {
				test(p.name, async ({ page }) => {
					await page.clock.setFixedTime('2026-11-10T12:00:00Z');
					await page.goto(p.path);
					if (theme === 'dark') {
						await page.getByTestId('theme').click();
						await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
					}
					await page.evaluate(() => document.fonts.ready);

					const targets: Target[] = [...(p.extra ?? [])];
					for (const id of await page.locator('main > section[aria-labelledby]').evaluateAll((s) => s.map((e) => e.getAttribute('aria-labelledby')!))) {
						targets.push({ name: id, at: (pg) => pg.locator(`main > section[aria-labelledby="${id}"]`) });
					}
					expect(targets.length, 'a page with nothing to compare').toBeGreaterThan(0);

					const mask = p.mask?.(page) ?? [];
					for (const t of targets) {
						await expect.soft(t.at(page), t.name).toHaveScreenshot(`${p.name}-${t.name}-${width}-${theme}.png`, { mask });
					}
				});
			}
		});
	}
}
