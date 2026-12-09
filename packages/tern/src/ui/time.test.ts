import { describe, expect, it } from 'vitest';
import { durationISO, formatDuration, refreshInterval, relativeTime } from './time.js';

describe('formatDuration', () => {
	it('formats lengths of time compactly', () => {
		const cases: [number, string][] = [
			[0, '0 ms'],
			[380, '380 ms'],
			[999.4, '999 ms'],
			[999.6, '1.0 s'],
			[4200, '4.2 s'],
			[9940, '9.9 s'],
			[9960, '10 s'],
			[42_000, '42 s'],
			[60_000, '1m'],
			[102_000, '1m 42s'],
			[3_599_400, '59m 59s'],
			[3_599_600, '1h'],
			[7_500_000, '2h 5m'],
			[(3 * 24 + 4) * 3_600_000, '3d 4h'],
			[-4200, '-4.2 s']
		];
		for (const [ms, want] of cases) expect(formatDuration(ms, 'en-US'), String(ms)).toBe(want);
	});

	it('uses the locale’s decimal separator', () => {
		expect(formatDuration(4200, 'de-DE')).toBe('4,2 s');
	});
});

describe('durationISO', () => {
	it('writes ISO 8601 durations', () => {
		expect(durationISO(102_000)).toBe('PT1M42S');
		expect(durationISO(380)).toBe('PT0.38S');
		expect(durationISO((3 * 24 + 4) * 3_600_000)).toBe('P3DT4H');
		expect(durationISO(0)).toBe('PT0S');
		expect(durationISO(7_500_000)).toBe('PT2H5M');
	});
});

describe('relativeTime', () => {
	const now = Date.UTC(2026, 10, 10, 12);
	it('picks the largest unit that fits', () => {
		expect(relativeTime(now - 5000, now)).toBe(null);
		expect(relativeTime(now - 42_000, now)).toEqual({ value: -42, unit: 'second' });
		expect(relativeTime(now - 3 * 60_000 - 59_000, now)).toEqual({ value: -3, unit: 'minute' });
		expect(relativeTime(now + 2 * 3_600_000, now)).toEqual({ value: 2, unit: 'hour' });
		expect(relativeTime(now - 2 * 86_400_000, now)).toEqual({ value: -2, unit: 'day' });
		expect(relativeTime(now - 14 * 86_400_000, now)).toEqual({ value: -2, unit: 'week' });
		expect(relativeTime(now - 90 * 86_400_000, now)).toEqual({ value: -2, unit: 'month' });
		expect(relativeTime(now - 800 * 86_400_000, now)).toEqual({ value: -2, unit: 'year' });
	});

	it('refreshes more often for recent times', () => {
		expect(refreshInterval(now - 30_000, now)).toBe(10_000);
		expect(refreshInterval(now - 30 * 60_000, now)).toBe(60_000);
		expect(refreshInterval(now - 3 * 3_600_000, now)).toBe(3_600_000);
	});
});
