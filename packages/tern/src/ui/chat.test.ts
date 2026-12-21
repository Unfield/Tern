import { describe, expect, it } from 'vitest';
import { byDay, chatItems, localDay, quoteOf, readsByMessage, relativeDay, replyId, typingText, type ChatMessage } from './chat.js';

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
	it('marks where the conversation pauses, whoever writes', () => {
		const items = chatItems([msg(1, ada, at(16, 9, 0)), msg(2, bo, at(16, 9, 2)), msg(3, ada, at(16, 9, 4)), msg(4, bo, at(16, 9, 30)), msg(5, bo, at(17, 8, 0))], 'bo');
		expect(items.flatMap((i) => (i.kind === 'message' && i.pause ? [i.message.id] : []))).toEqual([3, 4, 5]);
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

describe('chat extensions', () => {
	it('quotes the original, or what the reply knows of it', () => {
		const orig = msg(1, ada, at(16, 9, 0));
		const byId = new Map([[orig.id, orig]]);
		expect(quoteOf({ ...msg(2, bo, at(16, 9, 1)), replyTo: 1 }, byId)).toEqual({ id: 1, author: ada, text: 'm1', deleted: undefined });
		expect(quoteOf({ ...msg(3, bo, at(16, 9, 1)), replyTo: { id: 9, author: ada, text: 'old' } }, byId)).toEqual({ id: 9, author: ada, text: 'old' });
		expect(quoteOf({ ...msg(4, bo, at(16, 9, 1)), replyTo: 'x' }, byId)).toEqual({ id: 'x' });
		expect(quoteOf(msg(5, bo, at(16, 9, 1)), byId)).toBeNull();
		expect(replyId({ ...msg(6, bo, 0), replyTo: { id: 0 } })).toBe(0);
	});
	it('puts each reader at their message, once, without me', () => {
		const m = readsByMessage(
			[
				{ author: ada, message: 3 },
				{ author: bo, message: 3 },
				{ author: ada, message: 1 },
				{ author: { id: 'me', name: 'Me' }, message: 3 }
			],
			'me'
		);
		expect([...m.entries()].map(([k, v]) => [k, v.map((a) => a.id)])).toEqual([[3, ['ada', 'bo']]]);
		expect(readsByMessage(undefined, 'me').size).toBe(0);
	});
	it('says who is typing', () => {
		expect(typingText([])).toBeNull();
		expect(typingText(['Ada'])).toEqual({ key: 'typingOne', params: { name: 'Ada' } });
		expect(typingText(['Ada', 'Bo'])).toEqual({ key: 'typingTwo', params: { a: 'Ada', b: 'Bo' } });
		expect(typingText(['Ada', 'Bo', 'Cy', 'Di'])).toEqual({ key: 'typingMany', params: { a: 'Ada', b: 'Bo', n: 2 } });
	});
});
