import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { dataCodewords, encodeQR, maxBytes, penalty, qrPath, utf8, type QRLevel } from './qr.js';

// Matrices that rsc.io/qr draws (internal/qrcheck writes them).
type Fixture = { text: string; level: QRLevel; mask: number; version: number; rows: string[] };
const fixtures: Fixture[] = JSON.parse(readFileSync(new URL('./testdata/qr-fixtures.json', import.meta.url), 'utf8'));

function rows(m: ReturnType<typeof encodeQR>): string[] {
	const out: string[] = [];
	for (let y = 0; y < m.size; y++) {
		let r = '';
		for (let x = 0; x < m.size; x++) r += m.modules[y * m.size + x] ? '1' : '0';
		out.push(r);
	}
	return out;
}

describe('encodeQR', () => {
	it('draws what rsc.io/qr draws, module by module', () => {
		expect(fixtures.length).toBeGreaterThan(40);
		const masks = new Set<number>();
		const levels = new Set<string>();
		for (const f of fixtures) {
			const m = encodeQR(f.text, { level: f.level, mask: f.mask });
			expect(m.version, `${JSON.stringify(f.text.slice(0, 40))} ${f.level}`).toBe(f.version);
			const have = rows(m);
			for (let y = 0; y < f.rows.length; y++) {
				if (have[y] !== f.rows[y]) {
					const x = [...f.rows[y]!].findIndex((c, i) => have[y]![i] !== c);
					throw new Error(`${JSON.stringify(f.text.slice(0, 40))} level ${f.level} mask ${f.mask}: module (${x}, ${y}) differs`);
				}
			}
			masks.add(f.mask);
			levels.add(f.level);
		}
		expect(masks.size).toBe(8);
		expect(levels.size).toBe(4);
		expect(Math.max(...fixtures.map((f) => f.version))).toBe(40);
	});

	it('holds the standard capacities', () => {
		expect(maxBytes('L')).toBe(2953);
		expect(maxBytes('M')).toBe(2331);
		expect(maxBytes('Q')).toBe(1663);
		expect(maxBytes('H')).toBe(1273);
		expect(dataCodewords(1, 'L')).toBe(19);
		expect(dataCodewords(1, 'H')).toBe(9);
		expect(dataCodewords(10, 'M')).toBe(216);
	});

	it('picks the smallest version and grows with the level', () => {
		expect(encodeQR('a', { level: 'L' }).version).toBe(1);
		expect(encodeQR('a'.repeat(17), { level: 'L' }).version).toBe(1);
		expect(encodeQR('a'.repeat(18), { level: 'L' }).version).toBe(2);
		const url = 'https://chat.keel.run/?server=matrix.example.com';
		const sizes = (['L', 'M', 'Q', 'H'] as const).map((level) => encodeQR(url, { level }).version);
		expect(sizes).toEqual([...sizes].sort((a, b) => a - b));
		expect(encodeQR('a', { minVersion: 5 }).size).toBe(37);
		expect(encodeQR('x'.repeat(2953), { level: 'L' }).size).toBe(177);
	});

	it('throws a RangeError for text that does not fit', () => {
		expect(() => encodeQR('x'.repeat(2954), { level: 'L' })).toThrow(RangeError);
		expect(() => encodeQR('x'.repeat(1274), { level: 'H' })).toThrow(/at most 1273/);
		expect(() => encodeQR('x', { level: 'X' as QRLevel })).toThrow(RangeError);
	});

	it('chooses the mask with the lowest penalty', () => {
		for (const text of ['https://tern.land', 'Hello, world!', 'otpauth://totp/Acme?secret=JBSWY3DPEHPK3PXP']) {
			const best = encodeQR(text);
			const scores = Array.from({ length: 8 }, (_, mask) => {
				const m = encodeQR(text, { mask });
				return penalty(m.modules, m.size);
			});
			expect(penalty(best.modules, best.size)).toBe(Math.min(...scores));
			expect(scores.indexOf(Math.min(...scores))).toBe(best.mask);
		}
	});

	it('is the same for the same text', () => {
		expect(rows(encodeQR('same'))).toEqual(rows(encodeQR('same')));
	});
});

describe('penalty', () => {
	it('scores runs, blocks, finder-like patterns and balance', () => {
		// All light, 5 × 5: every row and column is one run of 5 (3 + 0),
		// 16 2 × 2 blocks (3 each), and 0 % dark ((ceil(10) - 1) × 10).
		expect(penalty(new Uint8Array(25), 5)).toBe(10 * 3 + 16 * 3 + 90);
		// A checkerboard: no runs, no blocks, half dark.
		const board = new Uint8Array(36).map((_, i) => ((i % 6) + Math.floor(i / 6)) % 2);
		expect(penalty(board, 6)).toBe(0);
		// A 1:1:3:1:1 row with light space around it scores the finder rule.
		const finder = [1, 0, 1, 1, 1, 0, 1];
		const size = 7;
		const m = new Uint8Array(size * size);
		finder.forEach((d, x) => (m[x] = d));
		expect(penalty(m, size)).toBeGreaterThanOrEqual(40);
	});
});

describe('utf8', () => {
	it('encodes as TextEncoder does', () => {
		for (const s of ['', 'abc', 'Grüße', '東京', '🦅', 'a\ud800b']) {
			expect(utf8(s)).toEqual([...new TextEncoder().encode(s)]);
		}
	});
});

describe('qrPath', () => {
	it('draws one subpath per run of dark modules, moved by the quiet zone', () => {
		const m = { size: 3, version: 1, level: 'M' as const, mask: 0, modules: new Uint8Array([1, 1, 0, 0, 0, 0, 0, 1, 1]) };
		expect(qrPath(m, 4)).toBe('M4 4h2v1h-2zM5 6h2v1h-2z');
		const real = encodeQR('https://tern.land');
		let dark = 0;
		for (const d of real.modules) dark += d;
		const area = [...qrPath(real).matchAll(/h(\d+)/g)].reduce((a, r) => a + Number(r[1]), 0);
		expect(area).toBe(dark);
	});
});
