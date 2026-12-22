import { describe, expect, it } from 'vitest';
import { formatTime, isoTime, localeHour12, minuteSteps, parseTime, readTime, snapTime } from './clock.js';

describe('clock', () => {
	it('parses ISO times as Go writes them with 15:04', () => {
		expect(parseTime('14:30')).toBe(870);
		expect(parseTime('00:00')).toBe(0);
		expect(parseTime('23:59:59')).toBe(1439);
		expect(parseTime('9:05')).toBe(545);
		expect(parseTime('24:00')).toBeNull();
		expect(parseTime('12:60')).toBeNull();
		expect(parseTime('noon')).toBeNull();
		expect(parseTime(null)).toBeNull();
	});
	it('writes minutes as HH:MM, wrapping into the day', () => {
		expect(isoTime(870)).toBe('14:30');
		expect(isoTime(5)).toBe('00:05');
		expect(isoTime(1440)).toBe('00:00');
		expect(isoTime(-30)).toBe('23:30');
	});
	it('reads times as people type them', () => {
		expect(readTime('14:30')).toBe(870);
		expect(readTime('1430')).toBe(870);
		expect(readTime('9')).toBe(540);
		expect(readTime('2:30 pm')).toBe(870);
		expect(readTime('2pm')).toBe(840);
		expect(readTime('12 AM')).toBe(0);
		expect(readTime('12pm')).toBe(720);
		expect(readTime('9:5')).toBe(545);
		expect(readTime('13pm')).toBeNull();
		expect(readTime('25')).toBeNull();
		expect(readTime('7:75')).toBeNull();
	});
	it('knows 12- and 24-hour locales', () => {
		expect(localeHour12('en-US')).toBe(true);
		expect(localeHour12('de-DE')).toBe(false);
		expect(localeHour12('en-GB')).toBe(false);
	});
	it('formats times for a locale or a clock', () => {
		expect(formatTime(870, 'de-DE')).toBe('14:30');
		expect(formatTime(870, 'en-US').replace(/\s/g, ' ')).toBe('2:30 PM');
		expect(formatTime(870, 'en-US', false)).toBe('14:30');
		// A 24-hour clock writes the hour with two digits, in every engine.
		expect(formatTime(228, 'de-DE')).toBe('03:48');
		expect(formatTime(228, 'en-GB')).toBe('03:48');
		expect(formatTime(228, 'en-US', false)).toBe('03:48');
		expect(formatTime(228, 'en-US').replace(/\s/g, ' ')).toBe('3:48 AM');
	});
	it('offers minutes in steps and snaps to them', () => {
		expect(minuteSteps(15)).toEqual([0, 15, 30, 45]);
		expect(minuteSteps(25)).toEqual([0, 25, 50]);
		expect(minuteSteps(0)).toHaveLength(60);
		expect(snapTime(8 * 60 + 7, 15)).toBe(8 * 60);
		expect(snapTime(8 * 60 + 8, 15)).toBe(8 * 60 + 15);
		expect(snapTime(23 * 60 + 58, 15)).toBe(23 * 60 + 45);
	});
});
