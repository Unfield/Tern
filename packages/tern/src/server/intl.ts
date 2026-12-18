// Intl for the engines that have none: the server renderer's QuickJS and
// Tern Native's (QuickJS in tern native dev, the compiled runtime in a
// release build). Many libraries create formatters when they load, and
// apps format numbers and dates for their users.
//
// The locale data comes from CLDR, as Node's ICU has it: intl-data.ts,
// which scripts/intl-data.mjs writes. It covers en (en-US), en-GB, de,
// de-AT, de-CH, fr, es, it, nl, pt (Brazil) and ja; another locale of
// the same language uses its language's data, and any other language is
// formatted as en-US. For those locales the output is ICU's, character
// for character, for the options docs/native/platforms.md lists; the
// tests compare it with Node's.
//
// The default locale and time zone are en-US and the engine's local time
// on the server; Tern Native sets them to the phone's (setIntlDefaults).
import { CURRENCY_DIGITS, LOCALE_DATA } from './intl-data.js';

type Opts = Record<string, unknown>;
type Part = { type: string; value: string };
type Table = { p: string[]; i: string };
type ByCategory = Record<string, string>;
type Units = Record<string, { f: ByCategory; p: ByCategory; a?: Record<string, string> }>;

interface Data {
	n: {
		dec: string;
		grp: string;
		/** A currency's decimal and group separators, where they differ (de-AT). */
		cdec?: string;
		cgrp?: string;
		minus: string;
		plus: string;
		pct: string;
		mg: number;
		nan: string;
		inf: string;
		d: [string, string];
		p: [string, string];
		c: [string, string];
		sym: Record<string, string>;
		nsym: Record<string, string>;
		k: { s: (0 | [number, ByCategory])[]; l: (0 | [number, ByCategory])[] };
	};
	d: {
		M: Names;
		L?: Names;
		E: Names;
		c?: Names;
		am: string;
		pm: string;
		dp: Table;
		tp: Table;
		/** A weekday and a time: their glue by width and the time's kind, and the exceptions. */
		wg: Record<string, string>[];
		wx: Record<string, string>;
		g: string[];
		gi: string;
		ds: string[];
		ts: string[];
		sg: string[];
		utc: string;
		utcl: string;
		gmt: string;
		gmtl: string;
		gmt0: string;
	};
	r: { l: Units; s?: Units; n?: Units };
	l: Record<string, [string, string, string, string]>;
}
type Names = { l: string[]; s: string[]; n: string[] };

// Defaults: the locale and time zone used when none is given.

let defaultLocale = (): string => 'en-US';
let defaultZone = (): string | undefined => undefined;

/**
 * Sets where the default locale and time zone come from: Tern Native
 * passes the phone's. Internal.
 */
export function setIntlDefaults(d: { locale?: () => string; timeZone?: () => string | undefined }): void {
	if (d.locale) defaultLocale = d.locale;
	if (d.timeZone) defaultZone = d.timeZone;
}

// Locales.

/** A tag in its canonical case, without extensions: de_de-u-nu-latn is de-DE. */
function canonical(tag: string): string {
	const parts = String(tag).replace(/_/g, '-').split('-');
	const out: string[] = [];
	for (let i = 0; i < parts.length; i++) {
		const p = parts[i]!;
		if (i > 0 && p.length === 1) break; // -u-…, -x-…
		if (i === 0) out.push(p.toLowerCase());
		else if (p.length === 4 && /^[a-z]+$/i.test(p)) out.push(p[0]!.toUpperCase() + p.slice(1).toLowerCase());
		else if (p.length === 2 || /^\d{3}$/.test(p)) out.push(p.toUpperCase());
		else out.push(p.toLowerCase());
	}
	return out.join('-');
}

// The English locales written like the US; the others are like en-GB.
const US_LIKE = new Set(['US', 'PR', 'VI', 'UM', 'AS', 'GU', 'MP', 'PH', 'CA']);

/** The data key of a canonical tag, or undefined for a language without data. */
function dataKey(tag: string): string | undefined {
	if (LOCALE_DATA[tag]) return tag;
	const parts = tag.split('-');
	const lang = parts[0]!;
	const region = parts.slice(1).find((p) => p.length === 2 || /^\d{3}$/.test(p));
	if (region && LOCALE_DATA[`${lang}-${region}`]) return `${lang}-${region}`;
	if (lang === 'en' && region && !US_LIKE.has(region)) return 'en-GB';
	if (lang === 'de' && region === 'LI') return 'de-CH';
	return LOCALE_DATA[lang] ? lang : undefined;
}

/** A resolved locale: its tag, its data's key, its language, and whether it is the default (none asked for had data). */
type Locale = { tag: string; key: string; lang: string; fallback: boolean };

function resolveLocale(locales: unknown): Locale {
	const list = locales === undefined ? [] : Array.isArray(locales) ? locales : [locales];
	const asked = list.map(String);
	const all = [...asked, defaultLocale(), 'en-US'];
	for (let i = 0; i < all.length; i++) {
		const tag = canonical(all[i]!);
		const key = dataKey(tag);
		if (key) return { tag, key, lang: key.split('-')[0]!, fallback: i >= asked.length };
	}
	return { tag: 'en-US', key: 'en', lang: 'en', fallback: true };
}

const loaded = new Map<string, Data>();

function merge(a: Record<string, unknown>, b: Record<string, unknown>): Record<string, unknown> {
	const out: Record<string, unknown> = { ...a };
	for (const [k, v] of Object.entries(b)) {
		const old = out[k];
		if (v === null) delete out[k];
		else if (typeof v === 'object' && !Array.isArray(v) && typeof old === 'object' && old !== null && !Array.isArray(old)) {
			out[k] = merge(old as Record<string, unknown>, v as Record<string, unknown>);
		} else out[k] = v;
	}
	return out;
}

function data(key: string): Data {
	let d = loaded.get(key);
	if (!d) {
		const raw = JSON.parse(LOCALE_DATA[key]!) as Record<string, unknown>;
		const parent = raw.p;
		delete raw.p;
		d = (typeof parent === 'string' ? merge(data(parent) as unknown as Record<string, unknown>, raw) : raw) as unknown as Data;
		loaded.set(key, d);
	}
	return d;
}

function supportedLocalesOf(locales: unknown): string[] {
	const list = locales === undefined ? [] : Array.isArray(locales) ? locales : [locales];
	return list.map((l) => canonical(String(l))).filter((t) => dataKey(t) !== undefined);
}

// Plural rules (CLDR's, for the languages with data).

type Operands = { n: number; i: number; v: number };

