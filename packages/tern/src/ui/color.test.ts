import { describe, expect, it } from 'vitest';
import { contrastText, hexToHsv, hexToRgb, hsvToHex, normalizeHex, rgbToHex } from './color.js';

describe('color', () => {
	it('reads hex colors as people type them', () => {
		expect(normalizeHex('#0F766E')).toBe('#0f766e');
		expect(normalizeHex('0f766e')).toBe('#0f766e');
		expect(normalizeHex(' #abc ')).toBe('#aabbcc');
		expect(normalizeHex('#abcd')).toBeNull();
		expect(normalizeHex('teal')).toBeNull();
		expect(normalizeHex('')).toBeNull();
	});
	it('converts between hex and RGB', () => {
		expect(hexToRgb('#ff8000')).toEqual({ r: 255, g: 128, b: 0 });
		expect(rgbToHex({ r: 255, g: 127.6, b: -3 })).toBe('#ff8000');
		expect(hexToRgb('nope')).toBeNull();
	});
	it('converts to HSV and back without drift', () => {
		expect(hexToHsv('#ff0000')).toEqual({ h: 0, s: 1, v: 1 });
		expect(hexToHsv('#000000')).toEqual({ h: 0, s: 0, v: 0 });
		const teal = hexToHsv('#0f766e')!;
		expect(Math.round(teal.h)).toBe(175);
		for (const hex of ['#0f766e', '#dc2626', '#7c3aed', '#ffffff', '#808080', '#000000', '#ca8a04']) {
			expect(hsvToHex(hexToHsv(hex)!)).toBe(hex);
		}
		expect(hsvToHex({ h: 120, s: 1, v: 1 })).toBe('#00ff00');
		expect(hsvToHex({ h: 240, s: 0.5, v: 0.5 })).toBe('#404080');
	});
	it('picks a readable mark for a swatch', () => {
		expect(contrastText('#ffffff')).toBe('#000000');
		expect(contrastText('#facc15')).toBe('#000000');
		expect(contrastText('#0f766e')).toBe('#ffffff');
		expect(contrastText('#000000')).toBe('#ffffff');
	});
});
