// The layout and scale of Heatmap, an activity calendar: a column per week,
// a row per weekday, and five steps from nothing to the busiest day.

import { addDays, format, parse, type ISODate } from './dates.js';

/** Values by day, as a record or a list. Days missing from it count as 0. */
export type HeatmapData = Record<ISODate, number> | { date: ISODate; value: number }[];

/** The values by day; a day listed twice adds up. */
export function heatmapValues(data: HeatmapData): Map<ISODate, number> {
	const out = new Map<ISODate, number>();
	const entries: [string, number][] = Array.isArray(data) ? data.map((d) => [d.date, d.value]) : Object.entries(data);
	for (const [date, value] of entries) if (Number.isFinite(value)) out.set(date, (out.get(date) ?? 0) + value);
	return out;
}

/**
 * The weeks ending with the week that holds end, oldest first. Each week is
 * 7 days from weekStart (0 = Sunday); days after end are null.
 */
export function heatmapWeeks(end: ISODate, weeks: number, weekStart: number): (ISODate | null)[][] {
	const lead = (parse(end).getUTCDay() - weekStart + 7) % 7;
	let day = addDays(end, -lead - 7 * (Math.max(1, weeks) - 1));
	const out: (ISODate | null)[][] = [];
	for (let w = 0; w < Math.max(1, weeks); w++) {
		const week: (ISODate | null)[] = [];
		for (let i = 0; i < 7; i++) {
			week.push(day > end ? null : day);
			day = addDays(day, 1);
		}
		out.push(week);
	}
	return out;
}

/** The step of a value, from 0 (nothing) to 4 (a quarter of max or less from it). */
export function heatLevel(value: number, max: number): 0 | 1 | 2 | 3 | 4 {
	if (!(value > 0) || !(max > 0)) return 0;
	return Math.min(4, Math.max(1, Math.ceil((value / max) * 4))) as 1 | 2 | 3 | 4;
}

/** The range of values each step covers, for whole numbers; null for a step no whole number falls in. */
export function heatRanges(max: number): ({ from: number; to: number } | null)[] {
	const out: ({ from: number; to: number } | null)[] = [{ from: 0, to: 0 }];
	for (let k = 1; k <= 4; k++) {
		const from = Math.floor((max * (k - 1)) / 4) + 1;
		const to = Math.floor((max * k) / 4);
		out.push(max > 0 && from <= to ? { from, to } : null);
	}
	return out;
}

/** Where months start, as runs of columns: each run is labelled with its month, or '' for a run too short to label. */
export function monthRuns(weeks: (ISODate | null)[][], locale?: string): { label: string; span: number }[] {
	// A column belongs to the month that starts in it, else to its first day's.
	const runs: { date: ISODate; span: number }[] = [];
	for (const week of weeks) {
		const date = week.find((d) => d?.endsWith('-01')) ?? week.find((d) => d !== null) ?? '';
		const last = runs[runs.length - 1];
		if (last && (date === '' || last.date.slice(0, 7) === date.slice(0, 7))) last.span++;
		else runs.push({ date, span: 1 });
	}
	return runs.map((r) => ({ label: r.span >= 2 && r.date ? format(r.date, locale, { month: 'short' }) : '', span: r.span }));
}
