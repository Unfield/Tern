// A QR code encoder (ISO/IEC 18004) for QRCode: byte mode, error
// correction levels L, M, Q and H, versions 1 to 40, and the mask with
// the lowest penalty score. It runs in the browser and in Tern Native
// alike, so a page draws its code without asking the server. The data is
// the text's UTF-8 bytes, which phone cameras and scanner apps read as
// text. qr.test.ts checks the matrices module by module against
// rsc.io/qr, the Go encoder the accounts package uses for two-step QR
// codes (testdata/qr-fixtures.json, written by internal/qrcheck).

/** How much of the code can be damaged and still read: about 7 % (L), 15 % (M), 25 % (Q) or 30 % (H). */
export type QRLevel = 'L' | 'M' | 'Q' | 'H';

/** An encoded QR code. */
export interface QRMatrix {
	/** Modules per side: 17 + 4 × version, without the quiet zone. */
	size: number;
	version: number;
	level: QRLevel;
	/** The mask pattern, 0 to 7. */
	mask: number;
	/** size × size modules, row by row: 1 is dark. */
	modules: Uint8Array;
}

/** encodeQR's options. */
export interface QROptions {
	/** Error correction. Default: M. */
	level?: QRLevel;
	/** The smallest version to use (1 to 40). Default: 1. */
	minVersion?: number;
	/** A fixed mask (0 to 7) instead of the one with the lowest penalty. */
	mask?: number;
}

const LEVELS: QRLevel[] = ['L', 'M', 'Q', 'H'];
// The format information's two bits for each level.
const FORMAT_BITS: Record<QRLevel, number> = { L: 1, M: 0, Q: 3, H: 2 };

// Error correction codewords per block, by level (L, M, Q, H) and version (index 0 unused).
const ECC_PER_BLOCK: number[][] = [
	[-1, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30],
	[-1, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28],
	[-1, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30],
	[-1, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30],
];

// Error correction blocks, by level and version.
const BLOCKS: number[][] = [
	[-1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25],
	[-1, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49],
	[-1, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68],
	[-1, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81],
];

/** The text's UTF-8 bytes; a lone surrogate becomes U+FFFD, as TextEncoder does. */
export function utf8(text: string): number[] {
	const out: number[] = [];
	for (let i = 0; i < text.length; i++) {
		let c = text.charCodeAt(i);
		if (c >= 0xd800 && c <= 0xdbff && i + 1 < text.length) {
			const d = text.charCodeAt(i + 1);
			if (d >= 0xdc00 && d <= 0xdfff) {
				c = 0x10000 + ((c - 0xd800) << 10) + (d - 0xdc00);
				i++;
			}
		}
		if (c >= 0xd800 && c <= 0xdfff) c = 0xfffd;
		if (c < 0x80) out.push(c);
		else if (c < 0x800) out.push(0xc0 | (c >> 6), 0x80 | (c & 63));
		else if (c < 0x10000) out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
		else out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 63), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
	}
	return out;
}

/** The modules of a version that carry data and error correction, in bits. */
function rawDataModules(ver: number): number {
	let n = (16 * ver + 128) * ver + 64;
	if (ver >= 2) {
		const align = Math.floor(ver / 7) + 2;
		n -= (25 * align - 10) * align - 55;
		if (ver >= 7) n -= 36;
	}
	return n;
}

/** The data codewords (bytes) a version holds at a level. */
export function dataCodewords(ver: number, level: QRLevel): number {
	const l = LEVELS.indexOf(level);
	return Math.floor(rawDataModules(ver) / 8) - ECC_PER_BLOCK[l]![ver]! * BLOCKS[l]![ver]!;
}

/** The most bytes a code can hold at a level: 2953 at L, 2331 at M, 1663 at Q, 1273 at H. */
export function maxBytes(level: QRLevel = 'M'): number {
	return dataCodewords(40, level) - 3;
}

// GF(256) with the polynomial x^8 + x^4 + x^3 + x^2 + 1.
function gfMul(x: number, y: number): number {
	let z = 0;
	for (let i = 7; i >= 0; i--) {
		z = (z << 1) ^ ((z >>> 7) * 0x11d);
		z ^= ((y >>> i) & 1) * x;
	}
	return z;
}

