// Cron schedules as Tern's Go scheduler reads them (jobs/cron.go): the
// same syntax, the same errors, and the same next run times, so what
// CronInput accepts is what jobs.ParseSchedule accepts.

import { uiLocale } from './dates.js';
import { tb } from '../runtime/i18n.svelte.js';
import { formatDuration } from './time.js';

/** A parsed schedule: five cron fields, or @every with a duration. */
export type CronSchedule =
	| {
			kind: 'cron';
			/** The expression after macros such as @daily were replaced. */
			fields: [string, string, string, string, string];
			minute: boolean[];
			hour: boolean[];
			dom: boolean[];
			month: boolean[];
			dow: boolean[];
			domStar: boolean;
			dowStar: boolean;
	  }
	| { kind: 'every'; ms: number };

/** Why an expression doesn't parse: an i18n key under tern.ui.cron.error and its values. */
export type CronError = { key: string; params?: Record<string, unknown> };

export type CronResult = { ok: true; schedule: CronSchedule } | { ok: false; error: CronError };

// Go's unicode.IsSpace, which strings.Fields and strings.TrimSpace use.
const space = '\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000';
const spaces = new RegExp(`[${space}]+`);
const trimRe = new RegExp(`^[${space}]+|[${space}]+$`, 'g');
const trim = (s: string) => s.replace(trimRe, '');

const macros: Record<string, string> = {
	'@yearly': '0 0 1 1 *',
	'@annually': '0 0 1 1 *',
	'@monthly': '0 0 1 * *',
	'@weekly': '0 0 * * 0',
	'@daily': '0 0 * * *',
	'@midnight': '0 0 * * *',
	'@hourly': '0 * * * *'
};

const MONTHS = ['', 'jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec'];
const WEEKDAYS = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];
const FIELDS = ['minute', 'hour', 'day', 'month', 'weekday'] as const;
const LIMITS: [number, number, string[] | null][] = [
	[0, 59, null],
	[0, 23, null],
	[1, 31, null],
	[1, 12, MONTHS],
	[0, 7, WEEKDAYS]
];

class FieldError extends Error {
	constructor(
		readonly key: string,
		readonly params: Record<string, unknown>
	) {
		super(key);
	}
}

/** strconv.Atoi: an optional sign and decimal digits that fit in an int64. */
function atoi(s: string): number | null {
	if (!/^[+-]?[0-9]+$/.test(s)) return null;
	const n = BigInt(s);
	if (n > 9223372036854775807n || n < -9223372036854775808n) return null;
	return Number(n);
}

/** strings.EqualFold for the ASCII names, including the two non-ASCII letters that fold to s and k. */
function equalFold(a: string, b: string): boolean {
	const fold = (s: string) => [...s].map((c) => (c === 'ſ' ? 's' : c === 'K' ? 'k' : c <= '\u007f' ? c.toLowerCase() : c)).join('');
	return fold(a) === fold(b);
}

function value(s: string, lo: number, hi: number, names: string[] | null): number {
	if (names) {
		for (let i = 0; i < names.length; i++) if (names[i] && equalFold(s, names[i]!)) return i;
	}
	const v = atoi(s);
	if (v === null || v < lo || v > hi) throw new FieldError('value', { value: s, min: lo, max: hi });
	return v;
}

function parseField(field: string, lo: number, hi: number, names: string[] | null): boolean[] {
	const set = new Array<boolean>(hi + 1).fill(false);
	for (const part of field.split(',')) {
		const slash = part.indexOf('/');
		const rng = slash < 0 ? part : part.slice(0, slash);
		const hasStep = slash >= 0;
		let step = 1;
		if (hasStep) {
			const stepStr = part.slice(slash + 1);
			const n = atoi(stepStr);
			if (n === null || n <= 0) throw new FieldError('step', { step: stepStr });
			step = n;
		}
		let from: number;
		let to: number;
		if (rng === '*') {
			from = lo;
			to = hi;
		} else if (rng.includes('-')) {
			const dash = rng.indexOf('-');
			from = value(rng.slice(0, dash), lo, hi, names);
			to = value(rng.slice(dash + 1), lo, hi, names);
			if (from > to) throw new FieldError('range', { range: rng });
		} else {
			from = to = value(rng, lo, hi, names);
			if (hasStep) to = hi;
		}
		for (let v = from; v <= to; v += step) set[v] = true;
	}
	return set;
}

