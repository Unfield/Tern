// Writes src/server/intl-data.ts: the locale data of the Intl the server
// renderer and Tern Native install where the engine has none (intl.ts),
// read from Node's own Intl (ICU and CLDR). Run it with
// `node scripts/intl-data.mjs` in packages/tern after adding a locale or
// when Node's ICU changes; the tests compare intl.ts with Node's Intl.
//
// Each locale's data is one JSON string, parsed the first time the
// locale is used, so the compiled native runtime holds it as a string
// constant. A locale with a parent (en-GB's is en) holds what differs.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const out = path.join(path.dirname(fileURLToPath(import.meta.url)), '../src/server/intl-data.ts');

// The locales: each key's data is read with a tag with a region (the
// region picks the hour cycle: ja-JP's 12-hour clock starts at 0), and a
// key with a parent holds only what differs from it.
const LOCALES = {
	en: ['en-US'],
	'en-GB': ['en-GB', 'en'],
	de: ['de-DE'],
	'de-AT': ['de-AT', 'de'],
	'de-CH': ['de-CH', 'de'],
	fr: ['fr-FR'],
	es: ['es-ES'],
	it: ['it-IT'],
	nl: ['nl-NL'],
	pt: ['pt-BR'],
	ja: ['ja-JP']
};

const CURRENCIES = ['USD', 'EUR', 'GBP', 'JPY', 'CHF', 'CAD', 'AUD', 'CNY', 'SEK', 'NOK', 'DKK', 'PLN', 'CZK', 'HUF', 'INR', 'BRL', 'MXN', 'TRY', 'KRW'];

// The option values a date's fields take, in the order intl.ts indexes them.
const W = [undefined, 'long', 'short', 'narrow'];
const Y = [undefined, 'numeric', '2-digit'];
const MO = [undefined, 'numeric', '2-digit', 'long', 'short', 'narrow'];
const D = [undefined, 'numeric', '2-digit'];
const H = [undefined, 'numeric', '2-digit'];
const HC = [undefined, true, false];
const Z = [undefined, 'short'];
const STYLES = ['full', 'long', 'medium', 'short'];

const UTC = 'UTC';
// Monday 5 January 2026, 03:04:05 UTC: one-digit day, month and hour show
// whether a pattern pads them.
const T0 = Date.UTC(2026, 0, 5, 3, 4, 5);
// More dates, for the names of months and weekdays and the hour's cycle.
const SAMPLES = [T0];
for (let m = 1; m < 12; m++) SAMPLES.push(Date.UTC(2026, m, 5, 3, 4, 5));
for (let d = 6; d <= 11; d++) SAMPLES.push(Date.UTC(2026, 0, d, 3, 4, 5));
for (const h of [0, 12, 15]) SAMPLES.push(Date.UTC(2026, 0, 5, h, 4, 5));
const H0 = SAMPLES.length - 3;

function dateOptions(i) {
	const d = i % 3;
	const m = Math.floor(i / 3) % 6;
	const y = Math.floor(i / 18) % 3;
	const w = Math.floor(i / 54);
	return clean({ weekday: W[w], year: Y[y], month: MO[m], day: D[d] });
}
function timeOptions(i) {
	const z = i % 2;
	const hc = Math.floor(i / 2) % 3;
	const s = Math.floor(i / 6) % 3;
	const mi = Math.floor(i / 18) % 3;
	const h = Math.floor(i / 54);
	return clean({ hour: H[h], minute: H[mi], second: H[s], hour12: HC[hc], timeZoneName: Z[z] });
}
function clean(o) {
	for (const k of Object.keys(o)) if (o[k] === undefined) delete o[k];
	return o;
}
const fields = (o) => Object.keys(o).filter((k) => k !== 'hour12' && k !== 'timeZoneName').length;