/** The operands of a number as shown: "1.50" has n 1.5, i 1 and v 2. */
function operands(digits: string): Operands {
	const [int = '0', frac = ''] = digits.split('.');
	return { n: Number(digits), i: Number(int), v: frac.length };
}

const millions = (o: Operands, e: number) => (e === 0 && o.i !== 0 && o.i % 1000000 === 0 && o.v === 0) || e > 5;

function plural(lang: string, digits: string, ordinal = false, e = 0): string {
	const o = operands(digits);
	if (ordinal) {
		if (lang === 'en') {
			const n10 = o.n % 10;
			const n100 = o.n % 100;
			if (n10 === 1 && n100 !== 11) return 'one';
			if (n10 === 2 && n100 !== 12) return 'two';
			if (n10 === 3 && n100 !== 13) return 'few';
		}
		if (lang === 'fr' && o.n === 1) return 'one';
		if (lang === 'it' && [11, 8, 80, 800].includes(o.n)) return 'many';
		return 'other';
	}
	switch (lang) {
		case 'ja':
			return 'other';
		case 'fr':
			if (o.i === 0 || o.i === 1) return 'one';
			return millions(o, e) ? 'many' : 'other';
		case 'pt':
			if (o.i === 0 || o.i === 1) return 'one';
			return millions(o, e) ? 'many' : 'other';
		case 'es':
			if (o.n === 1) return 'one';
			return millions(o, e) ? 'many' : 'other';
		case 'it':
			if (o.i === 1 && o.v === 0) return 'one';
			return millions(o, e) ? 'many' : 'other';
		default:
			return o.i === 1 && o.v === 0 ? 'one' : 'other';
	}
}

const CATEGORIES: Record<string, string[]> = { fr: ['one', 'many', 'other'], pt: ['one', 'many', 'other'], es: ['one', 'many', 'other'], it: ['one', 'many', 'other'], ja: ['other'] };
const ORDINAL_CATEGORIES: Record<string, string[]> = { en: ['one', 'two', 'few', 'other'], fr: ['one', 'other'], it: ['many', 'other'] };

// Numbers.

/** A number in plain decimal digits: 1.5e+21 is 1500000000000000000000. */
function plain(s: string): string {
	const m = /^(\d+)(?:\.(\d+))?e([+-]\d+)$/.exec(s);
	if (!m) return s;
	const digits = m[1]! + (m[2] ?? '');
	const point = m[1]!.length + Number(m[3]);
	if (point <= 0) return '0.' + '0'.repeat(-point) + digits;
	if (point >= digits.length) return digits + '0'.repeat(point - digits.length);
	return digits.slice(0, point) + '.' + digits.slice(point);
}

type Rounding = { minF: number; maxF: number; minS?: number; maxS?: number };

/**
 * Digits (plain, not negative) rounded half away from zero to frac
 * fraction digits; a negative frac rounds to tens, hundreds, ….
 */
function roundAt(s: string, frac: number): string {
	const [int, f = ''] = s.split('.') as [string, string?];
	if (f.length <= frac) return s;
	const digits = int + f;
	const cut = int.length + frac;
	if (cut < 0) return '0';
	let keep = digits.slice(0, cut);
	if (digits[cut]! >= '5') {
		// Add one to the last digit kept.
		let i = keep.length - 1;
		while (i >= 0 && keep[i] === '9') i--;
		keep = i < 0 ? '1' + '0'.repeat(keep.length) : keep.slice(0, i) + String(Number(keep[i]) + 1) + '0'.repeat(keep.length - i - 1);
	} else if (!keep) keep = '0';
	const point = keep.length - Math.max(frac, 0);
	if (frac <= 0) return (keep + '0'.repeat(-frac)).replace(/^0+(?=\d)/, '');
	return (keep.slice(0, point) || '0') + '.' + keep.slice(point);
}

/** The exponent of the first significant digit of plain digits: 2 for 123, -2 for 0.012. */
function magnitude(s: string): number {
	const [int, f = ''] = s.split('.') as [string, string?];
	const i = int.replace(/^0+/, '');
	if (i) return i.length - 1;
	const z = f.search(/[1-9]/);
	return z < 0 ? 0 : -(z + 1);
}

/**
 * x (not negative) rounded as r says, in plain decimal digits. Like ICU,
 * it rounds the shortest decimal that is x (1.005 is 1.01 to two
 * places), not its binary value.
 */
function round(x: number | string, r: Rounding): string {
	let s = typeof x === 'string' ? x : plain(String(x));
	if (r.maxS !== undefined) {
		const zero = !/[1-9]/.test(s);
		if (!zero) {
			s = roundAt(s, r.maxS - 1 - magnitude(s));
			if (s.includes('.')) {
				const sig = () => s.replace('.', '').replace(/^0+/, '').length;
				while (s.endsWith('0') && sig() > (r.minS ?? 1)) s = s.slice(0, -1);
				if (s.endsWith('.')) s = s.slice(0, -1);
			}
		} else s = '0';
		const have = zero ? 1 : s.replace('.', '').replace(/^0+/, '').length;
		const need = (r.minS ?? 1) - have;
		if (need > 0) s += (s.includes('.') ? '' : '.') + '0'.repeat(need);
		return s;
	}
	s = roundAt(s, r.maxF);
	let [int, frac = ''] = s.split('.') as [string, string?];
	while (frac.length > r.minF && frac.endsWith('0')) frac = frac.slice(0, -1);
	if (frac.length < r.minF) frac += '0'.repeat(r.minF - frac.length);
	return frac ? `${int}.${frac}` : int;
}

/** Plain digits times 10 to the power e. */
function shift(s: string, e: number): string {
	const [int, f = ''] = s.split('.') as [string, string?];
	const digits = int + f;
	const point = int.length + e;
	let out: string;
	if (point <= 0) out = '0.' + '0'.repeat(-point) + digits;
	else if (point >= digits.length) out = digits + '0'.repeat(point - digits.length);
	else out = digits.slice(0, point) + '.' + digits.slice(point);
	out = out.replace(/^0+(?=\d)/, '');
	return out.includes('.') ? out.replace(/\.?0+$/, '') : out;
}

// The parts a currency's letters keep a space from (CLDR: digits).
const NUMBER_PARTS = new Set(['integer', 'group', 'decimal', 'fraction']);

function join(parts: Part[]): string {
	let s = '';
	for (const p of parts) s += p.value;
	return s;
}

/** Literal text as parts, with consecutive literals merged. */
function pushLiteral(parts: Part[], text: string, type = 'literal') {
	if (!text) return;
	const last = parts[parts.length - 1];
	if (last && last.type === type && type === 'literal') last.value += text;
	else parts.push({ type, value: text });
}