/** time.ParseDuration, in milliseconds, or null. */
export function parseGoDuration(s: string): number | null {
	const units: Record<string, number> = { ns: 1e-6, us: 1e-3, 'µs': 1e-3, 'μs': 1e-3, ms: 1, s: 1000, m: 60_000, h: 3_600_000 };
	let rest = s;
	let neg = false;
	if (rest[0] === '-' || rest[0] === '+') {
		neg = rest[0] === '-';
		rest = rest.slice(1);
	}
	if (rest === '0') return 0;
	if (rest === '') return null;
	let total = 0;
	while (rest !== '') {
		const m = /^([0-9]*)(\.([0-9]*))?/.exec(rest)!;
		const whole = m[1]!;
		const frac = m[3] ?? '';
		if (whole === '' && frac === '') return null;
		rest = rest.slice(m[0].length);
		const u = /^[^0-9.]*/.exec(rest)![0];
		if (u === '' || !(u in units)) return null;
		rest = rest.slice(u.length);
		total += Number(`${whole || '0'}.${frac || '0'}`) * units[u]!;
	}
	// Go refuses durations past an int64 of nanoseconds, about 292 years.
	if (total * 1e6 > 9.223372036854775807e18) return null;
	return neg ? -total : total;
}

/** Parses a schedule as jobs.ParseSchedule does. */
export function parseCron(input: string): CronResult {
	let spec = trim(input);
	if (spec.startsWith('@every ')) {
		const rest = trim(spec.slice(7));
		const ms = parseGoDuration(rest);
		if (ms === null || ms < 1000) return { ok: false, error: { key: 'every', params: { duration: rest } } };
		return { ok: true, schedule: { kind: 'every', ms } };
	}
	spec = macros[spec] ?? spec;
	const fields = spec.split(spaces).filter(Boolean);
	if (fields.length !== 5) return { ok: false, error: { key: 'fields', params: { n: fields.length } } };
	const sets: boolean[][] = [];
	for (let i = 0; i < 5; i++) {
		const [lo, hi, names] = LIMITS[i]!;
		try {
			sets.push(parseField(fields[i]!, lo, hi, names));
		} catch (e) {
			if (!(e instanceof FieldError)) throw e;
			return { ok: false, error: { key: e.key, params: { ...e.params, field: FIELDS[i] } } };
		}
	}
	const dow = sets[4]!;
	if (dow[7]) dow[0] = true; // 7 is Sunday too
	const star = (f: string) => f === '*' || f.startsWith('*/');
	return {
		ok: true,
		schedule: {
			kind: 'cron',
			fields: fields as [string, string, string, string, string],
			minute: sets[0]!,
			hour: sets[1]!,
			dom: sets[2]!,
			month: sets[3]!,
			dow,
			domStar: star(fields[2]!),
			dowStar: star(fields[4]!)
		}
	};
}

// Wall clock times in a time zone. UTC is plain arithmetic, so it works
// anywhere; other zones need the browser's Intl.
type Wall = { y: number; mo: number; d: number; h: number; mi: number };
const formatters = new Map<string, Intl.DateTimeFormat>();

function wallOf(ms: number, tz: string): Wall {
	if (tz === 'UTC') {
		const t = new Date(ms);
		return { y: t.getUTCFullYear(), mo: t.getUTCMonth() + 1, d: t.getUTCDate(), h: t.getUTCHours(), mi: t.getUTCMinutes() };
	}
	let f = formatters.get(tz);
	if (!f) {
		f = new Intl.DateTimeFormat('en-US', { timeZone: tz, hourCycle: 'h23', year: 'numeric', month: 'numeric', day: 'numeric', hour: 'numeric', minute: 'numeric' });
		formatters.set(tz, f);
	}
	const p: Record<string, number> = {};
	for (const part of f.formatToParts(new Date(ms))) if (part.type !== 'literal') p[part.type] = Number(part.value);
	if (p.year === undefined || p.minute === undefined) throw new Error('no time zone support');
	return { y: p.year, mo: p.month!, d: p.day!, h: p.hour! % 24, mi: p.minute };
}

/**
 * time.Date: a wall clock time in tz, normalizing overflowing fields, as
 * Go resolves it. For a time in a daylight saving gap Go can answer a time
 * before after; the scheduler then loops forever, so this takes the time
 * past the gap instead.
 */
function instantOf(y: number, mo: number, d: number, h: number, mi: number, tz: string, after = -Infinity): number {
	const guess = Date.UTC(y, mo - 1, d, h, mi);
	if (tz === 'UTC') return guess;
	const offset = (t: number) => {
		const w = wallOf(t, tz);
		return Date.UTC(w.y, w.mo - 1, w.d, w.h, w.mi) - Math.floor(t / 60_000) * 60_000;
	};
	const o1 = offset(guess);
	const t = guess - o1;
	const o2 = offset(t);
	const go = o1 === o2 ? t : guess - o2;
	return go > after ? go : Math.max(t, guess - o2, after + 60_000);
}