function rsDivisor(degree: number): number[] {
	const out = new Array<number>(degree).fill(0);
	out[degree - 1] = 1;
	let root = 1;
	for (let i = 0; i < degree; i++) {
		for (let j = 0; j < degree; j++) {
			out[j] = gfMul(out[j]!, root);
			if (j + 1 < degree) out[j]! ^= out[j + 1]!;
		}
		root = gfMul(root, 2);
	}
	return out;
}

function rsRemainder(data: number[], divisor: number[]): number[] {
	const out = new Array<number>(divisor.length).fill(0);
	for (const b of data) {
		const factor = b ^ (out.shift() as number);
		out.push(0);
		for (let i = 0; i < divisor.length; i++) out[i]! ^= gfMul(divisor[i]!, factor);
	}
	return out;
}

/** The data codewords with their error correction, interleaved by block. */
function addECC(data: number[], ver: number, level: QRLevel): number[] {
	const l = LEVELS.indexOf(level);
	const blocks = BLOCKS[l]![ver]!;
	const eccLen = ECC_PER_BLOCK[l]![ver]!;
	const raw = Math.floor(rawDataModules(ver) / 8);
	const short = blocks - (raw % blocks);
	const shortLen = Math.floor(raw / blocks);
	const divisor = rsDivisor(eccLen);
	const all: number[][] = [];
	for (let i = 0, k = 0; i < blocks; i++) {
		const dat = data.slice(k, k + shortLen - eccLen + (i < short ? 0 : 1));
		k += dat.length;
		const ecc = rsRemainder(dat, divisor);
		if (i < short) dat.push(0);
		all.push(dat.concat(ecc));
	}
	const out: number[] = [];
	for (let i = 0; i < all[0]!.length; i++) {
		for (let j = 0; j < all.length; j++) {
			if (i !== shortLen - eccLen || j >= short) out.push(all[j]![i]!);
		}
	}
	return out;
}

/** The centers of a version's alignment patterns, on each axis. */
function alignmentPositions(ver: number): number[] {
	if (ver === 1) return [];
	const n = Math.floor(ver / 7) + 2;
	const step = ver === 32 ? 26 : Math.ceil((ver * 4 + 4) / (n * 2 - 2)) * 2;
	const out = [6];
	for (let pos = ver * 4 + 10; out.length < n; pos -= step) out.splice(1, 0, pos);
	return out;
}

