import { describe, expect, it } from 'vitest';
import { diffLines, hunks } from './diff.js';

const show = (before: string, after: string) =>
	diffLines(before, after)
		.map((l) => (l.kind === 'same' ? ' ' : l.kind === 'add' ? '+' : '-') + l.text)
		.join('\n');

describe('diffLines', () => {
	it('marks changed lines and keeps the rest', () => {
		expect(show('a\nb\nc\n', 'a\nB\nc\nd\n')).toBe(' a\n-b\n+B\n c\n+d');
	});

	it('handles empty sides', () => {
		expect(show('', 'x\ny')).toBe('+x\n+y');
		expect(show('x', '')).toBe('-x');
		expect(show('', '')).toBe('');
	});

	it('finds the fewest changes', () => {
		const lines = diffLines('a\nb\nc\na\nb\nb\na', 'c\nb\na\nb\na\nc');
		expect(lines.filter((l) => l.kind !== 'same')).toHaveLength(5);
	});

	it('numbers lines on both sides', () => {
		const lines = diffLines('one\ntwo\nthree', 'one\n2\nthree');
		expect(lines.map((l) => [l.old, l.new])).toEqual([
			[1, 1],
			[2, undefined],
			[undefined, 2],
			[3, 3]
		]);
	});

	it('rebuilds both texts', () => {
		const before = 'package main\n\nfunc main() {\n\tprintln("hi")\n}\n';
		const after = 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("hi")\n}\n';
		const lines = diffLines(before, after);
		expect(lines.filter((l) => l.kind !== 'add').map((l) => l.text).join('\n') + '\n').toBe(before);
		expect(lines.filter((l) => l.kind !== 'del').map((l) => l.text).join('\n') + '\n').toBe(after);
	});
});

describe('hunks', () => {
	it('folds unchanged lines away from changes', () => {
		const before = Array.from({ length: 20 }, (_, i) => `line ${i + 1}`).join('\n');
		const after = before.replace('line 10', 'line ten');
		const parts = hunks(diffLines(before, after), 2);
		expect(parts.map((p) => [p.kind, p.lines.length])).toEqual([
			['gap', 7],
			['lines', 6],
			['gap', 8]
		]);
	});
});
