// Colors for ColorPicker: hex strings ("#0f766e") and the hue, saturation
// and value (brightness) the picker's area and hue slider move.

export type RGB = { r: number; g: number; b: number };
/** Hue in degrees (0–360), saturation and value from 0 to 1. */
export type HSV = { h: number; s: number; v: number };

/**
 * Reads a hex color as people type or paste it: "#0f766e", "0F766E",
 * "#abc". Returns it as lowercase "#rrggbb", or null.
 */
export function normalizeHex(text: string | null | undefined): string | null {
	const s = (text ?? '').trim().replace(/^#/, '').toLowerCase();
	if (/^[0-9a-f]{3}$/.test(s)) return '#' + [...s].map((c) => c + c).join('');
	if (/^[0-9a-f]{6}$/.test(s)) return '#' + s;
	return null;
}

export function hexToRgb(hex: string): RGB | null {
	const n = normalizeHex(hex);
	if (!n) return null;
	return { r: parseInt(n.slice(1, 3), 16), g: parseInt(n.slice(3, 5), 16), b: parseInt(n.slice(5, 7), 16) };
}

export function rgbToHex({ r, g, b }: RGB): string {
	const c = (x: number) => Math.min(255, Math.max(0, Math.round(x))).toString(16).padStart(2, '0');
	return `#${c(r)}${c(g)}${c(b)}`;
}

export function rgbToHsv({ r, g, b }: RGB): HSV {
	const [R, G, B] = [r / 255, g / 255, b / 255];
	const max = Math.max(R, G, B);
	const d = max - Math.min(R, G, B);
	let h = 0;
	if (d) {
		if (max === R) h = ((G - B) / d) % 6;
		else if (max === G) h = (B - R) / d + 2;
		else h = (R - G) / d + 4;
		h *= 60;
		if (h < 0) h += 360;
	}
	return { h, s: max ? d / max : 0, v: max };
}

export function hsvToRgb({ h, s, v }: HSV): RGB {
	const f = (n: number) => {
		const k = (n + h / 60) % 6;
		return (v - v * s * Math.max(0, Math.min(k, 4 - k, 1))) * 255;
	};
	return { r: f(5), g: f(3), b: f(1) };
}

export const hexToHsv = (hex: string): HSV | null => {
	const rgb = hexToRgb(hex);
	return rgb ? rgbToHsv(rgb) : null;
};
export const hsvToHex = (hsv: HSV): string => rgbToHex(hsvToRgb(hsv));

/** WCAG relative luminance, 0 (black) to 1 (white). */
export function luminance({ r, g, b }: RGB): number {
	const lin = (c: number) => {
		const x = c / 255;
		return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
	};
	return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

/** Black or white, whichever reads better on the color: for a check mark on a swatch. */
export function contrastText(hex: string): '#000000' | '#ffffff' {
	const rgb = hexToRgb(hex);
	if (!rgb) return '#000000';
	const l = luminance(rgb);
	return (l + 0.05) / 0.05 >= 1.05 / (l + 0.05) ? '#000000' : '#ffffff';
}