class Grid {
	readonly size: number;
	readonly dark: Uint8Array;
	readonly fixed: Uint8Array;
	constructor(readonly version: number) {
		this.size = version * 4 + 17;
		this.dark = new Uint8Array(this.size * this.size);
		this.fixed = new Uint8Array(this.size * this.size);
	}
	set(x: number, y: number, dark: boolean) {
		this.dark[y * this.size + x] = dark ? 1 : 0;
		this.fixed[y * this.size + x] = 1;
	}
	functionPatterns() {
		const s = this.size;
		for (let i = 0; i < s; i++) {
			this.set(6, i, i % 2 === 0);
			this.set(i, 6, i % 2 === 0);
		}
		this.finder(3, 3);
		this.finder(s - 4, 3);
		this.finder(3, s - 4);
		const pos = alignmentPositions(this.version);
		const n = pos.length;
		for (let i = 0; i < n; i++) {
			for (let j = 0; j < n; j++) {
				if ((i === 0 && j === 0) || (i === 0 && j === n - 1) || (i === n - 1 && j === 0)) continue;
				for (let dy = -2; dy <= 2; dy++) {
					for (let dx = -2; dx <= 2; dx++) this.set(pos[i]! + dx, pos[j]! + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1);
				}
			}
		}
		this.format('L', 0); // reserved; drawn again with the mask
		this.versionInfo();
	}
	finder(x: number, y: number) {
		for (let dy = -4; dy <= 4; dy++) {
			for (let dx = -4; dx <= 4; dx++) {
				const xx = x + dx;
				const yy = y + dy;
				if (xx < 0 || yy < 0 || xx >= this.size || yy >= this.size) continue;
				const d = Math.max(Math.abs(dx), Math.abs(dy));
				this.set(xx, yy, d !== 2 && d !== 4);
			}
		}
	}
	format(level: QRLevel, mask: number) {
		const data = (FORMAT_BITS[level] << 3) | mask;
		let rem = data;
		for (let i = 0; i < 10; i++) rem = (rem << 1) ^ ((rem >>> 9) * 0x537);
		const bits = ((data << 10) | rem) ^ 0x5412;
		const bit = (i: number) => ((bits >>> i) & 1) !== 0;
		const s = this.size;
		for (let i = 0; i <= 5; i++) this.set(8, i, bit(i));
		this.set(8, 7, bit(6));
		this.set(8, 8, bit(7));
		this.set(7, 8, bit(8));
		for (let i = 9; i < 15; i++) this.set(14 - i, 8, bit(i));
		for (let i = 0; i < 8; i++) this.set(s - 1 - i, 8, bit(i));
		for (let i = 8; i < 15; i++) this.set(8, s - 15 + i, bit(i));
		this.set(8, s - 8, true);
	}
	versionInfo() {
		if (this.version < 7) return;
		let rem = this.version;
		for (let i = 0; i < 12; i++) rem = (rem << 1) ^ ((rem >>> 11) * 0x1f25);
		const bits = (this.version << 12) | rem;
		for (let i = 0; i < 18; i++) {
			const dark = ((bits >>> i) & 1) !== 0;
			const a = this.size - 11 + (i % 3);
			const b = Math.floor(i / 3);
			this.set(a, b, dark);
			this.set(b, a, dark);
		}
	}
	codewords(data: number[]) {
		const s = this.size;
		let i = 0;
		for (let right = s - 1; right >= 1; right -= 2) {
			if (right === 6) right = 5;
			for (let vert = 0; vert < s; vert++) {
				for (let j = 0; j < 2; j++) {
					const x = right - j;
					const up = ((right + 1) & 2) === 0;
					const y = up ? s - 1 - vert : vert;
					if (!this.fixed[y * s + x] && i < data.length * 8) {
						this.dark[y * s + x] = (data[i >>> 3]! >>> (7 - (i & 7))) & 1;
						i++;
					}
				}
			}
		}
	}
	/** XORs the mask over the data modules; applying it twice undoes it. */
	applyMask(mask: number) {
		const s = this.size;
		for (let y = 0; y < s; y++) {
			for (let x = 0; x < s; x++) {
				if (this.fixed[y * s + x]) continue;
				let invert: boolean;
				switch (mask) {
					case 0: invert = (x + y) % 2 === 0; break;
					case 1: invert = y % 2 === 0; break;
					case 2: invert = x % 3 === 0; break;
					case 3: invert = (x + y) % 3 === 0; break;
					case 4: invert = (Math.floor(x / 3) + Math.floor(y / 2)) % 2 === 0; break;
					case 5: invert = ((x * y) % 2) + ((x * y) % 3) === 0; break;
					case 6: invert = (((x * y) % 2) + ((x * y) % 3)) % 2 === 0; break;
					default: invert = (((x + y) % 2) + ((x * y) % 3)) % 2 === 0;
				}
				if (invert) this.dark[y * s + x]! ^= 1;
			}
		}
	}
}

/**
 * The penalty score of a size × size matrix (dark is 1), by the
 * standard's four rules: runs of five or more modules of one color, 2 × 2
 * blocks of one color, patterns that look like a finder, and how far the
 * share of dark modules is from half. The encoder uses the mask with the
 * lowest score.
 */
