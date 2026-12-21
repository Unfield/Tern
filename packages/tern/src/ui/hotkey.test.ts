import { describe, expect, it } from 'vitest';
import { hotkey, isEditable, matchesHotkey, parseHotkey } from './hotkey.js';

type Key = { key: string; code?: string; ctrlKey?: boolean; altKey?: boolean; shiftKey?: boolean; metaKey?: boolean; repeat?: boolean; isComposing?: boolean; target?: unknown };

const ev = (k: Key) => ({ code: '', ctrlKey: false, altKey: false, shiftKey: false, metaKey: false, ...k });

/** A stand-in for window that records the listener, and events with a target. */
function harness(combo: string, options: Parameters<typeof hotkey>[2] = {}) {
	let listener: ((e: unknown) => void) | null = null;
	const target = {
		addEventListener: (_: string, l: (e: unknown) => void) => (listener = l),
		removeEventListener: (_: string, l: unknown) => {
			if (l === listener) listener = null;
		}
	} as unknown as EventTarget;
	const fired: string[] = [];
	const stop = hotkey(combo, (e) => fired.push(e.key), { target, ...options });
	const press = (k: Key) => {
		let prevented = false;
		const e = { ...ev(k), repeat: k.repeat ?? false, isComposing: k.isComposing ?? false, keyCode: 0, target: k.target ?? null, composedPath: () => (k.target ? [k.target] : []), preventDefault: () => (prevented = true) };
		listener?.(e);
		return prevented;
	};
	return { fired, press, stop, listening: () => listener !== null };
}

const input = (type = 'text') => ({ tagName: 'INPUT', type, isContentEditable: false });
const div = (editable = false) => ({ tagName: 'DIV', isContentEditable: editable });

describe('parseHotkey', () => {
	it('reads modifiers and the key', () => {
		expect(parseHotkey('ctrl+shift+K')).toEqual({ key: 'k', ctrl: true, alt: false, shift: true, meta: false });
		expect(parseHotkey('alt+/')).toEqual({ key: '/', ctrl: false, alt: true, shift: false, meta: false });
		expect(parseHotkey('Escape').key).toBe('escape');
		expect(parseHotkey('esc').key).toBe('escape');
		expect(parseHotkey('?').key).toBe('?');
	});
	it('makes mod ⌘ on Apple devices and Ctrl elsewhere', () => {
		expect(parseHotkey('mod+k', true)).toMatchObject({ meta: true, ctrl: false });
		expect(parseHotkey('mod+k', false)).toMatchObject({ meta: false, ctrl: true });
	});
	it('takes + as a key', () => {
		expect(parseHotkey('ctrl++')).toMatchObject({ key: '+', ctrl: true });
		expect(parseHotkey('+').key).toBe('+');
		expect(parseHotkey('ctrl+plus').key).toBe('+');
	});
	it('refuses unknown modifiers and a missing key', () => {
		expect(() => parseHotkey('hyper+k')).toThrow(/unknown modifier/);
		expect(() => parseHotkey('ctrl+')).toThrow();
	});
});