// A time pattern's kind, for its glue to a weekday (intl.ts has the same).
function timeKind(p) {
	return (/\{[hK]/.test(p) ? 'h' : /\{[Hk]/.test(p) ? 'H' : '-') + (/\{m/.test(p) ? 'm' : '');
}

function names(locale, opts, part, dates) {
	const f = new Intl.DateTimeFormat(locale, { timeZone: UTC, ...opts });
	return dates.map((t) => f.formatToParts(t).find((p) => p.type === part).value);
}

// The pattern of a format: its parts as tokens ({d}, {MMMM}, {h}, …)
// and literal text.
function pattern(locale, opts, L) {
	const f = new Intl.DateTimeFormat(locale, { timeZone: UTC, ...opts });
	const all = SAMPLES.map((t) => f.formatToParts(t));
	const shape = (ps) => ps.map((p) => p.type + (p.type === 'literal' ? p.value : '')).join('|');
	const parts = all[0];
	let s = '';
	parts.forEach((p, i) => {
		const vals = all.map((ps) => (shape(ps) === shape(parts) ? ps[i].value : null));
		const v = p.value;
		switch (p.type) {
			case 'literal':
				if (/[{}]/.test(v)) throw new Error(`${locale}: a brace in ${JSON.stringify(v)}`);
				// V8 writes U+202F (ICU 72's space before AM) as a plain space,
				// though not always in formatToParts.
				s += v.replace(/\u202f/g, ' ');
				return;
			case 'day':
				s += v.length === 2 ? '{dd}' : '{d}';
				return;
			case 'year':
				s += v.length === 2 ? '{yy}' : '{y}';
				return;
			case 'minute':
				s += v.length === 2 ? '{mm}' : '{m}';
				return;
			case 'second':
				s += v.length === 2 ? '{ss}' : '{s}';
				return;
			case 'month': {
				if (/^\d+$/.test(v)) {
					s += v.length === 2 ? '{MM}' : '{M}';
					return;
				}
				const months = vals.slice(0, 12);
				const tok = pick(months, (list, k, j) => list[k][j], [['M', L.M], ['L', L.L ?? L.M]], opts.month);
				if (!tok) throw new Error(`${locale} ${JSON.stringify(opts)}: month names ${months}`);
				s += tok;
				return;
			}
			case 'weekday': {
				const days = vals.slice(0, 1).concat(vals.slice(12, 18));
				const tok = pick(days, (list, k, j) => list[k][(j + 1) % 7], [['E', L.E], ['c', L.c ?? L.E]], opts.weekday);
				if (!tok) throw new Error(`${locale} ${JSON.stringify(opts)}: weekday names ${days}`);
				s += tok;
				return;
			}
			case 'hour': {
				const [h0, h12, h15] = vals.slice(H0);
				const pad = v.length === 2 ? 2 : 1;
				const c = h15 === '15' || h15 === null ? (h0 === '24' ? 'k' : 'H') : h0 === '0' || h0 === '00' ? 'K' : 'h';
				if (h12 === null && h15 === null) throw new Error(`${locale}: hour cycle of ${JSON.stringify(opts)}`);
				s += `{${c.repeat(pad)}}`;
				return;
			}
			case 'dayPeriod': {
				const pm = vals[H0 + 2];
				if (L.am === undefined) {
					L.am = v;
					L.pm = pm;
				} else if (L.am !== v || L.pm !== pm) {
					// A second form: kept per pattern.
					s += `{a:${v}:${pm}}`;
					return;
				}
				s += '{a}';
				return;
			}
			case 'timeZoneName':
				s += v === L.utcl ? '{zzzz}' : '{z}';
				return;
			default:
				throw new Error(`${locale}: part ${p.type} in ${JSON.stringify(opts)}`);
		}
	});
	return s;
}

// The token of a month's or weekday's name: the list (format or
// standalone) and width whose names the samples show, the asked-for width
// first.
function pick(vals, get, lists, want) {
	const widths = [['l', 4], ['s', 3], ['n', 5]];
	widths.sort((a, b) => (b[0] === want?.[0]) - (a[0] === want?.[0]));
	for (const [k, w] of widths) {
		for (const [letter, list] of lists) {
			if (vals.every((x, j) => x === null || x === get(list, k, j))) return `{${letter.repeat(w)}}`;
		}
	}
	return null;
}

// How a date and a time make one string: both, with the date as {1} and
// the time as {0}.
function glueOf(locale, both, date, time) {
	let a = both.indexOf(date);
	let b = both.lastIndexOf(time);
	if (a >= 0 && b >= a + date.length) return both.slice(0, a) + '{1}' + both.slice(a + date.length, b) + '{0}' + both.slice(b + time.length);
	b = both.indexOf(time);
	a = both.lastIndexOf(date);
	if (b >= 0 && a >= b + time.length) return both.slice(0, b) + '{0}' + both.slice(b + time.length, a) + '{1}' + both.slice(a + date.length);
	throw new Error(`${locale}: no glue in ${JSON.stringify(both)} (${date} + ${time})`);
}

const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
// A table of patterns as the distinct patterns and, for each index, its
// pattern's number (one character, or two when there are more than 64).
function table(list) {
	const uniq = [];
	const at = new Map();
	for (const p of list) {
		if (p !== null && !at.has(p)) {
			at.set(p, uniq.length);
			uniq.push(p);
		}
	}
	const wide = uniq.length + 1 > 64;
	const code = (n) => (wide ? B64[Math.floor(n / 64)] + B64[n % 64] : B64[n]);
	// 0 is no pattern.
	return { p: uniq, i: (wide ? '2' : '1') + list.map((p) => code(p === null ? 0 : at.get(p) + 1)).join('') };
}

function dates(locale) {
	const L = {};
	// Zones: UTC's name, and an offset's (GMT+1, UTC+1), short and long.
	const zone = (tz, timeZoneName = 'short') => new Intl.DateTimeFormat(locale, { timeZone: tz, timeZoneName, hour: 'numeric' }).formatToParts(T0).find((p) => p.type === 'timeZoneName').value;
	L.utc = zone('UTC');
	L.utcl = zone('UTC', 'long');
	const plus1 = zone('Etc/GMT-1');
	if (!plus1.includes('+1')) throw new Error(`${locale}: offset ${plus1}`);
	L.gmt = plus1.replace('+1', '{0}');
	L.gmt0 = zone('Atlantic/Reykjavik');
	const long1 = zone('Etc/GMT-1', 'long');
	if (!long1.includes('+01:00')) throw new Error(`${locale}: offset ${long1}`);
	L.gmtl = long1.replace('+01:00', '{0}');
	const months = (o) => names(locale, o, 'month', SAMPLES.slice(0, 12));
	L.M = {
		l: months({ month: 'long', day: 'numeric' }),
		s: months({ month: 'short', day: 'numeric' }),
		n: months({ month: 'narrow', day: 'numeric' })
	};
	const lm = { l: months({ month: 'long' }), s: months({ month: 'short' }), n: months({ month: 'narrow' }) };
	if (JSON.stringify(lm) !== JSON.stringify(L.M)) L.L = lm;
	// Weekdays from Sunday: 11 January 2026 is one.
	const week = [SAMPLES[17], T0, ...SAMPLES.slice(12, 17)];
	const days = (o) => names(locale, o, 'weekday', week);
	L.E = { l: days({ weekday: 'long', day: 'numeric' }), s: days({ weekday: 'short', day: 'numeric' }), n: days({ weekday: 'narrow', day: 'numeric' }) };
	const sd = { l: days({ weekday: 'long' }), s: days({ weekday: 'short' }), n: days({ weekday: 'narrow' }) };
	if (JSON.stringify(sd) !== JSON.stringify(L.E)) L.c = sd;

	const dp = [null];
	for (let i = 1; i < 216; i++) dp.push(pattern(locale, dateOptions(i), L));
	const tp = [];
	for (let i = 0; i < 162; i++) {
		const o = timeOptions(i);
		tp.push(fields(o) ? pattern(locale, o, L) : o.timeZoneName ? '{z}' : null);
	}
	// The glue between a date and a time, by the date's pattern.
	const glues = [];
	const glue = [null];
	const timeOnly = { hour: 'numeric', minute: '2-digit' };
	const tf = new Intl.DateTimeFormat(locale, { timeZone: UTC, ...timeOnly });
	for (let i = 1; i < 216; i++) {
		const o = dateOptions(i);
		const both = new Intl.DateTimeFormat(locale, { timeZone: UTC, ...o, ...timeOnly }).format(T0);
		const date = new Intl.DateTimeFormat(locale, { timeZone: UTC, ...o }).format(T0);
		const time = tf.format(T0);
		glue.push(glueOf(locale, both, date, time));
	}
	for (const g of glue) if (g !== null && !glues.includes(g)) glues.push(g);
	// A weekday alone and a time are one pattern (Monday, 3 PM), not glued.
	const wt = [];
	for (let w = 1; w < 4; w++) {
		for (let i = 0; i < 162; i++) {
			const o = timeOptions(i);
			wt.push(fields(o) ? pattern(locale, { weekday: W[w], ...o }, L) : null);
		}
	}
	// Most are the weekday and the time glued, by the time's kind (its
	// clock, whether it has minutes): kept are the glue of each width and
	// kind, and the patterns that differ from it.
	L.wg = [];
	L.wx = {};
	for (let w = 1; w < 4; w++) {
		const count = {};
		for (let i = 0; i < 162; i++) {
			const want = wt[(w - 1) * 162 + i];
			if (want === null || !want.includes(tp[i])) continue;
			const g = want.replace(tp[i], '{0}');
			const k = timeKind(tp[i]);
			(count[k] ??= new Map()).set(g, (count[k].get(g) ?? 0) + 1);
		}
		const glue = {};
		for (const [k, m] of Object.entries(count)) glue[k] = [...m].sort((a, b) => b[1] - a[1])[0][0];
		L.wg.push(glue);
		for (let i = 0; i < 162; i++) {
			const want = wt[(w - 1) * 162 + i];
			const g = glue[timeKind(tp[i] ?? '')];
			if (want !== null && (!g || want !== g.replace('{0}', tp[i]))) L.wx[(w - 1) * 162 + i] = want;
		}
	}
	L.dp = table(dp);
	L.tp = table(tp);
	L.g = glues;
	L.gi = glue.map((g) => (g === null ? '-' : String(glues.indexOf(g)))).join('');
	if (glues.length > 10) throw new Error(`${locale}: ${glues.length} glues`);
	// dateStyle and timeStyle, and their glue by dateStyle.
	L.ds = STYLES.map((s) => pattern(locale, { dateStyle: s }, L));
	L.ts = STYLES.map((s) => pattern(locale, { timeStyle: s }, L));
	L.sg = STYLES.map((s) => {
		const both = new Intl.DateTimeFormat(locale, { timeZone: UTC, dateStyle: s, timeStyle: 'short' }).format(T0);
		const date = new Intl.DateTimeFormat(locale, { timeZone: UTC, dateStyle: s }).format(T0);
		const time = new Intl.DateTimeFormat(locale, { timeZone: UTC, timeStyle: 'short' }).format(T0);
		return glueOf(locale, both, date, time);
	});
	return L;
}

// A number's pattern from its parts: # for the number, ¤ the currency,
// - and + the signs; the rest is literal.
function numPattern(parts) {
	let s = '';
	for (const p of parts) {
		switch (p.type) {
			case 'integer':
			case 'group':
			case 'decimal':
			case 'fraction':
				if (!s.endsWith('#')) s += '#';
				break;
			case 'currency':
				s += '¤';
				break;
			case 'minusSign':
				s += '-';
				break;
			case 'plusSign':
				s += '+';
				break;
			case 'percentSign':
				s += '%';
				break;
			case 'compact':
			case 'literal':
				if (/[#¤%+\-{}]/.test(p.value)) throw new Error(`literal ${p.value}`);
				s += p.value;
				break;
			default:
				throw new Error(`part ${p.type}`);
		}
	}
	return s;
}

function numbers(locale) {
	const N = {};
	const parts = (o, v) => new Intl.NumberFormat(locale, o).formatToParts(v);
	const p = parts({}, -1234567.5);
	N.dec = p.find((x) => x.type === 'decimal').value;
	N.grp = p.find((x) => x.type === 'group').value;
	N.minus = p.find((x) => x.type === 'minusSign').value;
	N.plus = parts({ signDisplay: 'always' }, 1).find((x) => x.type === 'plusSign').value;
	N.pct = parts({ style: 'percent' }, 1).find((x) => x.type === 'percentSign').value;
	const c = parts({ style: 'currency', currency: 'EUR' }, -1234567.5);
	const cdec = c.find((x) => x.type === 'decimal').value;
	const cgrp = c.find((x) => x.type === 'group').value;
	if (cdec !== N.dec) N.cdec = cdec;
	if (cgrp !== N.grp) N.cgrp = cgrp;
	N.mg = parts({}, 1234).some((x) => x.type === 'group') ? 1 : 2;
	N.nan = new Intl.NumberFormat(locale).format(NaN);
	N.inf = new Intl.NumberFormat(locale).format(Infinity);
	const pats = (o) => [numPattern(parts(o, 1)), numPattern(parts(o, -1))];
	N.d = pats({});
	N.p = pats({ style: 'percent' });
	N.c = pats({ style: 'currency', currency: 'EUR' });
	const sym = {};
	const nsym = {};
	for (const c of CURRENCIES) {
		const s = parts({ style: 'currency', currency: c }, 1).find((x) => x.type === 'currency').value;
		const n = parts({ style: 'currency', currency: c, currencyDisplay: 'narrowSymbol' }, 1).find((x) => x.type === 'currency').value;
		if (s !== c) sym[c] = s;
		if (n !== s) nsym[c] = n;
	}
	N.sym = sym;
	N.nsym = nsym;
	// Compact notation: for each magnitude 0 to 14, the number of digits it
	// divides by (0: none) and its pattern by plural category.
	const pr = new Intl.PluralRules(locale);
	N.k = {};
	for (const display of ['short', 'long']) {
		const f = new Intl.NumberFormat(locale, { notation: 'compact', compactDisplay: display });
		const list = [];
		for (let e = 0; e <= 14; e++) {
			const ps = f.formatToParts(10 ** e);
			if (!ps.some((x) => x.type === 'compact')) {
				list.push(0);
				continue;
			}
			const int = ps.filter((x) => x.type === 'integer').map((x) => x.value).join('');
			const div = e - (Math.max(1, int.length) - 1);
			const by = {};
			const lo = 10 ** (e - div);
			// 1 last: some locales have a pattern for exactly 1 (fr: mille).
			for (const x of [2 * lo, 1.5 * lo, 3 * lo, lo + 1, 5 * lo, 7 * lo, lo]) {
				if (x >= 10 * lo) continue;
				const cat = pr.select(x);
				const pat = numPattern(f.formatToParts(x * 10 ** div));
				if (x === 1 && by[cat] !== undefined && by[cat] !== pat) by['=1'] = pat;
				else if (by[cat] !== undefined && by[cat] !== pat) throw new Error(`${locale} compact ${display} 1e${e}: ${cat} is ${by[cat]} and ${pat}`);
				else by[cat] = pat;
			}
			// Only the categories whose pattern isn't other's.
			for (const k of Object.keys(by)) if (k !== 'other' && by[k] === by.other) delete by[k];
			list.push([div, by]);
		}
		N.k[display[0]] = list;
	}
	return N;
}

// The sample number of each plural category, for the patterns below.
function samples(locale) {
	const pr = new Intl.PluralRules(locale);
	const out = {};
	for (const n of [1, 2, 0, 3, 5, 11, 21, 101, 1000000, 1.5, 0.5]) {
		const c = pr.select(n);
		if (!(c in out)) out[c] = n;
	}
	return out;
}

function relative(locale) {
	const R = {};
	const nf = new Intl.NumberFormat(locale);
	const cats = samples(locale);
	for (const style of ['long', 'short', 'narrow']) {
		const always = new Intl.RelativeTimeFormat(locale, { style });
		const auto = new Intl.RelativeTimeFormat(locale, { style, numeric: 'auto' });
		const S = {};
		for (const unit of ['year', 'quarter', 'month', 'week', 'day', 'hour', 'minute', 'second']) {
			const u = { f: {}, p: {} };
			for (const [cat, n] of Object.entries(cats)) {
				const num = nf.format(n);
				for (const [dir, v] of [['f', n], ['p', -n]]) {
					const s = always.format(v, unit);
					if (!s.includes(num)) throw new Error(`${locale}: ${s} lacks ${num}`);
					u[dir][cat] = s.replace(num, '{0}');
				}
			}
			for (const dir of ['f', 'p']) for (const k of Object.keys(u[dir])) if (k !== 'other' && u[dir][k] === u[dir].other) delete u[dir][k];
			for (const v of [-2, -1, 0, 1, 2]) {
				const s = auto.format(v, unit);
				if (s !== always.format(v, unit)) (u.a ??= {})[v] = s;
			}
			S[unit] = u;
		}
		R[style[0]] = S;
	}
	// Narrow like short and short like long are left out.
	if (JSON.stringify(R.n) === JSON.stringify(R.s)) delete R.n;
	if (JSON.stringify(R.s) === JSON.stringify(R.l)) delete R.s;
	return R;
}

function lists(locale) {
	const out = {};
	for (const type of ['conjunction', 'disjunction', 'unit']) {
		for (const style of ['long', 'short', 'narrow']) {
			const f = new Intl.ListFormat(locale, { type, style });
			const two = f.format(['A', 'B']);
			const four = f.format(['A', 'B', 'C', 'D']);
			const between = (s, a, b) => s.slice(s.indexOf(a) + 1, s.indexOf(b));
			if (!two.startsWith('A') || !two.endsWith('B') || !four.startsWith('A') || !four.endsWith('D')) throw new Error(`${locale}: list ${four}`);
			out[type[0] + style[0]] = [between(two, 'A', 'B'), between(four, 'A', 'B'), between(four, 'B', 'C'), between(four, 'C', 'D')];
		}
	}
	return out;
}

function data(locale) {
	return { n: numbers(locale), d: dates(locale), r: relative(locale), l: lists(locale) };
}

// What of b differs from a, as a value to merge onto a.
function diff(a, b) {
	if (typeof a !== 'object' || typeof b !== 'object' || a === null || b === null || Array.isArray(a) || Array.isArray(b)) {
		return JSON.stringify(a) === JSON.stringify(b) ? undefined : b;
	}
	const out = {};
	for (const k of Object.keys(b)) {
		const d = diff(a[k], b[k]);
		if (d !== undefined) out[k] = d;
	}
	for (const k of Object.keys(a)) if (!(k in b)) out[k] = null;
	return Object.keys(out).length ? out : undefined;
}

const full = {};
for (const [key, [tag]] of Object.entries(LOCALES)) full[key] = data(tag);
const digits = {};
for (const c of CURRENCIES) {
	const d = new Intl.NumberFormat('en', { style: 'currency', currency: c }).resolvedOptions().maximumFractionDigits;
	if (d !== 2) digits[c] = d;
}

let ts = `// Code generated by scripts/intl-data.mjs from Node ${process.version}'s Intl (ICU ${process.versions.icu}, CLDR ${process.versions.cldr}). DO NOT EDIT.\n\n`;
ts += '/** The currencies whose amounts have other than two fraction digits. */\n';
ts += `export const CURRENCY_DIGITS: Record<string, number> = ${JSON.stringify(digits)};\n\n`;
ts += '/** Each locale\'s data as JSON, with its parent (`p`) when it holds only what differs. */\n';
ts += 'export const LOCALE_DATA: Record<string, string> = {\n';
for (const [l, [, parent]] of Object.entries(LOCALES)) {
	const value = parent ? { p: parent, ...diff(full[parent], full[l]) } : full[l];
	// A single-quoted string: JSON's double quotes need no escaping.
	const json = JSON.stringify(value).replace(/\\/g, '\\\\').replace(/'/g, "\\'");
	ts += `\t${JSON.stringify(l)}: '${json}',\n`;
}
ts += '};\n';
fs.writeFileSync(out, ts);
console.log(`${out}: ${ts.length} bytes`);
