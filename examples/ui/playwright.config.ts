import { defineConfig, devices } from '@playwright/test';

// E2E_PORT lets two checkouts run their suites side by side.
const port = Number(process.env.E2E_PORT) || 4178;

export default defineConfig({
	testDir: 'tests',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? [['github'], ['list']] : 'list',
	use: { baseURL: `http://localhost:${port}`, trace: 'retain-on-failure' },
	// Screenshots for tests/visual.spec.ts. They are taken on Linux only (see
	// that file), so the names carry no platform.
	snapshotPathTemplate: '{testDir}/__screenshots__/{arg}{ext}',
	expect: {
		// A count, not a ratio: a ratio grows with the region, and on the
		// largest one (about a million pixels) 0.1% would let through a small
		// button made 2px taller, which changes about 140 pixels.
		toHaveScreenshot: { animations: 'disabled', caret: 'hide', scale: 'css', maxDiffPixels: 20 }
	},
	projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
	webServer: {
		command: `go tool tern build -o build/e2e && PORT=${port} ./build/e2e`,
		url: `http://localhost:${port}/`,
		reuseExistingServer: !process.env.CI,
		timeout: 180_000
	}
});
