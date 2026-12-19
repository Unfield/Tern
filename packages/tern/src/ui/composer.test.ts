import { describe, expect, it } from 'vitest';
import { applyTrigger, findTrigger, sends } from './composer.js';

const at = (s: string) => {
	// "|" marks the caret.
	const caret = s.indexOf('|');
	return [s.replace('|', ''), caret] as const;
};

describe('findTrigger', () => {
	const chars = ['@', '#', ':'];
	it('finds a trigger at the start of the word before the caret', () => {
		expect(findTrigger(...at('hi @ad|'), chars)).toEqual({ char: '@', query: 'ad', start: 3, end: 6 });
		expect(findTrigger(...at('@|'), chars)).toEqual({ char: '@', query: '', start: 0, end: 1 });
		expect(findTrigger(...at('see #dep|loys now'), chars)).toEqual({ char: '#', query: 'dep', start: 4, end: 12 });
		expect(findTrigger(...at('(@gr|'), chars)?.query).toBe('gr');
		expect(findTrigger(...at('line\n:smi|'), chars)).toEqual({ char: ':', query: 'smi', start: 5, end: 9 });
	});
	it('ignores triggers inside words and after spaces', () => {
		expect(findTrigger(...at('ada@example|'), chars)).toBeNull();
		expect(findTrigger(...at('at 12:30|'), chars)).toBeNull();
		expect(findTrigger(...at('@ada |'), chars)).toBeNull();
		expect(findTrigger(...at('plain|'), chars)).toBeNull();
		expect(findTrigger(...at('@ada|'), [])).toBeNull();
	});
	it('takes the nearest trigger in the word', () => {
		expect(findTrigger(...at('@a:b|'), chars)).toBeNull();
		expect(findTrigger(...at('x :+1|'), chars)?.query).toBe('+1');
	});
	it('clamps the caret', () => {
		expect(findTrigger('@ad', 99, chars)?.query).toBe('ad');
	});
});

describe('applyTrigger', () => {
	it('replaces the trigger and query and adds a space', () => {
		const [t, c] = at('hi @ad|');
		const m = findTrigger(t, c, ['@'])!;
		expect(applyTrigger(t, m, '@ada')).toEqual({ text: 'hi @ada ', caret: 8 });
	});
	it('replaces the whole word and keeps a space that follows', () => {
		const [t, c] = at('hi @a|d there');
		const m = findTrigger(t, c, ['@'])!;
		expect(applyTrigger(t, m, '@ada')).toEqual({ text: 'hi @ada there', caret: 8 });
	});
	it('inserts emoji in place of the code', () => {
		const [t, c] = at(':tad|');
		expect(applyTrigger(t, findTrigger(t, c, [':'])!, '🎉')).toEqual({ text: '🎉 ', caret: 3 });
	});
});

describe('sends', () => {
	const key = (k: Partial<KeyboardEvent>) => ({ key: 'Enter', shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, isComposing: false, ...k });
	it('sends on Enter, not Shift+Enter, in send mode', () => {
		expect(sends(key({}), 'send')).toBe(true);
		expect(sends(key({ shiftKey: true }), 'send')).toBe(false);
		expect(sends(key({ isComposing: true }), 'send')).toBe(false);
		expect(sends(key({ key: 'a' }), 'send')).toBe(false);
	});
	it('sends on Ctrl or Cmd+Enter in newline mode', () => {
		expect(sends(key({}), 'newline')).toBe(false);
		expect(sends(key({ ctrlKey: true }), 'newline')).toBe(true);
		expect(sends(key({ metaKey: true }), 'newline')).toBe(true);
	});
});
