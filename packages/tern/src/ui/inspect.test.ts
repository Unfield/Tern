import { describe, expect, it } from 'vitest';
import { jsonCopyText, jsonKey, jsonKind, jsonPath, jsonText } from './json.js';
import { History, summarize, toLines } from './terminal.js';
import { formatMs, serviceColors, spanTree, tickStep, ticks, traceBounds, type TraceSpan } from './trace.js';

describe('jsonPath', () => {
	it('writes names with dots and indexes in brackets', () => {
		expect(jsonPath([])).toBe('$');
		expect(jsonPath(['items', 0, 'id'])).toBe('$.items[0].id');
		expect(jsonPath(['$ref', '_x1'])).toBe('$.$ref._x1');
	});

	it('quotes keys that are not names', () => {
		expect(jsonPath(['a b', '1x', 'say "hi"', ''])).toBe('$["a b"]["1x"]["say \\"hi\\""][""]');
	});
});

describe('json values', () => {
	it('knows their kinds', () => {
		expect([{}, [], 'a', 1, true, null, undefined].map(jsonKind)).toEqual(['object', 'array', 'string', 'number', 'boolean', 'null', 'null']);
	});

	it('shows and copies them', () => {
		expect(jsonText('a"b')).toBe('"a\\"b"');
		expect(jsonText(NaN)).toBe('null');
		expect(jsonText(false)).toBe('false');
		expect([jsonKey('id'), jsonKey('created at'), jsonKey(3)]).toEqual(['id', '"created at"', '3']);
		expect(jsonCopyText('plain')).toBe('plain');
		expect(jsonCopyText({ a: [1] })).toBe('{\n  "a": [\n    1\n  ]\n}');
	});
});

const spans: TraceSpan[] = [
	{ id: 'db', parentId: 'api', name: 'SELECT', service: 'postgres', start: 1010, duration: 20 },
	{ id: 'root', name: 'GET /items', service: 'web', start: 1000, duration: 120 },
	{ id: 'api', parentId: 'root', name: 'items.List', service: 'api', start: 1005, duration: 60 },
	{ id: 'cache', parentId: 'api', name: 'GET cache', service: 'redis', start: 1006, duration: 2 },
	{ id: 'lost', parentId: 'nowhere', name: 'orphan', start: 1100, duration: 5 }
];

describe('spanTree', () => {
	it('nests spans by parent in order of start', () => {
		const roots = spanTree(spans);
		expect(roots.map((n) => n.span.id)).toEqual(['root', 'lost']);
		const api = roots[0]!.children[0]!;
		expect(api.span.id).toBe('api');
		expect(api.level).toBe(2);
		expect(api.children.map((n) => [n.span.id, n.level])).toEqual([
			['cache', 3],
			['db', 3]
		]);
		expect(api.children[0]!.parent).toBe(api);
	});

	it('keeps spans caught in a cycle', () => {
		const roots = spanTree([
			{ id: 'a', parentId: 'b', name: 'a', start: 0, duration: 1 },
			{ id: 'b', parentId: 'a', name: 'b', start: 1, duration: 1 }
		]);
		expect(roots.map((n) => n.span.id)).toEqual(['a']);
		expect(roots[0]!.children.map((n) => n.span.id)).toEqual(['b']);
	});
});

describe('the time axis', () => {
	it('spans the trace from its first start', () => {
		expect(traceBounds(spans)).toEqual({ start: 1000, total: 120 });
		expect(traceBounds([])).toEqual({ start: 0, total: 0 });
	});

	it('ticks at round intervals', () => {
		expect(tickStep(120)).toBe(25);
		expect(ticks(120)).toEqual([0, 25, 50, 75, 100]);
		expect(ticks(100)).toEqual([0, 20, 40, 60, 80, 100]);
		expect(ticks(3.2)).toEqual([0, 1, 2, 3]);
		expect(ticks(4500)).toEqual([0, 1000, 2000, 3000, 4000]);
		expect(ticks(0)).toEqual([0]);
	});

	it('formats durations', () => {
		expect(formatMs(0)).toBe('0 ms');
		expect(formatMs(0.25)).toBe('0.25 ms');
		expect(formatMs(3)).toBe('3 ms');
		expect(formatMs(42.36)).toBe('42.4 ms');
		expect(formatMs(250)).toBe('250 ms');
		expect(formatMs(1500)).toBe('1.5 s');
		expect(formatMs(12000)).toBe('12 s');
	});
});

describe('serviceColors', () => {
	it('colors services in the order they first appear, after the ones named', () => {
		const c = serviceColors(spans, ['redis']);
		expect([...c]).toEqual([
			['redis', 'var(--tern-chart-1)'],
			['web', 'var(--tern-chart-2)'],
			['api', 'var(--tern-chart-3)'],
			['postgres', 'var(--tern-chart-4)']
		]);
	});

	it('never reuses a color', () => {
		const many = Array.from({ length: 10 }, (_, i): TraceSpan => ({ id: `${i}`, name: 'x', service: `s${i}`, start: i, duration: 1 }));
		const c = serviceColors(many);
		expect(c.get('s7')).toBe('var(--tern-chart-8)');
		expect(c.get('s8')).toBe('var(--tern-muted)');
	});
});

describe('terminal', () => {
	it('splits output into lines', () => {
		expect(toLines('a\nb\n')).toEqual(['a', 'b']);
		expect(toLines(['x', 'y\r\nz'])).toEqual(['x', 'y', 'z']);
		expect(toLines('')).toEqual(['']);
	});

	it('walks history like a shell', () => {
		const h = new History();
		h.push('ls');
		h.push('ls');
		h.push('');
		h.push('pwd');
		expect(h.entries).toEqual(['ls', 'pwd']);
		expect(h.down()).toBeNull();
		expect(h.up('draft')).toBe('pwd');
		expect(h.up('pwd')).toBe('ls');
		expect(h.up('ls')).toBeNull();
		expect(h.down()).toBe('pwd');
		expect(h.down()).toBe('draft');
		expect(h.down()).toBeNull();
	});

	it('summarizes output for screen readers', () => {
		const more = (n: number) => `and ${n} more`;
		expect(summarize(['a', '', 'b'], 5, more)).toBe('a\nb');
		expect(summarize(['a', 'b', 'c', 'd'], 2, more)).toBe('a\nb\nand 2 more');
	});
});
