import { describe, expect, it } from 'vitest';
import { cronErrorMessage, describeCron, nextRun, nextRuns, parseCron, parseGoDuration } from './cron.js';

// The same cases as jobs/cron_test.go, so both read schedules alike.
const base = Date.UTC(2026, 10, 10, 10, 7, 30); // a Tuesday

describe('parseCron', () => {
	it('computes the next run as the Go scheduler does', () => {
		const cases: [string, string, string?][] = [
			['* * * * *', '2026-11-10T10:08:00Z'],
			['*/15 * * * *', '2026-11-10T10:15:00Z'],
			['0 * * * *', '2026-11-10T11:00:00Z'],
			['30 9 * * *', '2026-11-11T09:30:00Z'],
			['0 9 * * mon-fri', '2026-11-11T09:00:00Z'],
			['0 9 * * sat,sun', '2026-11-14T09:00:00Z'],
			['0 0 * * 7', '2026-11-15T00:00:00Z'],
			['0 0 1 * *', '2026-12-01T00:00:00Z'],
			['0 0 1 jan *', '2027-01-01T00:00:00Z'],
			['0 0 29 2 *', '2028-02-29T00:00:00Z'],
			['0 0 13 * fri', '2026-11-13T00:00:00Z'],
			['5-10/5 * * * *', '2026-11-10T10:10:00Z'],
			['@hourly', '2026-11-10T11:00:00Z'],
			['@daily', '2026-11-11T00:00:00Z'],
			['@weekly', '2026-11-15T00:00:00Z'],
			['@every 30s', '2026-11-10T10:08:00Z'],
			['@every 1h', '2026-11-10T11:00:00Z'],
			['0 9 * * *', '2026-11-11T08:00:00Z', 'Europe/Berlin']
		];
		for (const [spec, want, tz] of cases) {
			const r = parseCron(spec);
			expect(r.ok, spec).toBe(true);
			if (!r.ok) continue;
			const next = nextRun(r.schedule, base, tz);
			expect(next === null ? null : new Date(next).toISOString().replace('.000', ''), spec).toBe(want);
		}
	});

	it('never runs on February 31', () => {
		const r = parseCron('0 0 31 2 *');
		expect(r.ok && nextRun(r.schedule, base)).toBe(null);
		expect(r.ok && nextRuns(r.schedule, base)).toEqual([]);
	});

	it('refuses what the Go scheduler refuses', () => {
		for (const spec of ['', '* * * *', '60 * * * *', '* 24 * * *', '5-1 * * * *', '*/0 * * * *', '@every 10ms', '@every soon', '* * * foo *', '* * * * * *', '1,,2 * * * *', '*-5 * * * *', '-1 * * * *', '* * 0 * *', '* * * 13 *', '* * * * 8', '@every', '@every -5m', '*/x * * * *', '@Daily']) {
			expect(parseCron(spec).ok, spec).toBe(false);
		}
	});

	it('accepts what the Go scheduler accepts', () => {
		for (const spec of ['  0 9 * * MON-Fri  ', '0\t9 * * *', '*/+5 * * * *', '+5 * * * *', '05 09 * * *', '0 0 * * 0-7', '0 0 1-31/2 * *', '0 0 * JAN-dec sun', '@annually', '@midnight', '@monthly', '@every 1.5s', '@every 1h30m', '@every  5m', '0 0 * * ſun']) {
			expect(parseCron(spec).ok, spec).toBe(true);
		}
	});

	it('says what is wrong, through i18n', () => {
		const r = parseCron('60 * * * *');
		expect(r.ok).toBe(false);
		if (!r.ok) expect(cronErrorMessage(r.error)).toBe('Minute: “60” is not between 0 and 59.');
		const f = parseCron('* * *');
		if (!f.ok) expect(cronErrorMessage(f.error)).toContain('5 fields');
		const s = parseCron('*/0 * * * *');
		if (!s.ok) expect(cronErrorMessage(s.error)).toBe('Minute: “0” is not a valid step.');
		const e = parseCron('@every 10ms');
		if (!e.ok) expect(cronErrorMessage(e.error)).toContain('@every');
	});

	it('lists the next runs, every one after the last', () => {
		const r = parseCron('0 9 * * mon');
		expect(r.ok).toBe(true);
		if (!r.ok) return;
		expect(nextRuns(r.schedule, base, 3)!.map((d) => d.toISOString())).toEqual(['2026-11-16T09:00:00.000Z', '2026-11-23T09:00:00.000Z', '2026-11-30T09:00:00.000Z']);
	});

	it('rounds @every from Go’s zero time', () => {
		const r = parseCron('@every 7h');
		if (!r.ok) throw new Error();
		// Go: time.Date(2026,11,10,10,7,30,0,UTC).Truncate(7h).Add(7h)
		expect(new Date(nextRun(r.schedule, base)!).toISOString()).toBe('2026-11-10T11:00:00.000Z');
	});

	it('walks over daylight saving changes in a time zone', () => {
		const r = parseCron('30 2 * * *');
		if (!r.ok) throw new Error();
		// 02:30 doesn't exist in Berlin on 2027-03-28.
		const runs = nextRuns(r.schedule, Date.UTC(2027, 2, 26, 12), 3, 'Europe/Berlin')!.map((d) => d.toISOString());
		expect(runs).toEqual(['2027-03-27T01:30:00.000Z', '2027-03-29T00:30:00.000Z', '2027-03-30T00:30:00.000Z']);
	});

	it('moves past a daylight saving gap where Go would loop', () => {
		const r = parseCron('@daily');
		if (!r.ok) throw new Error();
		expect(new Date(nextRun(r.schedule, Date.UTC(2027, 2, 14, 5), 'America/New_York')!).toISOString()).toBe('2027-03-15T04:00:00.000Z');
	});
});

