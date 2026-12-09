// ANSI escape codes in logs: SGR colors and styles become classes and
// styles; every other escape sequence is dropped.

export interface AnsiSegment {
	text: string;
	/** Classes: f0–f15 and b0–b15 for the 16 colors, bold, dim, italic, underline. */
	classes: string;
	/** Inline colors from 256-color and 24-bit codes. */
	style: string;
}

interface Pen {
	fg: string | number | null;
	bg: string | number | null;
	bold: boolean;
	dim: boolean;
	italic: boolean;
	underline: boolean;
}

const fresh = (): Pen => ({ fg: null, bg: null, bold: false, dim: false, italic: false, underline: false });

// eslint-disable-next-line no-control-regex
const escape = /\x1b\[([0-9;:?]*)([A-Za-z])|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[()][A-Za-z0-9]|\x1b[=>78]|\r/g;

/** Splits a line with ANSI codes into styled pieces. */
export function parseAnsi(line: string): AnsiSegment[] {
	if (!line.includes('\x1b') && !line.includes('\r')) return [{ text: line, classes: '', style: '' }];
	const out: AnsiSegment[] = [];
	let pen = fresh();
	let at = 0;
	const emit = (text: string) => {
		if (!text) return;
		const cls: string[] = [];
		let style = '';
		if (typeof pen.fg === 'number') cls.push(`f${pen.fg}`);
		else if (pen.fg) style += `color:${pen.fg};`;
		if (typeof pen.bg === 'number') cls.push(`b${pen.bg}`);
		else if (pen.bg) style += `background:${pen.bg};`;
		if (pen.bold) cls.push('bold');
		if (pen.dim) cls.push('dim');
		if (pen.italic) cls.push('italic');
		if (pen.underline) cls.push('underline');
		const seg = { text, classes: cls.join(' '), style };
		const prev = out[out.length - 1];
		if (prev && prev.classes === seg.classes && prev.style === seg.style) prev.text += text;
		else out.push(seg);
	};
	for (const m of line.matchAll(escape)) {
		emit(line.slice(at, m.index));
		at = (m.index ?? 0) + m[0].length;
		if (m[2] === 'm') pen = apply(pen, m[1] ?? '');
	}
	emit(line.slice(at));
	return out.length ? out : [{ text: '', classes: '', style: '' }];
}

function apply(pen: Pen, params: string): Pen {
	const p = params === '' ? [0] : params.split(/[;:]/).map((x) => (x === '' ? 0 : Number(x)));
	pen = { ...pen };
	for (let i = 0; i < p.length; i++) {
		const n = p[i]!;
		if (n === 0) pen = fresh();
		else if (n === 1) pen.bold = true;
		else if (n === 2) pen.dim = true;
		else if (n === 3) pen.italic = true;
		else if (n === 4) pen.underline = true;
		else if (n === 22) pen.bold = pen.dim = false;
		else if (n === 23) pen.italic = false;
		else if (n === 24) pen.underline = false;
		else if (n >= 30 && n <= 37) pen.fg = n - 30;
		else if (n >= 90 && n <= 97) pen.fg = n - 90 + 8;
		else if (n === 39) pen.fg = null;
		else if (n >= 40 && n <= 47) pen.bg = n - 40;
		else if (n >= 100 && n <= 107) pen.bg = n - 100 + 8;
		else if (n === 49) pen.bg = null;
		else if (n === 38 || n === 48) {
			let color: string | number | null = null;
			if (p[i + 1] === 5 && p[i + 2] !== undefined) {
				color = xterm(p[i + 2]!);
				i += 2;
			} else if (p[i + 1] === 2 && p[i + 4] !== undefined) {
				color = `rgb(${p[i + 2]},${p[i + 3]},${p[i + 4]})`;
				i += 4;
			}
			if (n === 38) pen.fg = color;
			else pen.bg = color;
		}
	}
	return pen;
}

/** A 256-color code: the 16 theme colors stay classes, the rest become rgb(). */
function xterm(n: number): string | number {
	if (n < 16) return n;
	if (n >= 232) {
		const v = 8 + (n - 232) * 10;
		return `rgb(${v},${v},${v})`;
	}
	n -= 16;
	const level = (x: number) => (x === 0 ? 0 : 55 + x * 40);
	return `rgb(${level(Math.floor(n / 36))},${level(Math.floor(n / 6) % 6)},${level(n % 6)})`;
}

/** The text of a line without its escape codes. */
export function stripAnsi(line: string): string {
	return line.replace(escape, '');
}
