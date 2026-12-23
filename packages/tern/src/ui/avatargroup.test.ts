import { describe, expect, it } from 'vitest';
import { AVATAR_TONES, avatarPlace, avatarSlots, avatarTone, initials } from './avatargroup.js';

const p = (...names: string[]) => names.map((name) => ({ name }));

describe('initials', () => {
	it('takes the first letters of two words', () => {
		expect(initials('Ada Lovelace')).toBe('AL');
		expect(initials('grace')).toBe('G');
		expect(initials('  Jean  Claude  Van ')).toBe('JC');
		expect(initials('Émile Zola')).toBe('ÉZ');
	});
});

describe('avatarSlots', () => {
	it('shows everyone when they fit', () => {
		expect(avatarSlots(p('A', 'B'), 2)).toEqual({ shown: p('A', 'B'), rest: 0 });
		expect(avatarSlots(p('A'), 3)).toEqual({ shown: p('A'), rest: 0 });
	});
	it('leaves the rest out without more', () => {
		expect(avatarSlots(p('A', 'B', 'C', 'D'), 2)).toEqual({ shown: p('A', 'B'), rest: 2 });
	});
	it('gives the last circle to +N with more', () => {
		expect(avatarSlots(p('A', 'B', 'C', 'D'), 3, true)).toEqual({ shown: p('A', 'B'), rest: 2 });
		expect(avatarSlots(p('A', 'B', 'C'), 2, true)).toEqual({ shown: p('A'), rest: 2 });
	});
	it('keeps max between 1 and 4', () => {
		expect(avatarSlots(p('A', 'B', 'C', 'D', 'E', 'F'), 9).shown).toHaveLength(4);
		expect(avatarSlots(p('A', 'B'), 0).shown).toHaveLength(1);
		expect(avatarSlots(p('A', 'B'), 1, true)).toEqual({ shown: p('A'), rest: 1 });
	});
	it('handles nobody', () => {
		expect(avatarSlots([], 2)).toEqual({ shown: [], rest: 0 });
	});
});

describe('avatarPlace', () => {
	it('keeps every circle inside the group', () => {
		for (const n of [1, 2, 3, 4])
			for (let i = 0; i < n; i++) {
				const { x, y, d } = avatarPlace(i, n);
				expect(x).toBeGreaterThanOrEqual(0);
				expect(y).toBeGreaterThanOrEqual(0);
				expect(x + d).toBeLessThanOrEqual(1.0001);
				expect(y + d).toBeLessThanOrEqual(1.0001);
			}
	});
	it('puts two faces on the diagonal, like a group chat picture', () => {
		expect(avatarPlace(0, 2)).toEqual({ x: 0, y: 0, d: 0.66 });
		expect(avatarPlace(1, 2)).toEqual({ x: 0.34, y: 0.34, d: 0.66 });
	});
});

describe('avatarTone', () => {
	it('is stable, in range, and ignores case and outer spaces', () => {
		expect(avatarTone('Ada Lovelace')).toBe(avatarTone(' ada lovelace '));
		for (const n of ['Ada Lovelace', 'Grace Hopper', 'Linus Torvalds', 'You', '', 'é']) {
			const t = avatarTone(n);
			expect(t).toBeGreaterThanOrEqual(1);
			expect(t).toBeLessThanOrEqual(AVATAR_TONES);
		}
	});
	it('spreads names over the colours', () => {
		const used = new Set(Array.from({ length: 64 }, (_, i) => avatarTone(`Person ${i}`)));
		expect(used.size).toBe(AVATAR_TONES);
	});
});
