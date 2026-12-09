import { describe, expect, it } from 'vitest';
import { bannerKey, bannerScript, checklistProgress, clampStep, focusTarget, stepStatus, type Place } from './flows.js';

describe('focus after removing', () => {
	const places: Record<string, Place> = { a: 'before', b: 'before', c: 'inside', d: 'after', e: 'after' };
	const place = (c: string) => places[c] ?? 'after';
	it('picks the next element after, else the closest one before', () => {
		expect(focusTarget(['a', 'b', 'c', 'd', 'e'], place)).toBe('d');
		expect(focusTarget(['a', 'b', 'c'], place)).toBe('b');
		expect(focusTarget(['c'], place)).toBeUndefined();
		expect(focusTarget([], place)).toBeUndefined();
	});
});

describe('stepper', () => {
	it('derives a status from the current step', () => {
		expect([0, 1, 2, 3].map((i) => stepStatus(i, 1))).toEqual(['done', 'current', 'upcoming', 'upcoming']);
		expect(stepStatus(0, 1, true)).toBe('error');
		expect(stepStatus(1, 1, true)).toBe('error');
		expect(stepStatus(3, 1, false)).toBe('upcoming');
	});
	it('keeps the index in range', () => {
		expect(clampStep(-1, 4)).toBe(0);
		expect(clampStep(9, 4)).toBe(3);
		expect(clampStep(2.7, 4)).toBe(2);
		expect(clampStep(3, 0)).toBe(0);
	});
});

describe('checklist', () => {
	it('counts done items and finds the next open one', () => {
		expect(checklistProgress([{ done: true }, { done: false }, { done: true }, { done: false }])).toEqual({ done: 2, total: 4, next: 1 });
		expect(checklistProgress([{ done: true }, { done: true }])).toEqual({ done: 2, total: 2, next: -1 });
		expect(checklistProgress([])).toEqual({ done: 0, total: 0, next: -1 });
	});
});

describe('banner', () => {
	it('builds a script that hides a dismissed banner', () => {
		expect(bannerKey('maintenance')).toBe('tern.banner.maintenance');
		const s = bannerScript('maintenance');
		expect(s).toContain('localStorage.getItem("tern.banner.maintenance")');
		expect(s).toContain('[data-tern-banner=\\"maintenance\\"]{display:none!important}');
	});
	it('never closes the script element early', () => {
		const s = bannerScript('</script><script>alert(1)</script>');
		expect(s.match(/<\/script>/g)).toHaveLength(1);
		expect(s.endsWith('</script>')).toBe(true);
	});
});