const isLetter = (c: string | undefined) => c !== undefined && /\p{L}/u.test(c);

class NumberFormat {
	#loc: Locale;
	#d: Data;
	#o: Opts;
	#r: Rounding;
	#explicit: boolean;
	#group: string;

	constructor(locales?: unknown, options?: Opts | null) {
		const o: Opts = { ...(options ?? {}) };
		this.#loc = resolveLocale(locales);
		this.#d = data(this.#loc.key);
		const style = String(o.style ?? 'decimal');
		const currency = o.currency === undefined ? undefined : String(o.currency).toUpperCase();
		if (style === 'currency' && currency === undefined) throw new TypeError('Currency code is required with currency style.');
		const notation = String(o.notation ?? 'standard');
		const cd = currency === undefined ? 2 : (CURRENCY_DIGITS[currency] ?? 2);
		const minFDefault = style === 'currency' && notation !== 'compact' ? cd : 0;
		const maxFDefault = style === 'currency' && notation !== 'compact' ? cd : style === 'percent' ? 0 : notation === 'compact' ? 0 : 3;
		const int = (v: unknown, lo: number, hi: number, name: string) => {
			const n = Math.floor(Number(v));
			if (!(n >= lo && n <= hi)) throw new RangeError(`${name} value is out of range.`);
			return n;
		};
		let r: Rounding;
		this.#explicit = true;
		if (o.minimumSignificantDigits !== undefined || o.maximumSignificantDigits !== undefined) {
			const minS = o.minimumSignificantDigits === undefined ? 1 : int(o.minimumSignificantDigits, 1, 21, 'minimumSignificantDigits');
			const maxS = o.maximumSignificantDigits === undefined ? 21 : int(o.maximumSignificantDigits, minS, 21, 'maximumSignificantDigits');
			r = { minF: 0, maxF: 0, minS, maxS };
		} else if (o.minimumFractionDigits !== undefined || o.maximumFractionDigits !== undefined) {
			let minF = o.minimumFractionDigits === undefined ? undefined : int(o.minimumFractionDigits, 0, 100, 'minimumFractionDigits');
			let maxF = o.maximumFractionDigits === undefined ? undefined : int(o.maximumFractionDigits, 0, 100, 'maximumFractionDigits');
			if (minF === undefined) minF = Math.min(minFDefault, maxF!);
			else if (maxF === undefined) maxF = Math.max(maxFDefault, minF);
			else if (minF > maxF) throw new RangeError('maximumFractionDigits value is out of range.');
			r = { minF, maxF: maxF! };
		} else {
			r = { minF: minFDefault, maxF: maxFDefault };
			this.#explicit = false;
		}
		this.#r = r;
		const grouping = o.useGrouping;
		this.#group = grouping === false || grouping === 'false' ? 'off' : grouping === true || grouping === 'always' ? 'always' : grouping === 'min2' ? 'min2' : notation === 'compact' ? 'min2' : 'auto';
		this.#o = {
			style,
			currency,
			currencyDisplay: String(o.currencyDisplay ?? 'symbol'),
			minimumIntegerDigits: o.minimumIntegerDigits === undefined ? 1 : int(o.minimumIntegerDigits, 1, 21, 'minimumIntegerDigits'),
			notation,
			compactDisplay: String(o.compactDisplay ?? 'short'),
			signDisplay: String(o.signDisplay ?? 'auto'),
			trailingZeroDisplay: String(o.trailingZeroDisplay ?? 'auto')
		};
	}

	format = (value?: unknown): string => join(this.formatToParts(value));

	formatToParts(value?: unknown): Part[] {
		const o = this.#o;
		const n = this.#d.n;
		let x: number;
		let digits: string | undefined;
		let negative: boolean;
		if (typeof value === 'bigint') {
			negative = value < 0;
			digits = String(negative ? -value : value);
			x = Number(digits);
		} else {
			x = Number(value);
			negative = x < 0 || Object.is(x, -0);
			x = Math.abs(x);
		}
		const sign = String(o.signDisplay);
		let num: Part[];
		let zero: boolean;
		let compact: string | undefined;
		if (Number.isNaN(x)) {
			num = [{ type: 'nan', value: n.nan }];
			zero = true; // exceptZero shows no sign; always shows +NaN
			negative = false;
		} else if (x === Infinity) {
			num = [{ type: 'infinity', value: n.inf }];
			zero = false;
		} else {
			let str = digits ?? plain(String(x));
			if (o.style === 'percent') str = shift(str, 2);
			const r = this.#r;
			let group = this.#group;
			if (o.notation === 'compact') {
				const c = this.#compact(str);
				compact = c.pattern;
				digits = c.digits;
			} else if (o.notation === 'scientific' || o.notation === 'engineering') {
				let e = /[1-9]/.test(str) ? magnitude(str) : 0;
				if (o.notation === 'engineering') e -= ((e % 3) + 3) % 3;
				let m = round(shift(str, -e), this.#explicit ? r : { minF: 0, maxF: 3 });
				// 9.9995 rounds to 10: one more.
				if (Number(m) >= (o.notation === 'engineering' ? 1000 : 10)) {
					e += o.notation === 'engineering' ? 3 : 1;
					m = round(shift(str, -e), this.#explicit ? r : { minF: 0, maxF: 3 });
				}
				digits = m;
				compact = `#E${e}`;
				group = 'off';
			} else {
				digits = round(str, r);
			}
			if (o.trailingZeroDisplay === 'stripIfInteger' && /^\d+\.0+$/.test(digits)) digits = digits.slice(0, digits.indexOf('.'));
			zero = !/[1-9]/.test(digits);
			num = this.#digits(digits, group);
		}
		let s: '' | '-' | '+' = '';
		switch (sign) {
			case 'never':
				break;
			case 'always':
				s = negative ? '-' : '+';
				break;
			case 'exceptZero':
				s = zero ? '' : negative ? '-' : '+';
				break;
			case 'negative':
				s = negative && !zero ? '-' : '';
				break;
			default:
				s = negative ? '-' : '';
		}
		const pats = o.style === 'currency' ? n.c : o.style === 'percent' ? n.p : n.d;
		let pat = s === '' ? pats[0] : pats[1];
		if (s === '+') pat = pat.replace('-', '+');
		const parts: Part[] = [];
		let currency = '';
		if (o.style === 'currency') {
			const code = String(o.currency);
			currency = o.currencyDisplay === 'code' || o.currencyDisplay === 'name' ? code : o.currencyDisplay === 'narrowSymbol' ? (n.nsym[code] ?? n.sym[code] ?? code) : (n.sym[code] ?? code);
		}
		for (const ch of pat) {
			if (ch === '#') {
				if (compact === undefined) parts.push(...num);
				else {
					for (const c of compact) {
						if (c === '#') parts.push(...num);
						else if (c === 'E') pushLiteral(parts, 'E', 'exponentSeparator');
						else pushLiteral(parts, c, /\s/.test(c) ? 'literal' : 'compact');
					}
					// The exponent's digits and the compact affix as single parts.
					for (let i = parts.length - 1; i > 0; i--) {
						const p = parts[i]!;
						const prev = parts[i - 1]!;
						if (p.type === prev.type && (p.type === 'compact' || p.type === 'literal')) {
							prev.value += p.value;
							parts.splice(i, 1);
						}
					}
					if (o.notation === 'scientific' || o.notation === 'engineering') {
						const at = parts.findIndex((p) => p.type === 'exponentSeparator');
						if (at >= 0) {
							const exp = parts.splice(at + 1).map((p) => p.value).join('');
							if (exp.startsWith('-')) parts.push({ type: 'exponentMinusSign', value: n.minus }, { type: 'exponentInteger', value: exp.slice(1) });
							else parts.push({ type: 'exponentInteger', value: exp });
						}
					}
				}
			} else if (ch === '¤') parts.push({ type: 'currency', value: currency });
			else if (ch === '-') parts.push({ type: 'minusSign', value: n.minus });
			else if (ch === '+') parts.push({ type: 'plusSign', value: n.plus });
			else if (ch === '%') parts.push({ type: 'percentSign', value: n.pct });
			else pushLiteral(parts, ch);
		}
		// A currency written with letters is kept apart from the digits
		// next to it (CLDR's currency spacing).
		for (let i = 0; i < parts.length; i++) {
			if (parts[i]!.type !== 'currency') continue;
			const v = parts[i]!.value;
			const next = parts[i + 1];
			const prev = parts[i - 1];
			if (next && NUMBER_PARTS.has(next.type) && isLetter(v[v.length - 1])) parts.splice(i + 1, 0, { type: 'literal', value: '\u00a0' });
			if (prev && NUMBER_PARTS.has(prev.type) && isLetter(v[0])) {
				parts.splice(i, 0, { type: 'literal', value: '\u00a0' });
				i++;
			}
		}
		return parts;
	}

	/** Digits (plain, not negative) as integer, group, decimal and fraction parts. */
	#digits(digits: string, group: string): Part[] {
		const n = this.#d.n;
		const cur = this.#o.style === 'currency';
		const grp = (cur ? n.cgrp : undefined) ?? n.grp;
		const dec = (cur ? n.cdec : undefined) ?? n.dec;
		let [int = '0', frac] = digits.split('.');
		const minInt = Number(this.#o.minimumIntegerDigits);
		if (int.length < minInt) int = '0'.repeat(minInt - int.length) + int;
		const parts: Part[] = [];
		const min = group === 'always' ? 1 : group === 'min2' ? Math.max(2, n.mg) : n.mg;
		if (group !== 'off' && int.length >= 3 + min) {
			let first = int.length % 3 || 3;
			parts.push({ type: 'integer', value: int.slice(0, first) });
			for (; first < int.length; first += 3) {
				parts.push({ type: 'group', value: grp }, { type: 'integer', value: int.slice(first, first + 3) });
			}
		} else parts.push({ type: 'integer', value: int });
		if (frac !== undefined) parts.push({ type: 'decimal', value: dec }, { type: 'fraction', value: frac });
		return parts;
	}

	/** Compact notation: digits scaled to their magnitude's pattern, rounded. */
	#compact(str: string): { digits: string; pattern: string | undefined } {
		const list = this.#d.n.k[this.#o.compactDisplay === 'long' ? 'l' : 's'];
		let mag = /[1-9]/.test(str) ? magnitude(str) : 0;
		for (let pass = 0; pass < 2; pass++) {
			const entry = list[Math.max(0, Math.min(mag, list.length - 1))];
			const div = entry ? entry[0] : 0;
			const scaled = shift(str, -div);
			// Like ICU: two significant digits, but never fewer than the
			// integer part needs, unless digits were asked for.
			let r = this.#r;
			if (!this.#explicit) r = magnitude(scaled) >= 1 ? { minF: 0, maxF: 0 } : { minF: 0, maxF: 0, minS: 1, maxS: 2 };
			const digits = round(scaled, r);
			// 999,999 rounds to 1000K, which is 1M.
			if (pass === 0 && mag >= 0 && magnitude(shift(digits, div)) > mag && mag + 1 < list.length) {
				mag++;
				continue;
			}
			if (!entry) return { digits, pattern: undefined };
			const by = entry[1];
			const cat = plural(this.#loc.lang, digits, false, div);
			const pattern = (digits === '1' ? by['=1'] : undefined) ?? by[cat] ?? by.other!;
			return { digits, pattern };
		}
		return { digits: round(str, this.#r), pattern: undefined };
	}

	formatRange(a: unknown, b: unknown): string {
		return `${this.format(a)}–${this.format(b)}`;
	}

	resolvedOptions(): Opts {
		const o = this.#o;
		const out: Opts = { locale: this.#loc.tag, numberingSystem: 'latn', style: o.style };
		if (o.style === 'currency') {
			out.currency = o.currency;
			out.currencyDisplay = o.currencyDisplay;
			out.currencySign = 'standard';
		}
		out.minimumIntegerDigits = o.minimumIntegerDigits;
		if (this.#r.maxS !== undefined) {
			out.minimumSignificantDigits = this.#r.minS;
			out.maximumSignificantDigits = this.#r.maxS;
		} else {
			out.minimumFractionDigits = this.#r.minF;
			out.maximumFractionDigits = this.#r.maxF;
		}
		out.useGrouping = this.#group === 'off' ? false : this.#group;
		out.notation = o.notation;
		if (o.notation === 'compact') out.compactDisplay = o.compactDisplay;
		out.signDisplay = o.signDisplay;
		// Compact numbers' own rounding: two significant digits or whole numbers.
		const compactRounding = o.notation === 'compact' && !this.#explicit;
		if (compactRounding) {
			out.minimumSignificantDigits = 1;
			out.maximumSignificantDigits = 2;
		}
		out.roundingIncrement = 1;
		out.roundingMode = 'halfExpand';
		out.roundingPriority = compactRounding ? 'morePrecision' : 'auto';
		out.trailingZeroDisplay = o.trailingZeroDisplay;
		return out;
	}

	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

// Dates.

const WIDTHS: (string | undefined)[] = [undefined, 'long', 'short', 'narrow'];
const NUMERIC: (string | undefined)[] = [undefined, 'numeric', '2-digit'];
const MONTHS: (string | undefined)[] = [undefined, 'numeric', '2-digit', 'long', 'short', 'narrow'];
const STYLES = ['full', 'long', 'medium', 'short'];
const DATE_FIELDS = ['weekday', 'year', 'month', 'day'];
const TIME_FIELDS = ['dayPeriod', 'hour', 'minute', 'second', 'fractionalSecondDigits'];

const at = (list: (string | undefined)[], v: unknown) => Math.max(0, list.indexOf(v === undefined ? undefined : String(v)));

/** A time pattern's kind, for its glue to a weekday (as in scripts/intl-data.mjs). */
function timeKind(p: string): string {
	return (/\{[hK]/.test(p) ? 'h' : /\{[Hk]/.test(p) ? 'H' : '-') + (/\{m/.test(p) ? 'm' : '');
}

/** A pattern of a table (scripts/intl-data.mjs) by its index, or undefined. */
function lookup(t: Table, i: number): string | undefined {
	const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
	const n = t.i[0] === '2' ? B64.indexOf(t.i[1 + 2 * i]!) * 64 + B64.indexOf(t.i[2 + 2 * i]!) : B64.indexOf(t.i[1 + i]!);
	return n > 0 ? t.p[n - 1] : undefined;
}

/**
 * The options a Date method formats with (ECMA-402's ToDateTimeOptions):
 * the date's or the time's numeric fields when none is given.
 */
function dateTimeOptions(options: unknown, required: 'date' | 'time' | 'any', defaults: 'date' | 'time' | 'all'): Opts {
	const o: Opts = options === undefined || options === null ? {} : { ...(options as Opts) };
	let need = true;
	if (required !== 'time' && DATE_FIELDS.some((k) => o[k] !== undefined)) need = false;
	if (required !== 'date' && TIME_FIELDS.some((k) => o[k] !== undefined)) need = false;
	if (o.dateStyle !== undefined || o.timeStyle !== undefined) need = false;
	if (required === 'date' && o.timeStyle !== undefined) throw new TypeError('Invalid option : timeStyle');
	if (required === 'time' && o.dateStyle !== undefined) throw new TypeError('Invalid option : dateStyle');
	if (need && defaults !== 'time') o.year = o.month = o.day = 'numeric';
	if (need && defaults !== 'date') o.hour = o.minute = o.second = 'numeric';
	return o;
}

const UTC_ZONES = new Set(['UTC', 'ETC/UTC', 'GMT', 'ETC/GMT', 'UCT', 'ETC/UCT', 'ETC/UNIVERSAL', 'UNIVERSAL', 'ETC/ZULU', 'ZULU', 'ETC/GMT0', 'ETC/GMT+0', 'ETC/GMT-0', 'GMT0']);

type Zone = { name: string; utc: boolean; offset?: number };

/**
 * The zone dates are shown in: UTC, a fixed offset (Etc/GMT-1,
 * +01:00), or the engine's local time, which Tern Native sets to the
 * phone's zone. Another named zone than that is shown in local time.
 */
function zone(tz: unknown): Zone {
	if (tz === undefined) {
		const d = defaultZone();
		return d && UTC_ZONES.has(d.toUpperCase()) ? { name: 'UTC', utc: true } : { name: d ?? 'UTC', utc: false };
	}
	const name = String(tz);
	const up = name.toUpperCase();
	if (UTC_ZONES.has(up)) return { name: 'UTC', utc: true };
	let m = /^ETC\/GMT([+-])(\d{1,2})$/.exec(up);
	if (m) return { name: `Etc/GMT${m[1]}${Number(m[2])}`, utc: true, offset: (m[1] === '+' ? -60 : 60) * Number(m[2]) };
	m = /^([+-])(\d{2}):?(\d{2})$/.exec(name);
	if (m) return { name, utc: true, offset: (m[1] === '-' ? -1 : 1) * (Number(m[2]) * 60 + Number(m[3])) };
	return { name, utc: false };
}

const pad2 = (n: number) => (n < 10 ? '0' : '') + n;

const TOKEN_TYPES: Record<string, string> = { d: 'day', M: 'month', L: 'month', y: 'year', E: 'weekday', c: 'weekday', h: 'hour', H: 'hour', K: 'hour', k: 'hour', m: 'minute', s: 'second', a: 'dayPeriod', z: 'timeZoneName' };

class DateTimeFormat {
	#loc: Locale;
	#d: Data;
	#o: Opts;
	#zone: Zone;
	#pattern: string;

	constructor(locales?: unknown, options?: Opts | null) {
		const o = dateTimeOptions(options, 'any', 'date');
		this.#loc = resolveLocale(locales);
		this.#d = data(this.#loc.key);
		this.#zone = zone(o.timeZone);
		const hc = o.hour12 === true || o.hourCycle === 'h11' || o.hourCycle === 'h12' ? 1 : o.hour12 === false || o.hourCycle === 'h23' || o.hourCycle === 'h24' ? 2 : 0;
		const d = this.#d.d;
		const z = o.timeZoneName === undefined ? 0 : 1;
		if (o.dateStyle !== undefined || o.timeStyle !== undefined) {
			const ds = STYLES.indexOf(String(o.dateStyle));
			const ts = STYLES.indexOf(String(o.timeStyle));
			if ((o.dateStyle !== undefined && ds < 0) || (o.timeStyle !== undefined && ts < 0)) throw new RangeError('Value is out of range for dateStyle or timeStyle');
			const date = ds >= 0 ? d.ds[ds]! : '';
			const time = ts >= 0 ? d.ts[ts]! : '';
			this.#pattern = date && time ? d.sg[ds]!.replace('{1}', date).replace('{0}', time) : date || time;
		} else {
			const di = ((at(WIDTHS, o.weekday) * 3 + at(NUMERIC, o.year)) * 6 + at(MONTHS, o.month)) * 3 + at(NUMERIC, o.day);
			const ti = (((at(NUMERIC, o.hour) * 3 + at(NUMERIC, o.minute)) * 3 + at(NUMERIC, o.second)) * 3 + hc) * 2 + z;
			const date = di ? lookup(d.dp, di) : undefined;
			const time = ti ? lookup(d.tp, ti) : undefined;
			if (date && time && di % 54 === 0) {
				const w = di / 54 - 1;
				this.#pattern = d.wx[w * 162 + ti] ?? d.wg[w]![timeKind(time)]?.replace('{0}', time) ?? `${date} ${time}`;
			}
			else this.#pattern = date && time ? d.g[Number(d.gi[di])]!.replace('{1}', date).replace('{0}', time) : (date ?? time ?? '');
		}
		const out: Opts = { locale: this.#loc.tag, calendar: 'gregory', numberingSystem: 'latn', timeZone: this.#zone.name };
		const has = (k: string) => new RegExp(`\\{${k}`).test(this.#pattern);
		if (has('[hHKk]')) {
			out.hourCycle = has('h') ? 'h12' : has('K') ? 'h11' : has('k') ? 'h24' : 'h23';
			out.hour12 = has('[hK]');
		}
		// The fields asked for, as wide as the pattern shows them.
		const width = (re: RegExp, v: unknown) => {
			const m = re.exec(this.#pattern)?.[1];
			if (!m) return v;
			if (/^[MLEc]{3,}$/.test(m)) return m.length === 4 ? 'long' : m.length === 5 ? 'narrow' : 'short';
			return m.length === 2 ? '2-digit' : 'numeric';
		};
		const fields: [string, RegExp][] = [
			['weekday', /\{([Ec]+)\}/],
			['era', /^$/],
			['year', /\{(y+)\}/],
			['month', /\{([ML]+)\}/],
			['day', /\{(d+)\}/],
			['dayPeriod', /^$/],
			['hour', /\{([hHKk]+)\}/],
			['minute', /\{(m+)\}/],
			['second', /\{(s+)\}/],
			['fractionalSecondDigits', /^$/],
			['timeZoneName', /^$/]
		];
		for (const [k, re] of fields) {
			if (o[k] !== undefined) out[k] = width(re, o[k]);
		}
		if (o.dateStyle !== undefined) out.dateStyle = o.dateStyle;
		if (o.timeStyle !== undefined) out.timeStyle = o.timeStyle;
		this.#o = out;
	}

	format = (value?: Date | number): string => join(this.formatToParts(value));

	formatToParts(value?: Date | number): Part[] {
		const t = value === undefined ? Date.now() : Number(value instanceof Date ? value.getTime() : value);
		if (!Number.isFinite(t)) throw new RangeError('Invalid time value');
		const z = this.#zone;
		let f: { y: number; M: number; d: number; w: number; h: number; m: number; s: number; off: number };
		if (z.utc) {
			const d = new Date(t + (z.offset ?? 0) * 60000);
			f = { y: d.getUTCFullYear(), M: d.getUTCMonth(), d: d.getUTCDate(), w: d.getUTCDay(), h: d.getUTCHours(), m: d.getUTCMinutes(), s: d.getUTCSeconds(), off: z.offset ?? 0 };
		} else {
			const d = new Date(t);
			f = { y: d.getFullYear(), M: d.getMonth(), d: d.getDate(), w: d.getDay(), h: d.getHours(), m: d.getMinutes(), s: d.getSeconds(), off: -d.getTimezoneOffset() };
		}
		const L = this.#d.d;
		const parts: Part[] = [];
		const re = /\{([^}]*)\}|[^{]+/g;
		let m: RegExpExecArray | null;
		while ((m = re.exec(this.#pattern))) {
			const tok = m[1];
			if (tok === undefined) {
				pushLiteral(parts, m[0]);
				continue;
			}
			const c = tok[0]!;
			const n = tok.length;
			let v: string;
			switch (c) {
				case 'd':
					v = n === 2 ? pad2(f.d) : String(f.d);
					break;
				case 'M':
				case 'L':
					if (n <= 2) v = n === 2 ? pad2(f.M + 1) : String(f.M + 1);
					else v = (c === 'L' ? (L.L ?? L.M) : L.M)[n === 4 ? 'l' : n === 3 ? 's' : 'n'][f.M]!;
					break;
				case 'y':
					v = n === 2 ? pad2(((f.y % 100) + 100) % 100) : String(f.y);
					break;
				case 'E':
				case 'c':
					v = (c === 'c' ? (L.c ?? L.E) : L.E)[n === 4 ? 'l' : n === 5 ? 'n' : 's'][f.w]!;
					break;
				case 'h':
				case 'H':
				case 'K':
				case 'k': {
					const h = c === 'h' ? f.h % 12 || 12 : c === 'K' ? f.h % 12 : c === 'k' ? f.h || 24 : f.h;
					v = n === 2 ? pad2(h) : String(h);
					break;
				}
				case 'm':
					v = n === 2 ? pad2(f.m) : String(f.m);
					break;
				case 's':
					v = n === 2 ? pad2(f.s) : String(f.s);
					break;
				case 'a': {
					const [, am, pm] = tok.split(':');
					v = f.h < 12 ? (am ?? L.am) : (pm ?? L.pm);
					break;
				}
				case 'z':
					v = this.#zoneName(f.off, n === 4 || this.#o.timeZoneName === 'long');
					break;
				default:
					v = '';
			}
			parts.push({ type: TOKEN_TYPES[c] ?? 'literal', value: v });
		}
		return parts;
	}

	#zoneName(off: number, long: boolean): string {
		const L = this.#d.d;
		if (this.#zone.utc && !this.#zone.offset) return long ? L.utcl : L.utc;
		const a = Math.abs(off);
		const sign = off < 0 ? '-' : '+';
		if (long) return L.gmtl.replace('{0}', sign + pad2(Math.floor(a / 60)) + ':' + pad2(a % 60));
		if (off === 0) return L.gmt0;
		return L.gmt.replace('{0}', sign + Math.floor(a / 60) + (a % 60 ? ':' + pad2(a % 60) : ''));
	}

	formatRange(a: Date | number, b: Date | number): string {
		const x = this.format(a);
		const y = this.format(b);
		return x === y ? x : `${x}\u2009–\u2009${y}`;
	}

	formatRangeToParts(a: Date | number, b: Date | number): Part[] {
		return [{ type: 'literal', value: this.formatRange(a, b) }];
	}

	resolvedOptions(): Opts {
		return { ...this.#o };
	}

	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

// Plural rules, relative times, lists.

class PluralRules {
	#loc: Locale;
	#ordinal: boolean;
	#nf: NumberFormat;

	constructor(locales?: unknown, options?: Opts | null) {
		const o = options ?? {};
		this.#loc = resolveLocale(locales);
		this.#ordinal = o.type === 'ordinal';
		this.#nf = new NumberFormat('en', { ...o, style: 'decimal', useGrouping: false, notation: 'standard', signDisplay: 'never' });
	}
	select(n: number): string {
		return plural(this.#loc.lang, this.#nf.format(Math.abs(Number(n))), this.#ordinal);
	}
	resolvedOptions(): Opts {
		const lang = this.#loc.lang;
		const cats = this.#ordinal ? (ORDINAL_CATEGORIES[lang] ?? ['other']) : (CATEGORIES[lang] ?? ['one', 'other']);
		const nf = this.#nf.resolvedOptions();
		const digits: Opts = { minimumIntegerDigits: nf.minimumIntegerDigits };
		for (const k of ['minimumFractionDigits', 'maximumFractionDigits', 'minimumSignificantDigits', 'maximumSignificantDigits']) if (nf[k] !== undefined) digits[k] = nf[k];
		// Plural rules are a language's: en-US resolves to en.
		const locale = this.#loc.fallback ? this.#loc.tag : this.#loc.lang;
		return { locale, type: this.#ordinal ? 'ordinal' : 'cardinal', ...digits, pluralCategories: [...cats], roundingIncrement: 1, roundingMode: 'halfExpand', roundingPriority: 'auto', trailingZeroDisplay: nf.trailingZeroDisplay };
	}
	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

const RT_UNITS = ['year', 'quarter', 'month', 'week', 'day', 'hour', 'minute', 'second'];

class RelativeTimeFormat {
	#loc: Locale;
	#d: Data;
	#style: string;
	#numeric: string;
	#nf: NumberFormat;

	constructor(locales?: unknown, options?: Opts | null) {
		const o = options ?? {};
		this.#loc = resolveLocale(locales);
		this.#d = data(this.#loc.key);
		this.#style = String(o.style ?? 'long');
		this.#numeric = String(o.numeric ?? 'always');
		this.#nf = new NumberFormat(this.#loc.tag);
	}
	format(value: number, unit: string): string {
		return join(this.formatToParts(value, unit));
	}
	formatToParts(value: number, unit: string): Part[] {
		const u = String(unit).replace(/s$/, '');
		const v = Number(value);
		if (!RT_UNITS.includes(u)) throw new RangeError(`Invalid unit argument for format() '${unit}'`);
		if (!Number.isFinite(v)) throw new RangeError('Invalid value');
		const r = this.#d.r;
		const units = (this.#style === 'narrow' ? (r.n ?? r.s) : this.#style === 'short' ? r.s : undefined) ?? r.l;
		const data = units[u]!;
		if (this.#numeric === 'auto' && data.a) {
			const s = data.a[String(v)];
			if (s !== undefined) return [{ type: 'literal', value: s }];
		}
		const past = v < 0 || Object.is(v, -0);
		const num = this.#nf.formatToParts(Math.abs(v));
		const plain = new NumberFormat('en', { useGrouping: false }).format(Math.abs(v));
		const by = past ? data.p : data.f;
		const pat = by[plural(this.#loc.lang, plain)] ?? by.other!;
		const [before = '', after = ''] = pat.split('{0}');
		const parts: Part[] = [];
		pushLiteral(parts, before);
		for (const p of num) parts.push({ ...p, unit: u } as Part);
		pushLiteral(parts, after);
		return parts;
	}
	resolvedOptions(): Opts {
		return { locale: this.#loc.tag, style: this.#style, numeric: this.#numeric, numberingSystem: 'latn' };
	}
	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

class ListFormat {
	#loc: Locale;
	#seps: [string, string, string, string];
	#o: Opts;

	constructor(locales?: unknown, options?: Opts | null) {
		const o = options ?? {};
		this.#loc = resolveLocale(locales);
		const type = String(o.type ?? 'conjunction');
		const style = String(o.style ?? 'long');
		this.#o = { locale: this.#loc.tag, type, style };
		this.#seps = data(this.#loc.key).l[type[0]! + style[0]!] ?? data(this.#loc.key).l.cl!;
	}
	format(list: Iterable<unknown>): string {
		return join(this.formatToParts(list));
	}
	formatToParts(list: Iterable<unknown>): Part[] {
		const items = [...list].map(String);
		const [pair, start, middle, end] = this.#seps;
		const parts: Part[] = [];
		items.forEach((item, i) => {
			if (i > 0) {
				const sep = items.length === 2 ? pair : i === 1 ? start : i === items.length - 1 ? end : middle;
				parts.push({ type: 'literal', value: sep });
			}
			parts.push({ type: 'element', value: item });
		});
		return parts;
	}
	resolvedOptions(): Opts {
		return { ...this.#o };
	}
	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

// Collation: Unicode's default order, close enough for the Latin, Greek
// and Cyrillic alphabets and kana: letters by their base letter, then
// accents, then case (lowercase first); digits before letters, spaces
// and punctuation before digits.

type CollationKey = { p: number[]; s: string[]; t: number[] };

const EXPANSIONS: Record<string, string> = { ß: 'ss', æ: 'ae', œ: 'oe', ø: 'o', đ: 'd', ł: 'l', ħ: 'h', ŧ: 't', þ: 'th' };
// Letters with a stroke: their base letter with a secondary difference.
const STROKED = new Set(['ø', 'đ', 'ł', 'ħ', 'ŧ']);

function collationKey(str: string, ignorePunctuation: boolean, numeric: boolean): CollationKey {
	const k: CollationKey = { p: [], s: [], t: [] };
	const chars = [...str.normalize('NFKD')];
	for (let i = 0; i < chars.length; i++) {
		const ch = chars[i]!;
		if (/\p{M}/u.test(ch)) {
			if (k.s.length) k.s[k.s.length - 1] += ch;
			continue;
		}
		if (numeric && /\d/.test(ch)) {
			let j = i;
			while (j < chars.length && /\d/.test(chars[j]!)) j++;
			const run = chars.slice(i, j).join('').replace(/^0+(?=\d)/, '');
			// A number sorts by its length, then its digits.
			k.p.push(5 * 0x110000 + run.length, ...[...run].map((d) => 5 * 0x110000 + 0x1000 + d.charCodeAt(0)));
			for (let n = 0; n <= run.length; n++) {
				k.s.push('');
				k.t.push(0);
			}
			i = j - 1;
			continue;
		}
		const lower = ch.toLowerCase();
		const group = /\s/.test(ch) ? 1 : /\p{P}/u.test(ch) ? 2 : /\p{S}/u.test(ch) ? 3 : /\p{N}/u.test(ch) ? 5 : /\p{L}/u.test(ch) ? 6 : 7;
		if (ignorePunctuation && group <= 2) continue;
		const base = EXPANSIONS[lower] ?? lower;
		const t = ch !== lower ? 1 : 0;
		for (const b of base) {
			k.p.push(group * 0x110000 + b.codePointAt(0)!);
			// ß sorts as ss with a secondary difference, like an accent.
			k.s.push(STROKED.has(lower) ? '\u0338' : lower === 'ß' ? '\u0001' : '');
			k.t.push(t);
		}
	}
	return k;
}

function compareLists<T>(a: T[], b: T[]): number {
	for (let i = 0; i < Math.min(a.length, b.length); i++) {
		if (a[i] !== b[i]) return a[i]! < b[i]! ? -1 : 1;
	}
	return a.length === b.length ? 0 : a.length < b.length ? -1 : 1;
}

class Collator {
	#o: Opts;

	constructor(locales?: unknown, options?: Opts | null) {
		const o = options ?? {};
		const usage = String(o.usage ?? 'sort');
		this.#o = {
			locale: resolveLocale(locales).tag,
			usage,
			sensitivity: String(o.sensitivity ?? 'variant'),
			ignorePunctuation: o.ignorePunctuation === true,
			collation: 'default',
			numeric: o.numeric === true || o.numeric === 'true',
			caseFirst: String(o.caseFirst ?? 'false')
		};
	}
	compare = (a: unknown, b: unknown): number => {
		const o = this.#o;
		const x = collationKey(String(a), o.ignorePunctuation === true, o.numeric === true);
		const y = collationKey(String(b), o.ignorePunctuation === true, o.numeric === true);
		const p = compareLists(x.p, y.p);
		if (p || o.sensitivity === 'base') return p;
		if (o.sensitivity !== 'case') {
			const s = compareLists(x.s, y.s);
			if (s || o.sensitivity === 'accent') return s;
		}
		const upper = o.caseFirst === 'upper';
		const t = (k: CollationKey) => (upper ? k.t.map((v) => 1 - v) : k.t);
		return compareLists(t(x), t(y));
	};
	resolvedOptions(): Opts {
		return { ...this.#o };
	}
	static supportedLocalesOf(locales?: unknown): string[] {
		return supportedLocalesOf(locales);
	}
}

class IntlLocale {
	baseName: string;
	language: string;
	script?: string;
	region?: string;
	constructor(tag: unknown = 'en-US') {
		this.baseName = canonical(String(tag));
		const parts = this.baseName.split('-');
		this.language = parts[0] || 'en';
		this.script = parts.find((p, i) => i > 0 && p.length === 4);
		this.region = parts.find((p, i) => i > 0 && (p.length === 2 || /^\d{3}$/.test(p)));
	}
	get weekInfo() {
		return this.getWeekInfo();
	}
	getWeekInfo() {
		const usLike = !this.region || this.region === 'US' || this.region === 'CA' || this.region === 'JP' || this.region === 'BR';
		return usLike && this.language !== 'de' && this.language !== 'fr' ? { firstDay: 7, weekend: [6, 7], minimalDays: 1 } : { firstDay: 1, weekend: [6, 7], minimalDays: 4 };
	}
	maximize() {
		return this;
	}
	minimize() {
		return this;
	}
	toString() {
		return this.baseName;
	}
}

class Segmenter {
	segment(input: string) {
		return [...String(input)].map((segment, index) => ({ segment, index, input }));
	}
}

// Intl.NumberFormat, DateTimeFormat and Collator may be called without
// new, as Intl.DateTimeFormat().resolvedOptions() often is; the others
// throw a TypeError then, as a class does.
function callable<C extends abstract new (...args: never[]) => object>(cls: C): C {
	const Ctor = cls as unknown as new (...args: unknown[]) => object;
	const f = function (this: unknown, ...args: unknown[]) {
		return new Ctor(...args);
	} as unknown as C;
	Object.defineProperty(f, 'name', { value: cls.name });
	Object.defineProperty(f, 'length', { value: 0 });
	(f as unknown as { prototype: object }).prototype = cls.prototype;
	Object.defineProperty(cls.prototype, 'constructor', { value: f, writable: true, configurable: true });
	for (const k of Object.getOwnPropertyNames(cls)) {
		if (k !== 'prototype' && k !== 'name' && k !== 'length') Object.defineProperty(f, k, Object.getOwnPropertyDescriptor(cls, k)!);
	}
	return f;
}

export const IntlShim = {
	NumberFormat: callable(NumberFormat),
	DateTimeFormat: callable(DateTimeFormat),
	PluralRules,
	Collator: callable(Collator),
	RelativeTimeFormat,
	ListFormat,
	Locale: IntlLocale,
	Segmenter,
	getCanonicalLocales: (l?: string | string[]) => (l === undefined ? [] : (Array.isArray(l) ? l : [l]).map((t) => canonical(String(t)))),
	supportedValuesOf: () => []
};

/**
 * Installs the shim as globalThis.Intl, with the methods that format
 * through it: Number's, BigInt's, Date's and Array's toLocaleString,
 * Date's toLocaleDateString and toLocaleTimeString, and String's
 * localeCompare (the engines' own ignore the locale).
 */
export function installIntl(g: Record<string, unknown>): void {
	g.Intl = IntlShim;
	const define = (proto: object, name: string, value: (...args: never[]) => unknown) =>
		Object.defineProperty(proto, name, { value, configurable: true, writable: true });
	define(Number.prototype, 'toLocaleString', function (this: number, locales?: unknown, options?: Opts) {
		return new NumberFormat(locales, options).format(Number(this));
	});
	if (typeof BigInt === 'function') {
		define(BigInt.prototype, 'toLocaleString', function (this: bigint, locales?: unknown, options?: Opts) {
			return new NumberFormat(locales, options).format(this.valueOf());
		});
	}
	const date = (required: 'date' | 'time' | 'any', defaults: 'date' | 'time' | 'all') =>
		function (this: Date, locales?: unknown, options?: Opts) {
			const t = this.getTime();
			if (Number.isNaN(t)) return 'Invalid Date';
			return new DateTimeFormat(locales, dateTimeOptions(options, required, defaults)).format(t);
		};
	define(Date.prototype, 'toLocaleString', date('any', 'all'));
	define(Date.prototype, 'toLocaleDateString', date('date', 'date'));
	define(Date.prototype, 'toLocaleTimeString', date('time', 'time'));
	define(Array.prototype, 'toLocaleString', function (this: unknown[], locales?: unknown, options?: Opts) {
		return Array.from(this, (v) => (v === undefined || v === null ? '' : (v as { toLocaleString(l?: unknown, o?: unknown): string }).toLocaleString(locales, options))).join(',');
	});
	define(String.prototype, 'localeCompare', function (this: string, that: unknown, locales?: unknown, options?: Opts) {
		return new Collator(locales, options).compare(String(this), String(that));
	});
}