export function penalty(dark: Uint8Array, size: number): number {
	let score = 0;
	const line = (at: (i: number) => number) => {
		let color = 0;
		let run = 0;
		const history: [number, number, number, number, number, number, number] = [0, 0, 0, 0, 0, 0, 0];
		const push = (len: number) => {
			if (history[0] === 0) len += size; // the light border before the first run
			history.pop();
			history.unshift(len);
		};
		const finders = () => {
			const n = history[1]!;
			const core = n > 0 && history[2] === n && history[3] === n * 3 && history[4] === n && history[5] === n;
			return (core && history[0] >= n * 4 && history[6] >= n ? 1 : 0) + (core && history[6] >= n * 4 && history[0] >= n ? 1 : 0);
		};
		for (let i = 0; i < size; i++) {
			const c = at(i);
			if (c === color) {
				run++;
				if (run === 5) score += 3;
				else if (run > 5) score++;
			} else {
				push(run);
				if (!color) score += finders() * 40;
				color = c;
				run = 1;
			}
		}
		if (color) {
			push(run);
			run = 0;
		}
		push(run + size); // the light border after the last run
		score += finders() * 40;
	};
	for (let y = 0; y < size; y++) line((x) => dark[y * size + x]!);
	for (let x = 0; x < size; x++) line((y) => dark[y * size + x]!);
	for (let y = 0; y < size - 1; y++) {
		for (let x = 0; x < size - 1; x++) {
			const c = dark[y * size + x];
			if (c === dark[y * size + x + 1] && c === dark[(y + 1) * size + x] && c === dark[(y + 1) * size + x + 1]) score += 3;
		}
	}
	let total = 0;
	for (const d of dark) total += d;
	const all = size * size;
	// A real code has an odd size, so never exactly half; 0 for that, not -10.
	score += Math.max(0, Math.ceil(Math.abs(total * 20 - all * 10) / all) - 1) * 10;
	return score;
}

/**
 * Encodes text (as UTF-8, in byte mode) in the smallest QR code that
 * holds it at the level. It throws a RangeError when the text doesn't
 * fit: more than maxBytes(level) bytes.
 */
export function encodeQR(text: string, options: QROptions = {}): QRMatrix {
	const level = options.level ?? 'M';
	if (!LEVELS.includes(level)) throw new RangeError(`QR level ${String(level)}: give L, M, Q or H`);
	const bytes = utf8(text);
	const min = Math.max(1, Math.min(40, Math.floor(options.minVersion ?? 1)));
	let ver = min;
	for (; ; ver++) {
		if (ver > 40) throw new RangeError(`QR code: ${bytes.length} bytes don't fit at level ${level} (at most ${maxBytes(level)})`);
		const count = ver <= 9 ? 8 : 16;
		if (4 + count + bytes.length * 8 <= dataCodewords(ver, level) * 8) break;
	}
	const capacity = dataCodewords(ver, level) * 8;
	const bits: number[] = [];
	const put = (v: number, n: number) => {
		for (let i = n - 1; i >= 0; i--) bits.push((v >>> i) & 1);
	};
	put(4, 4);
	put(bytes.length, ver <= 9 ? 8 : 16);
	for (const b of bytes) put(b, 8);
	put(0, Math.min(4, capacity - bits.length));
	put(0, (8 - (bits.length % 8)) % 8);
	const data: number[] = [];
	for (let i = 0; i < bits.length; i += 8) {
		let b = 0;
		for (let j = 0; j < 8; j++) b = (b << 1) | bits[i + j]!;
		data.push(b);
	}
	for (let pad = 0xec; data.length < capacity / 8; pad ^= 0xec ^ 0x11) data.push(pad);

	const g = new Grid(ver);
	g.functionPatterns();
	g.codewords(addECC(data, ver, level));
	let mask = options.mask ?? -1;
	if (mask < 0 || mask > 7) {
		let best = Infinity;
		for (let m = 0; m < 8; m++) {
			g.applyMask(m);
			g.format(level, m);
			const p = penalty(g.dark, g.size);
			if (p < best) {
				best = p;
				mask = m;
			}
			g.applyMask(m);
		}
	}
	g.applyMask(mask);
	g.format(level, mask);
	return { size: g.size, version: ver, level, mask, modules: g.dark };
}

/**
 * An SVG path of the dark modules, one subpath per horizontal run, in
 * module units moved by offset (the quiet zone): what QRCode draws.
 */
export function qrPath(m: QRMatrix, offset = 0): string {
	let d = '';
	for (let y = 0; y < m.size; y++) {
		let x = 0;
		while (x < m.size) {
			if (!m.modules[y * m.size + x]) {
				x++;
				continue;
			}
			const start = x;
			while (x < m.size && m.modules[y * m.size + x]) x++;
			d += `M${start + offset} ${y + offset}h${x - start}v1h${start - x}z`;
		}
	}
	return d;
}
