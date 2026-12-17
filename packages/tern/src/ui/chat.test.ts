import { describe, expect, it } from 'vitest';
import { byDay, chatItems, localDay, relativeDay, type ChatMessage } from './chat.js';

const ada = { id: 'ada', name: 'Ada' };
const bo = { id: 'bo', name: 'Bo' };
const at = (d: number, h: number, m: number) => new Date(2026, 11, d, h, m).getTime();
const msg = (id: number, author: typeof ada, t: number): ChatMessage => ({ id, author, text: `m${id}`, at: t });

describe('chat', () => {
	it('separates days and groups messages by author and pause', () => {
		const items = chatItems(
			[msg(1, ada, at(16, 9, 0)), msg(2, ada, at(16, 9, 3)), msg(3, bo, at(16, 9, 4)), msg(4, bo, at(16, 9, 20)), msg(5, bo, at(17, 8, 0))],
			'bo'
		);
		expect(items.map((i) => (i.kind === 'day' ? i.day : `${i.message.id}${i.own ? '*' : ''}${i.first ? 'F' : ''}${i.last ? 'L' : ''}`))).toEqual([
			'2026-12-16',
			'1F',
			'2L',
			'3*FL',
			'4*FL',
			'2026-12-17',
			'5*FL'
		]);
	});
	it('names today and yesterday', () => {
		const now = at(17, 12, 0);
		expect(relativeDay(localDay(now), now)).toBe('today');
		expect(relativeDay('2026-12-16', now)).toBe('yesterday');
		expect(relativeDay('2026-12-15', now)).toBeNull();
		expect(relativeDay('2026-12-31', at(1, 12, 0) + 0)).toBeNull();
	});
	it('groups by day, newest first', () => {
		const g = byDay([{ t: at(17, 9, 0) }, { t: at(15, 9, 0) }, { t: at(17, 8, 0) }], (x) => x.t);
		expect(g.map((x) => [x.day, x.items.length])).toEqual([
			['2026-12-17', 2],
			['2026-12-15', 1]
		]);
	});
});
