import { describe, expect, it } from 'vitest';
import { byDay, chatItems, lastOwn, localDay, manyAuthors, mediaKind, quoteOf, readsByMessage, relativeDay, replyId, typingText, type ChatMessage } from './chat.js';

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

describe('lastOwn and manyAuthors', () => {
	const msg = (id: number, author: { id: string; name: string }, extra: Partial<ChatMessage> = {}): ChatMessage => ({ id, author, text: '', at: id, ...extra });
	const me = { id: 'me', name: 'Me' };
	it('finds my last message that is not deleted', () => {
		expect(lastOwn([msg(1, me), msg(2, ada), msg(3, me, { deleted: true }), msg(4, ada)], 'me')?.id).toBe(1);
		expect(lastOwn([msg(1, ada)], 'me')).toBeUndefined();
		expect(lastOwn([msg(1, me)], undefined)).toBeUndefined();
	});
	it('tells a group from a conversation with one other person', () => {
		expect(manyAuthors([msg(1, me), msg(2, ada), msg(3, ada)], 'me')).toBe(false);
		expect(manyAuthors([msg(1, ada), msg(2, bo)], 'me')).toBe(true);
		expect(manyAuthors([], 'me')).toBe(false);
	});
});

describe('mediaKind', () => {
	type N = { nodeType: number; tagName?: string; textContent?: string; className?: string; firstChild: N | null; nextSibling: N | null };
	const link = (kids: N[]) => {
		kids.forEach((k, i) => (k.nextSibling = kids[i + 1] ?? null));
		return kids[0] ?? null;
	};
	const el = (tag: string, kids: N[] = [], className = ''): N => ({ nodeType: 1, tagName: tag.toUpperCase(), className, firstChild: link(kids), nextSibling: null });
	const text = (t: string): N => ({ nodeType: 3, textContent: t, firstChild: null, nextSibling: null });
	const skip = (e: Element) => (e as unknown as N).className === 'sr';
	const kind = (n: N) => mediaKind(n as unknown as Element, skip)?.kind ?? null;
	it('finds a bubble of only images', () => {
		expect(kind(el('div', [el('span', [], 'sr'), el('img')]))).toBe('only');
		expect(kind(el('div', [el('span', [], 'sr'), text(' '), el('a', [el('picture', [el('img')])])]))).toBe('only');
		expect(kind(el('div', [el('img'), el('video')]))).toBe('only');
	});
	it('finds an image with text under it', () => {
		expect(kind(el('div', [el('img'), el('p', [text('A caption')])]))).toBe('top');
		expect(kind(el('div', [el('figure', [el('img'), el('figcaption', [text('Caption')])])]))).toBe('top');
		const lead = el('img');
		expect(mediaKind(el('div', [lead, text('hi')]) as unknown as Element, skip)?.lead).toBe(lead);
	});
	it('leaves text, and text before an image, alone', () => {
		expect(kind(el('div', [el('span', [text('Hello')])]))).toBe(null);
		expect(kind(el('div', [text('Look:'), el('img')]))).toBe(null);
		expect(kind(el('div', [el('span', [], 'sr')]))).toBe(null);
	});
});
