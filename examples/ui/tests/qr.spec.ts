import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';

// Matrices rsc.io/qr draws (internal/qrcheck writes them), among them
// the gallery's invite link at level M with each of the eight masks.
type Fixture = { text: string; level: string; mask: number; version: number; rows: string[] };
const fixtures: Fixture[] = JSON.parse(readFileSync(new URL('../../../packages/tern/src/ui/testdata/qr-fixtures.json', import.meta.url), 'utf8'));
const link = 'https://chat.keel.run/?server=matrix.example.org';

const code = (page: Page) => page.getByRole('img', { name: 'QR code for joining Acme' });

/** The modules the page drew, from the SVG path's runs, as rows of 0 and 1. */
async function drawn(page: Page): Promise<string[]> {
	const svg = code(page).locator('svg');
	const [box, d] = await Promise.all([svg.getAttribute('viewBox'), svg.locator('path').getAttribute('d')]);
	const n = Number(box!.split(' ')[2]);
	const size = n - 8; // the quiet zone, 4 modules on each side
	const grid = Array.from({ length: size }, () => Array<string>(size).fill('0'));
	for (const m of d!.matchAll(/M(\d+) (\d+)h(\d+)v1h-\d+z/g)) {
		const [x, y, w] = [Number(m[1]) - 4, Number(m[2]) - 4, Number(m[3])];
		for (let i = 0; i < w; i++) grid[y]![x + i] = '1';
	}
	return grid.map((r) => r.join(''));
}

test('the QR code is an SVG with a quiet zone, black on white', async ({ page }) => {
	await page.goto('/qr');
	const qr = code(page);
	await expect(qr).toBeVisible();
	await expect(qr).toHaveAttribute('data-version', '4');
	const svg = qr.locator('svg');
	await expect(svg).toHaveAttribute('viewBox', '0 0 41 41');
	await expect(svg.locator('rect')).toHaveAttribute('fill', '#fff');
	await expect(svg.locator('path')).toHaveAttribute('fill', '#000');
	const box = (await qr.boundingBox())!;
	expect(box.width).toBe(192);
	expect(box.height).toBe(192);
	await expect(page.getByTestId('qr-info')).toHaveText(/Version 4, 33 × 33 modules, level M, mask \d/);
});

test('the drawn code is what rsc.io/qr draws for the link', async ({ page }) => {
	await page.goto('/qr');
	const rows = await drawn(page);
	const candidates = fixtures.filter((f) => f.text === link && f.level === 'M');
	expect(candidates).toHaveLength(8);
	const match = candidates.filter((f) => f.rows.join() === rows.join());
	expect(match.map((f) => f.mask)).toHaveLength(1);
	await expect(page.getByTestId('qr-info')).toContainText(`mask ${match[0]!.mask}`);
});

test('a browser with BarcodeDetector reads the drawn code back', async ({ page }) => {
	await page.goto('/qr');
	const has = await page.evaluate(async () => {
		const D = (window as unknown as { BarcodeDetector?: { getSupportedFormats(): Promise<string[]> } }).BarcodeDetector;
		return !!D && (await D.getSupportedFormats()).includes('qr_code');
	});
	// Chromium has BarcodeDetector on macOS (headless too, on localhost),
	// not on Linux: there the test above checks the drawing module by
	// module instead.
	test.skip(!has, 'no BarcodeDetector in this browser');
	const text = await page.evaluate(async () => {
		const svg = document.querySelector('[aria-label="QR code for joining Acme"] svg')!;
		const img = new Image();
		img.src = 'data:image/svg+xml,' + encodeURIComponent(new XMLSerializer().serializeToString(svg));
		await img.decode();
		const canvas = document.createElement('canvas');
		canvas.width = canvas.height = 384;
		canvas.getContext('2d')!.drawImage(img, 0, 0, 384, 384);
		const D = (window as unknown as { BarcodeDetector: new (o: object) => { detect(c: HTMLCanvasElement): Promise<{ rawValue: string }[]> } }).BarcodeDetector;
		const found = await new D({ formats: ['qr_code'] }).detect(canvas);
		return found[0]?.rawValue;
	});
	expect(text).toBe(link);
});