const weekday = (w: Wall) => new Date(Date.UTC(w.y, w.mo - 1, w.d)).getUTCDay();

// Milliseconds between Go's zero time (year 1) and the Unix epoch, which
// @every rounds from.
const goZero = 62_135_596_800_000;

/** The first run strictly after t, as the Go scheduler computes it, or null for never. */
export function nextRun(s: CronSchedule, t: number, timeZone = 'UTC'): number | null {
	if (s.kind === 'every') {
		const z = t + goZero;
		return z - (((z % s.ms) + s.ms) % s.ms) + s.ms - goZero;
	}
	const dayMatches = (w: Wall) => {
		const dom = s.dom[w.d] === true;
		const dow = s.dow[weekday(w)] === true;
		if (s.domStar && s.dowStar) return true;
		if (s.domStar) return dow;
		if (s.dowStar) return dom;
		return dom || dow;
	};
	t = Math.floor(t / 60_000) * 60_000 + 60_000;
	const start = wallOf(t, timeZone);
	const limit = instantOf(start.y + 5, start.mo, start.d, start.h, start.mi, timeZone);
	while (t < limit) {
		const w = wallOf(t, timeZone);
		if (!s.month[w.mo]) {
			t = instantOf(w.y, w.mo + 1, 1, 0, 0, timeZone, t);
			continue;
		}
		if (!dayMatches(w)) {
			t = instantOf(w.y, w.mo, w.d + 1, 0, 0, timeZone, t);
			continue;
		}
		if (!s.hour[w.h]) {
			t = instantOf(w.y, w.mo, w.d, w.h + 1, 0, timeZone, t);
			continue;
		}
		if (!s.minute[w.mi]) {
			t += 60_000;
			continue;
		}
		return t;
	}
	return null; // never, such as "0 0 31 2 *"
}

/** The next count runs after from, fewer if the schedule stops, or null if the time zone can't be computed here. */
export function nextRuns(s: CronSchedule, from: number, count = 3, timeZone = 'UTC'): Date[] | null {
	const out: Date[] = [];
	try {
		let t = from;
		while (out.length < count) {
			const n = nextRun(s, t, timeZone);
			if (n === null) break;
			out.push(new Date(n));
			t = n;
		}
	} catch {
		return null;
	}
	return out;
}

/** The error's message in the current locale. */
export function cronErrorMessage(e: CronError): string {
	const params = { ...e.params };
	if (typeof params.field === 'string') params.field = tb(`tern.ui.cron.field.${params.field}`);
	return tb(`tern.ui.cron.error.${e.key}`, params);
}

// Names that read the same on the server, whose Intl shim only knows
// English, and in the browser.
const EN_WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const EN_MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

function weekdayName(i: number, locale?: string): string {
	try {
		// 2026-11-15 is a Sunday.
		const s = new Intl.DateTimeFormat(uiLocale(locale), { weekday: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, 10, 15 + (i % 7))));
		if (!/\d/.test(s)) return s;
	} catch {
		// fall through
	}
	return EN_WEEKDAYS[i % 7]!;
}

function monthName(i: number, locale?: string): string {
	try {
		const s = new Intl.DateTimeFormat(uiLocale(locale), { month: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, i - 1, 1)));
		if (!/\d/.test(s)) return s;
	} catch {
		// fall through
	}
	return EN_MONTHS[i - 1]!;
}

function list(items: string[], locale?: string): string {
	if (items.length < 2) return items[0] ?? '';
	try {
		return new Intl.ListFormat(uiLocale(locale), { type: 'conjunction' }).format(items);
	} catch {
		return items.join(', ');
	}
}

const pad = (n: number) => String(n).padStart(2, '0');

type Part = { kind: 'value'; v: number } | { kind: 'range'; from: number; to: number } | { kind: 'step'; from: number | null; to: number | null; n: number };

/** The parts of a field that parseCron accepted, for describing it. */
function parts(field: string, i: number): Part[] {
	const [lo, hi, names] = LIMITS[i]!;
	return field.split(',').map((part): Part => {
		const [rng, stepStr] = part.split('/') as [string, string | undefined];
		const range = (r: string) => {
			const dash = r.indexOf('-');
			return [value(r.slice(0, dash), lo, hi, names), value(r.slice(dash + 1), lo, hi, names)] as const;
		};
		if (stepStr !== undefined) {
			const n = atoi(stepStr)!;
			if (rng === '*') return { kind: 'step', from: null, to: null, n };
			if (rng.includes('-')) {
				const [from, to] = range(rng);
				return { kind: 'step', from, to, n };
			}
			return { kind: 'step', from: value(rng, lo, hi, names), to: null, n };
		}
		if (rng === '*') return { kind: 'range', from: lo, to: hi };
		if (rng.includes('-')) {
			const [from, to] = range(rng);
			return from === to ? { kind: 'value', v: from } : { kind: 'range', from, to };
		}
		return { kind: 'value', v: value(rng, lo, hi, names) };
	});
}

