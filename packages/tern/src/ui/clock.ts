// Times of day as ISO strings ("14:30"), for TimePicker and EventCalendar.
// Go reads them with time.Parse("15:04", …).
import { uiLocale } from './dates.js';

/** A time of day, "HH:MM" on a 24-hour clock. */
export type ISOTime = string;

/** Minutes since midnight of an "HH:MM" (or "HH:MM:SS") time; null if it isn't one. */
export function parseTime(t: string | null | undefined): number | null {
	const m = /^(\d{1,2}):(\d{2})(?::\d{2}(?:\.\d+)?)?$/.exec((t ?? '').trim());
	if (!m) return null;
	const h = Number(m[1]);
	const min = Number(m[2]);
	if (h > 23 || min > 59) return null;
	return h * 60 + min;
}

/** "HH:MM" for minutes since midnight, wrapped into one day. */
export function isoTime(minutes: number): ISOTime {
	const m = ((Math.round(minutes) % 1440) + 1440) % 1440;
	return `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;
}

/**
 * Reads a time as people type it: "14:30", "1430", "9", "9:5", "2:30 pm",
 * "2pm", "12 AM". Minutes since midnight, or null.
 */
export function readTime(text: string): number | null {
	const s = text.trim().toLowerCase().replace(/\s+/g, '').replace(/\./g, '');
	const m = /^(\d{1,2})(?::?(\d{2}))?(am|pm|a|p)?$/.exec(s) ?? /^(\d{1,2}):(\d{1,2})(am|pm|a|p)?$/.exec(s);
	if (!m) return null;
	let h = Number(m[1]);
	const min = m[2] === undefined ? 0 : Number(m[2]);
	const half = m[3]?.[0];
	if (min > 59) return null;
	if (half) {
		if (h < 1 || h > 12) return null;
		h = (h % 12) + (half === 'p' ? 12 : 0);
	} else if (h > 23) return null;
	return h * 60 + min;
}

/** Whether a locale writes times on a 12-hour clock (en-US) or a 24-hour one (de, en-GB). */
export function localeHour12(locale?: string): boolean {
	try {
		const f = new Intl.DateTimeFormat(uiLocale(locale), { hour: 'numeric', timeZone: 'UTC' });
		const o = f.resolvedOptions() as Intl.ResolvedDateTimeFormatOptions & { hourCycle?: string };
		if (typeof o.hour12 === 'boolean') return o.hour12;
		if (o.hourCycle) return o.hourCycle === 'h11' || o.hourCycle === 'h12';
		return !/13/.test(f.format(new Date(Date.UTC(2026, 0, 1, 13))));
	} catch {
		return false;
	}
}

/** A time for people: "2:30 PM", or "14:30" and "03:48" on a 24-hour clock, in the locale. */
export function formatTime(minutes: number, locale?: string, hour12?: boolean): string {
	const h12 = hour12 ?? localeHour12(locale);
	const d = new Date(Date.UTC(2026, 0, 1, Math.floor(minutes / 60), minutes % 60));
	try {
		const f = new Intl.DateTimeFormat(uiLocale(locale), { hour: h12 ? 'numeric' : '2-digit', minute: '2-digit', hour12: h12, timeZone: 'UTC' });
		if (h12) return f.format(d);
		// A 24-hour clock writes the hour with two digits ("03:48"). Engines
		// differ in whether '2-digit' pads it, so pad the hour part here.
		return f
			.formatToParts(d)
			.map((p) => (p.type === 'hour' ? p.value.padStart(2, '0') : p.value))
			.join('');
	} catch {
		const h = Math.floor(minutes / 60);
		const mm = String(minutes % 60).padStart(2, '0');
		return h12 ? `${h % 12 || 12}:${mm} ${h < 12 ? 'AM' : 'PM'}` : `${String(h).padStart(2, '0')}:${mm}`;
	}
}

/** The AM and PM words of a locale, such as ["AM", "PM"] or ["vorm.", "nachm."]. */
export function dayPeriods(locale?: string): [string, string] {
	const word = (h: number) => {
		try {
			const parts = new Intl.DateTimeFormat(uiLocale(locale), { hour: 'numeric', hour12: true, timeZone: 'UTC' }).formatToParts(new Date(Date.UTC(2026, 0, 1, h)));
			return parts.find((p) => p.type === 'dayPeriod')?.value;
		} catch {
			return undefined;
		}
	};
	return [word(9) ?? 'AM', word(15) ?? 'PM'];
}

/** The minutes of an hour a picker offers for a step: 0, 15, 30, 45 for 15. */
export function minuteSteps(step: number): number[] {
	const s = Math.min(60, Math.max(1, Math.round(step)));
	const out: number[] = [];
	for (let m = 0; m < 60; m += s) out.push(m);
	return out;
}

/** Rounds a time to the nearest step, staying within the day. */
export function snapTime(minutes: number, step: number): number {
	const s = Math.max(1, Math.round(step));
	return Math.min(1440 - s, Math.max(0, Math.round(minutes / s) * s));
}
