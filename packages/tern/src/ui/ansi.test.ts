import { describe, expect, it } from 'vitest';
import { parseAnsi, stripAnsi } from './ansi.js';

describe('parseAnsi', () => {
	it('keeps plain lines whole', () => {
		expect(parseAnsi('ready in 12ms')).toEqual([{ text: 'ready in 12ms', classes: '', style: '' }]);
	});

	it('maps colors and styles to classes and resets', () => {
		expect(parseAnsi('\x1b[1;32m✓\x1b[0m built \x1b[91merror\x1b[39m!')).toEqual([
			{ text: '✓', classes: 'f2 bold', style: '' },
			{ text: ' built ', classes: '', style: '' },
			{ text: 'error', classes: 'f9', style: '' },
			{ text: '!', classes: '', style: '' }
		]);
	});

	it('turns 256 and 24-bit colors into styles', () => {
		expect(parseAnsi('\x1b[38;5;196mred\x1b[48;2;1;2;3mbg')).toEqual([
			{ text: 'red', classes: '', style: 'color:rgb(255,0,0);' },
			{ text: 'bg', classes: '', style: 'color:rgb(255,0,0);background:rgb(1,2,3);' }
		]);
		expect(parseAnsi('\x1b[38;5;4mx')[0]?.classes).toBe('f4');
	});

	it('drops other escape sequences', () => {
		expect(stripAnsi('\x1b[2K\x1b[1Gdone\x1b]0;title\x07\r')).toBe('done');
		expect(parseAnsi('\x1b[?25lhi\x1b[?25h')).toEqual([{ text: 'hi', classes: '', style: '' }]);
	});
});