function fieldText(field: string, i: number, locale: string | undefined): string {
	const name = (v: number) => (i === 4 ? weekdayName(v, locale) : i === 3 ? monthName(v, locale) : String(v));
	return list(
		parts(field, i).map((p) => {
			if (p.kind === 'value') return name(p.v);
			if (p.kind === 'range') return tb('tern.ui.cron.range', { from: name(p.from), to: name(p.to) });
			if (p.from === null) return tb('tern.ui.cron.step', { n: p.n });
			if (p.to === null) return tb('tern.ui.cron.stepFrom', { n: p.n, from: name(p.from) });
			return tb('tern.ui.cron.stepRange', { n: p.n, from: name(p.from), to: name(p.to) });
		}),
		locale
	);
}

function everyText(ms: number): string {
	if (ms % 3_600_000 === 0) return tb('tern.ui.cron.everyHours', { n: ms / 3_600_000 });
	if (ms % 60_000 === 0) return tb('tern.ui.cron.everyMinutes', { n: ms / 60_000 });
	if (ms % 1000 === 0) return tb('tern.ui.cron.everySeconds', { n: ms / 1000 });
	return tb('tern.ui.cron.every', { duration: formatDuration(ms) });
}

/** Describes a schedule in plain words, such as "At 09:00 on Monday", or returns "" if it doesn't parse. */
export function describeCron(spec: string, locale?: string): string {
	const r = parseCron(spec);
	if (!r.ok) return '';
	const s = r.schedule;
	if (s.kind === 'every') return everyText(s.ms);
	const [mf, hf, domf, monf, dowf] = s.fields;
	const mp = parts(mf, 0);
	const hp = parts(hf, 1);
	const single = (p: Part[]) => p.length === 1 && p[0]!.kind === 'value';
	const all = (f: string) => f === '*';
	const everyN = (p: Part[]) => (p.length === 1 && p[0]!.kind === 'step' && p[0]!.from === null ? p[0]!.n : 0);
	const out: string[] = [];

	const minute = single(mp) ? (mp[0] as { v: number }).v : -1;
	if (minute >= 0 && hp.every((p) => p.kind === 'value')) {
		// Exact times: "At 09:00", "At 09:00 and 17:00".
		const hours = hp.map((p) => (p as { v: number }).v).sort((a, b) => a - b);
		out.push(tb('tern.ui.cron.at', { times: list(hours.map((h) => `${pad(h)}:${pad(minute)}`), locale) }));
	} else if (minute >= 0 && (all(hf) || everyN(hp))) {
		const n = all(hf) ? 1 : everyN(hp);
		out.push(minute === 0 ? tb('tern.ui.cron.everyHours', { n }) : tb('tern.ui.cron.everyHoursAtMinute', { n, minute }));
	} else {
		if (all(mf)) out.push(tb('tern.ui.cron.everyMinutes', { n: 1 }));
		else if (everyN(mp)) out.push(tb('tern.ui.cron.everyMinutes', { n: everyN(mp) }));
		else out.push(tb('tern.ui.cron.atMinute', { minutes: fieldText(mf, 0, locale) }));
		if (!all(hf)) {
			const h = hp[0]!;
			if (hp.length === 1 && h.kind === 'range') out.push(tb('tern.ui.cron.betweenHours', { from: `${pad(h.from)}:00`, to: `${pad(h.to)}:59` }));
			else if (everyN(hp)) out.push(tb('tern.ui.cron.hoursEvery', { n: everyN(hp) }));
			else out.push(tb('tern.ui.cron.pastHour', { hours: fieldText(hf, 1, locale) }));
		}
	}

	// The day fields as the scheduler reads them: a field starting with *
	// doesn't restrict, and when both are restricted either one matches.
	if (!s.domStar && !s.dowStar) out.push(tb('tern.ui.cron.onDaysOr', { days: fieldText(domf, 2, locale), weekdays: fieldText(dowf, 4, locale) }));
	else if (!s.domStar) out.push(tb('tern.ui.cron.onDays', { days: fieldText(domf, 2, locale) }));
	else if (!s.dowStar) out.push(tb('tern.ui.cron.onWeekdays', { weekdays: fieldText(dowf, 4, locale) }));
	if (!all(monf)) out.push(tb('tern.ui.cron.inMonths', { months: fieldText(monf, 3, locale) }));
	return out.join(' ');
}