describe('parseGoDuration', () => {
	it('reads Go durations', () => {
		expect(parseGoDuration('1h30m')).toBe(5_400_000);
		expect(parseGoDuration('1.5s')).toBe(1500);
		expect(parseGoDuration('.5s')).toBe(500);
		expect(parseGoDuration('0')).toBe(0);
		expect(parseGoDuration('300ms')).toBe(300);
		expect(parseGoDuration('-2m')).toBe(-120_000);
		for (const bad of ['', '5', '.s', '5x', '1h 30m', 'soon']) expect(parseGoDuration(bad), bad).toBe(null);
	});
});

describe('describeCron', () => {
	it('describes schedules in plain words', () => {
		const cases: [string, string][] = [
			['0 9 * * 1', 'At 09:00 on Monday'],
			['* * * * *', 'Every minute'],
			['*/5 * * * *', 'Every 5 minutes'],
			['0 * * * *', 'Every hour'],
			['15 * * * *', 'Every hour at minute 15'],
			['0 */2 * * *', 'Every 2 hours'],
			['0 0 * * *', 'At 00:00'],
			['@daily', 'At 00:00'],
			['@weekly', 'At 00:00 on Sunday'],
			['0 9,17 * * *', 'At 09:00 and 17:00'],
			['0 9 * * mon-fri', 'At 09:00 on Monday through Friday'],
			['*/15 9-17 * * 1-5', 'Every 15 minutes between 09:00 and 17:59 on Monday through Friday'],
			['0 0 1 * *', 'At 00:00 on day 1 of the month'],
			['0 0 1 1 *', 'At 00:00 on day 1 of the month in January'],
			['0 0 13 * fri', 'At 00:00 on day 13 of the month or on Friday'],
			['0 12 * jun-aug *', 'At 12:00 in June through August'],
			['0-30/10 * * * *', 'At minute every 10 from 0 through 30'],
			['@every 30s', 'Every 30 seconds'],
			['@every 5m', 'Every 5 minutes'],
			['@every 1h30m', 'Every 90 minutes'],
			['@every 1.5s', 'Every 1.5 s'],
			['* * 1 * *', 'Every minute on day 1 of the month']
		];
		for (const [spec, want] of cases) expect(describeCron(spec, 'en-US'), spec).toBe(want);
	});

	it('describes nothing for an invalid expression', () => {
		expect(describeCron('nope')).toBe('');
	});
});
