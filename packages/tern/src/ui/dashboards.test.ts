import { describe, expect, it } from 'vitest';
import { filterLabels, filtersFromQuery, filtersToQuery, toggleFilter, type Filter } from './filters.js';
import { heatLevel, heatmapValues, heatmapWeeks, heatRanges, monthRuns } from './heatmap.js';
import { usageLevel } from './usage.js';

const status: Filter = {
	key: 'status',
	label: 'Status',
	multiple: true,
	options: [
		{ value: 'ready', label: 'Ready' },
		{ value: 'failed', label: 'Failed' },
		{ value: 'error', label: 'Error' }
	]
};
const region: Filter = {
	key: 'region',
	label: 'Region',
	options: [
		{ value: 'fra', label: 'Frankfurt' },
		{ value: 'hel', label: 'Helsinki' }
	]
};
const filters = [status, region];

describe('filters', () => {
	it('reads known values from a query, in the options’ order', () => {
		expect(filtersFromQuery('?status=error&status=failed&status=nope&region=hel&region=fra&page=2', filters)).toEqual({ status: ['failed', 'error'], region: ['fra'] });
		expect(filtersFromQuery(new URLSearchParams(''), filters)).toEqual({});
	});
	it('writes a query, keeping other parameters', () => {
		const q = filtersToQuery({ status: ['failed', 'error'], region: ['fra'] }, filters, 'page=2&status=ready');
		expect(q.toString()).toBe('page=2&status=failed&status=error&region=fra');
		expect(filtersToQuery({}, filters, 'status=ready&q=api').toString()).toBe('q=api');
	});
	it('round-trips', () => {
		const v = { status: ['ready', 'error'], region: ['hel'] };
		expect(filtersFromQuery(filtersToQuery(v, filters), filters)).toEqual(v);
	});
	it('toggles several values, or swaps a single one', () => {
		let v = toggleFilter({}, status, 'error');
		v = toggleFilter(v, status, 'ready');
		expect(v).toEqual({ status: ['ready', 'error'] });
		expect(toggleFilter(toggleFilter(v, status, 'ready'), status, 'error')).toEqual({});
		let r = toggleFilter({}, region, 'fra');
		r = toggleFilter(r, region, 'hel');
		expect(r).toEqual({ region: ['hel'] });
		expect(toggleFilter(r, region, 'hel')).toEqual({});
	});
	it('labels values', () => {
		expect(filterLabels(status, ['failed', 'gone'])).toEqual(['Failed', 'gone']);
	});
});

describe('usage', () => {
	it('picks the level at the thresholds', () => {
		expect(usageLevel(79, 100)).toBe('ok');
		expect(usageLevel(80, 100)).toBe('warn');
		expect(usageLevel(95, 100)).toBe('critical');
		expect(usageLevel(100, 100)).toBe('full');
		expect(usageLevel(101, 100)).toBe('over');
		expect(usageLevel(50, 100, 0.5, 0.6)).toBe('warn');
		expect(usageLevel(0, 0)).toBe('ok');
		expect(usageLevel(1, 0)).toBe('over');
	});
});

describe('heatmap', () => {
	it('adds up values by day', () => {
		const m = heatmapValues([
			{ date: '2026-03-03', value: 2 },
			{ date: '2026-03-03', value: 3 },
			{ date: '2026-03-04', value: NaN }
		]);
		expect([...m]).toEqual([['2026-03-03', 5]]);
		expect(heatmapValues({ '2026-03-03': 1 }).get('2026-03-03')).toBe(1);
	});
	it('lays out weeks ending with the week of end', () => {
		// 2026-03-04 is a Wednesday.
		const w = heatmapWeeks('2026-03-04', 3, 0);
		expect(w).toHaveLength(3);
		expect(w[0]![0]).toBe('2026-02-15'); // a Sunday
		expect(w[2]).toEqual(['2026-03-01', '2026-03-02', '2026-03-03', '2026-03-04', null, null, null]);
		const monday = heatmapWeeks('2026-03-04', 1, 1);
		expect(monday[0]).toEqual(['2026-03-02', '2026-03-03', '2026-03-04', null, null, null, null]);
		expect(heatmapWeeks('2026-03-07', 53, 0).flat().filter(Boolean)).toHaveLength(53 * 7);
	});
	it('scales values to five steps', () => {
		expect([0, -1, 1, 3, 4, 6, 9, 12, 20].map((v) => heatLevel(v, 12))).toEqual([0, 0, 1, 1, 2, 2, 3, 4, 4]);
		expect(heatLevel(5, 0)).toBe(0);
		expect(heatLevel(0.1, 100)).toBe(1);
	});
	it('gives each step its range', () => {
		expect(heatRanges(12)).toEqual([{ from: 0, to: 0 }, { from: 1, to: 3 }, { from: 4, to: 6 }, { from: 7, to: 9 }, { from: 10, to: 12 }]);
		expect(heatRanges(2)).toEqual([{ from: 0, to: 0 }, null, { from: 1, to: 1 }, null, { from: 2, to: 2 }]);
	});
	it('labels the columns where months start', () => {
		const runs = monthRuns(heatmapWeeks('2026-03-04', 8, 0), 'en-US');
		expect(runs.reduce((n, r) => n + r.span, 0)).toBe(8);
		// Too narrow for a label: March's one column.
		expect(runs).toEqual([
			{ label: 'Jan', span: 3 },
			{ label: 'Feb', span: 4 },
			{ label: '', span: 1 }
		]);
	});
});