describe('matchesHotkey', () => {
	it('needs exactly the combo’s modifiers', () => {
		const c = parseHotkey('mod+k', false);
		expect(matchesHotkey(ev({ key: 'k', ctrlKey: true }), c, false)).toBe(true);
		expect(matchesHotkey(ev({ key: 'K', ctrlKey: true }), c, false)).toBe(true);
		expect(matchesHotkey(ev({ key: 'k', metaKey: true }), c, false)).toBe(false);
		expect(matchesHotkey(ev({ key: 'k', ctrlKey: true, altKey: true }), c, false)).toBe(false);
		expect(matchesHotkey(ev({ key: 'K', ctrlKey: true, shiftKey: true }), c, false)).toBe(false);
		expect(matchesHotkey(ev({ key: 'j', ctrlKey: true }), c, false)).toBe(false);
	});
	it('ignores Shift for symbols, which need it on some layouts', () => {
		const c = parseHotkey('?');
		expect(matchesHotkey(ev({ key: '?', shiftKey: true }), c)).toBe(true);
		expect(matchesHotkey(ev({ key: '?' }), c)).toBe(true);
		expect(matchesHotkey(ev({ key: 'c', shiftKey: true }), parseHotkey('c'))).toBe(false);
		expect(matchesHotkey(ev({ key: 'C', shiftKey: true }), parseHotkey('shift+c'))).toBe(true);
	});
	it('matches the physical key for Option combos on a Mac', () => {
		const c = parseHotkey('mod+alt+n', true);
		// Option+N is a dead key for the tilde.
		const e = ev({ key: 'Dead', code: 'KeyN', metaKey: true, altKey: true });
		expect(matchesHotkey(e, c, true)).toBe(true);
		expect(matchesHotkey(ev({ key: '˜', code: 'KeyM', metaKey: true, altKey: true }), c, true)).toBe(false);
		// Elsewhere, e.key counts.
		expect(matchesHotkey(ev({ key: 'Dead', code: 'KeyN', ctrlKey: true, altKey: true }), parseHotkey('mod+alt+n', false), false)).toBe(false);
		expect(matchesHotkey(ev({ key: '÷', code: 'Slash', altKey: true }), parseHotkey('alt+/'), true)).toBe(true);
	});
});

describe('isEditable', () => {
	it('knows where people type', () => {
		expect(isEditable(input() as unknown as EventTarget)).toBe(true);
		expect(isEditable(input('search') as unknown as EventTarget)).toBe(true);
		expect(isEditable({ tagName: 'TEXTAREA' } as unknown as EventTarget)).toBe(true);
		expect(isEditable({ tagName: 'SELECT' } as unknown as EventTarget)).toBe(true);
		expect(isEditable(div(true) as unknown as EventTarget)).toBe(true);
		expect(isEditable(input('checkbox') as unknown as EventTarget)).toBe(false);
		expect(isEditable(div() as unknown as EventTarget)).toBe(false);
		expect(isEditable(null)).toBe(false);
	});
});

describe('hotkey', () => {
	it('fires, prevents the default and stops', () => {
		const h = harness('c');
		expect(h.press({ key: 'c', target: div() })).toBe(true);
		expect(h.fired).toEqual(['c']);
		expect(h.press({ key: 'x', target: div() })).toBe(false);
		h.stop();
		expect(h.listening()).toBe(false);
	});
	it('leaves a plain key alone in fields', () => {
		const h = harness('c');
		h.press({ key: 'c', target: input() });
		h.press({ key: 'c', target: { tagName: 'TEXTAREA' } });
		h.press({ key: 'c', target: div(true) });
		expect(h.fired).toEqual([]);
		h.press({ key: 'c', target: input('checkbox') });
		expect(h.fired).toEqual(['c']);
	});
	it('fires in fields with mod, ctrl, meta or alt', () => {
		for (const combo of ['mod+k', 'ctrl+k', 'meta+k', 'alt+k']) {
			const c = parseHotkey(combo, false);
			const h = harness(combo, { apple: false });
			h.press({ key: 'k', ctrlKey: c.ctrl, metaKey: c.meta, altKey: c.alt, target: input() });
			expect(h.fired, combo).toEqual(['k']);
		}
	});
	it('takes whileTyping either way', () => {
		const on = harness('c', { whileTyping: true });
		on.press({ key: 'c', target: input() });
		expect(on.fired).toEqual(['c']);
		const off = harness('mod+k', { whileTyping: false, apple: false });
		off.press({ key: 'k', ctrlKey: true, target: input() });
		expect(off.fired).toEqual([]);
	});
	it('ignores composition, and repeats unless asked', () => {
		const h = harness('c');
		h.press({ key: 'c', isComposing: true, target: div() });
		h.press({ key: 'c', repeat: true, target: div() });
		expect(h.fired).toEqual([]);
		const r = harness('c', { repeat: true });
		r.press({ key: 'c', repeat: true, target: div() });
		expect(r.fired).toEqual(['c']);
	});
	it('can leave the default alone', () => {
		const h = harness('c', { preventDefault: false });
		expect(h.press({ key: 'c', target: div() })).toBe(false);
		expect(h.fired).toEqual(['c']);
	});
});