test('changing the link or the level redraws the code', async ({ page }) => {
	await page.goto('/qr');
	const qr = code(page);
	await page.getByRole('radio', { name: 'H' }).click();
	await expect(qr).toHaveAttribute('data-level', 'H');
	await expect(qr).toHaveAttribute('data-version', '6');
	await page.getByTestId('qr-value').fill('https://chat.keel.run/join/3f6c1b0e');
	await expect(qr).toHaveAttribute('data-version', '5');
	await page.getByTestId('qr-value').fill('x'.repeat(1300));
	await expect(qr).toContainText('This text is too long for a QR code.');
	// The logo's code is at H.
	await expect(page.getByRole('img', { name: 'QR code for tern.land' })).toHaveAttribute('data-level', 'H');
});

test('without a camera, the scanner offers the paste field', async ({ page }) => {
	await page.goto('/qr');
	const scan = page.getByRole('button', { name: 'Scan QR code' });
	// Where the browser has no BarcodeDetector (headless Chromium on
	// Linux), the page says it can't scan; where it has one, asking for
	// the camera fails without one, and the page says so.
	if (await scan.isVisible()) {
		await scan.click();
		await expect(page.getByRole('status').filter({ hasText: /no camera|Camera access is off|couldn’t start|can’t be scanned/ })).toBeVisible();
	} else {
		await expect(page.getByText('QR codes can’t be scanned here. Paste the link instead.')).toBeVisible();
	}
	const field = page.getByLabel('Or paste the link');
	const go = page.getByRole('button', { name: 'Continue' });
	await expect(go).toBeDisabled();
	await field.fill(`  ${link}  `);
	await go.click();
	await expect(page.getByTestId('qr-scanned')).toHaveText(`Scanned: ${link}`);
	await expect(field).toHaveValue('');
});

test('a fake camera with BarcodeDetector stops its tracks when scanning stops', async ({ page }) => {
	// A stand-in camera and detector: the scanner starts, reads nothing,
	// and stopping it turns the camera off.
	await page.addInitScript(() => {
		const w = window as unknown as Record<string, unknown>;
		w.__stopped = 0;
		class FakeDetector {
			static async getSupportedFormats() {
				return ['qr_code'];
			}
			async detect() {
				return (w.__answer as { rawValue: string }[] | undefined) ?? [];
			}
		}
		w.BarcodeDetector = FakeDetector;
		const canvas = document.createElement('canvas');
		canvas.width = canvas.height = 64;
		Object.defineProperty(navigator, 'mediaDevices', {
			value: {
				async getUserMedia() {
					const s = canvas.captureStream(5);
					for (const t of s.getTracks()) {
						const stop = t.stop.bind(t);
						t.stop = () => {
							(w.__stopped as number)++;
							stop();
						};
					}
					return s;
				}
			}
		});
	});
	await page.goto('/qr');
	await page.getByRole('button', { name: 'Scan QR code' }).click();
	await expect(page.getByLabel('Camera')).toBeVisible();
	await page.getByRole('button', { name: 'Stop scanning' }).click();
	await expect(page.getByLabel('Camera')).toHaveCount(0);
	expect(await page.evaluate(() => (window as unknown as { __stopped: number }).__stopped)).toBe(1);

	// A code read: the scanner answers with its text and stops.
	await page.getByRole('button', { name: 'Scan QR code' }).click();
	await expect(page.getByLabel('Camera')).toBeVisible();
	await page.evaluate((l) => ((window as unknown as { __answer: unknown }).__answer = [{ rawValue: l, format: 'qr_code' }]), link);
	await expect(page.getByTestId('qr-scanned')).toHaveText(`Scanned: ${link}`);
	await expect(page.getByLabel('Camera')).toHaveCount(0);
	expect(await page.evaluate(() => (window as unknown as { __stopped: number }).__stopped)).toBe(2);
});

for (const theme of ['light', 'dark'] as const) {
	test(`the QR page passes axe in ${theme} mode`, async ({ page }) => {
		// Without motion, so axe doesn't measure contrast while the theme fades.
		await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
		await page.goto('/qr');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await expect(code(page)).toBeVisible();
		const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
		expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
	});
}

test('scanQR() rejects with NotSupportedError in a browser, as its availability says', async ({ page }) => {
	await page.goto('/qr');
	await page.getByRole('button', { name: 'Call scanQR()' }).click();
	await expect(page.getByTestId('qr-raw')).toHaveText('Rejected: NotSupportedError');
	await expect(page.getByTestId('qr-can')).toHaveText('scanQRAvailability(): not available: notSupported');
});
