import { describe, expect, it, vi } from 'vitest';
import { debounced, filterOptions, step } from './options.js';

describe('step', () => {
	it('moves and clamps', () => {
		expect(step(0, -1, 1)).toBe(-1);
		expect(step(3, -1, 1)).toBe(0);
		expect(step(3, -1, -1)).toBe(2);
		expect(step(3, 1, 1)).toBe(2);
		expect(step(3, 2, 1)).toBe(2);
		expect(step(3, 2, -10)).toBe(0);
		expect(step(3, 1, 'first')).toBe(0);
		expect(step(3, 1, 'last')).toBe(2);
	});
});

describe('filterOptions', () => {
	const people = [
		{ value: 'ada', label: 'Ada Lovelace', description: '@ada:example.org' },
		{ value: 'alan', label: 'Alan Turing', description: '@alan:example.org' }
	];
	it('matches labels and descriptions', () => {
		expect(filterOptions(people, '').length).toBe(2);
		expect(filterOptions(people, 'tur').map((o) => o.value)).toEqual(['alan']);
		expect(filterOptions(people, 'ada').map((o) => o.value)).toEqual(['ada']);
	});
});

describe('debounced', () => {
	it('runs the last query once, after the wait', async () => {
		vi.useFakeTimers();
		const runs: string[] = [];
		const busy: boolean[] = [];
		const s = debounced(
			(q) => void runs.push(q),
			() => 100,
			(b) => busy.push(b)
		);
		s.search('a');
		s.search('ad');
		expect(busy).toEqual([true, true]);
		await vi.advanceTimersByTimeAsync(100);
		expect(runs).toEqual(['ad']);
		expect(busy.at(-1)).toBe(false);
		s.search('x');
		s.cancel();
		await vi.advanceTimersByTimeAsync(200);
		expect(runs).toEqual(['ad']);
		vi.useRealTimers();
	});
});
