import { uiLocale } from './dates.js';
// Lengths of time and times relative to now, for Duration and RelativeTime.

/** A unit of a formatted duration. */
export type DurationUnit = 'ms' | 's' | 'm' | 'h' | 'd';

/** The one or two parts a duration is shown as: 380 ms, 4.2 s, 1m 42s, 2h 5m, 3d 4h. */
export function durationParts(ms: number): { n: number; unit: DurationUnit }[] {
	const abs = Math.abs(ms);
	if (abs < 1000 && Math.round(abs) < 1000) return [{ n: Math.round(abs), unit: 'ms' }];
	if (abs < 9950) return [{ n: Math.round(abs / 100) / 10, unit: 's' }];
	const sec = Math.round(abs / 1000);
	if (sec < 60) return [{ n: sec, unit: 's' }];
	const two = (a: number, au: DurationUnit, b: number, bu: DurationUnit) => (b ? [{ n: a, unit: au }, { n: b, unit: bu }] : [{ n: a, unit: au }]);
	if (sec < 3600) return two(Math.floor(sec / 60), 'm', sec % 60, 's');
	const min = Math.round(abs / 60_000);
	if (min < 1440) return two(Math.floor(min / 60), 'h', min % 60, 'm');
	const hours = Math.round(abs / 3_600_000);
	return two(Math.floor(hours / 24), 'd', hours % 24, 'h');
}

/**
 * Formats a length of time in milliseconds the way developer tools do:
 * "380 ms", "4.2 s", "42 s", "1m 42s", "2h 5m", "3d 4h". locale sets the
 * decimal separator.
 */
export function formatDuration(ms: number, locale?: string): string {
	if (!Number.isFinite(ms)) return '';
	const parts = durationParts(ms);
	const sign = ms < 0 && parts.some((p) => p.n !== 0) ? '-' : '';
	const first = parts[0]!;
	if (first.unit === 'ms') return `${sign}${first.n} ms`;
	if (first.unit === 's') {
		const n = Number.isInteger(first.n) && Math.abs(ms) >= 9950 ? String(first.n) : decimal(first.n, locale);
		return `${sign}${n} s`;
	}
	return sign + parts.map((p) => `${p.n}${p.unit}`).join(' ');
}

function decimal(n: number, locale?: string): string {
	try {
		return new Intl.NumberFormat(uiLocale(locale), { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(n);
	} catch {
		return n.toFixed(1);
	}
}

/** An ISO 8601 duration for a <time datetime>: PT1M42S, P3DT4H, PT0.38S. */
export function durationISO(ms: number): string {
	if (!Number.isFinite(ms)) return 'PT0S';
	let rest = Math.round(Math.abs(ms));
	const d = Math.floor(rest / 86_400_000);
	rest -= d * 86_400_000;
	const h = Math.floor(rest / 3_600_000);
	rest -= h * 3_600_000;
	const m = Math.floor(rest / 60_000);
	rest -= m * 60_000;
	const s = rest / 1000;
	let time = '';
	if (h) time += `${h}H`;
	if (m) time += `${m}M`;
	if (s) time += `${Number(s.toFixed(3))}S`;
	const out = `P${d ? `${d}D` : ''}${time ? `T${time}` : ''}`;
	return (ms < 0 && out !== 'P' ? '-' : '') + (out === 'P' ? 'PT0S' : out);
}

export type RelativeUnit = 'second' | 'minute' | 'hour' | 'day' | 'week' | 'month' | 'year';

const SECOND = 1000;
const MINUTE = 60 * SECOND;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/**
 * How far date is from now, in the largest unit that fits, counting whole
 * units: negative in the past, positive in the future. null means it's
 * within 10 seconds of now.
 */
export function relativeTime(date: number, now: number): { value: number; unit: RelativeUnit } | null {
	const diff = date - now;
	const abs = Math.abs(diff);
	if (abs < 10 * SECOND) return null;
	const sign = diff < 0 ? -1 : 1;
	const days = abs / DAY;
	const pick = (n: number, unit: RelativeUnit) => ({ value: sign * Math.max(1, Math.floor(n)), unit });
	if (abs < MINUTE) return pick(abs / SECOND, 'second');
	if (abs < HOUR) return pick(abs / MINUTE, 'minute');
	if (abs < DAY) return pick(abs / HOUR, 'hour');
	if (days < 7) return pick(days, 'day');
	if (days < 30) return pick(days / 7, 'week');
	if (days < 365) return pick(days / 30.4375, 'month');
	return pick(days / 365.25, 'year');
}

/** How often a relative time needs redrawing: every 10 seconds under a minute, every minute under an hour, then hourly. */
export function refreshInterval(date: number, now: number): number {
	const abs = Math.abs(date - now);
	if (abs < MINUTE) return 10 * SECOND;
	if (abs < HOUR) return MINUTE;
	return HOUR;
}

/** Reads a Date, a timestamp in milliseconds or an ISO string. NaN if it isn't a time. */
export function toTime(d: Date | number | string): number {
	return d instanceof Date ? d.getTime() : typeof d === 'number' ? d : Date.parse(d);
}
