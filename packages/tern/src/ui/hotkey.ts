// Global keyboard shortcuts that stay out of the way while the user types.
//
//	$effect(() => hotkey('mod+k', () => (open = true)));
//
// A combo is modifiers and a key joined by +: mod (⌘ on Apple devices,
// Ctrl elsewhere), ctrl, alt, shift and meta, then a key as e.key names it,
// such as k, /, ?, Escape or ArrowUp. Case doesn't matter.

export type HotkeyOptions = {
	/**
	 * Fire while focus is in a field (an input, textarea, select or
	 * contenteditable). By default a combo fires there only when it has mod,
	 * ctrl, meta or alt, so a single key such as c or / can be typed.
	 */
	whileTyping?: boolean;
	/** Fire again while the key is held down. */
	repeat?: boolean;
	/** Call preventDefault when it fires. */
	preventDefault?: boolean;
	/** Where to listen; the window by default. */
	target?: EventTarget;
	/** Treat mod as ⌘ (true) or Ctrl (false), instead of going by the device. */
	apple?: boolean;
};

/** A parsed combo. */
export type HotkeyCombo = {
	key: string;
	ctrl: boolean;
	alt: boolean;
	shift: boolean;
	meta: boolean;
};

const aliases: Record<string, string> = {
	esc: 'escape',
	space: ' ',
	spacebar: ' ',
	plus: '+',
	up: 'arrowup',
	down: 'arrowdown',
	left: 'arrowleft',
	right: 'arrowright',
	del: 'delete',
	return: 'enter'
};

/** Whether this is an Apple device, where mod is ⌘. */
export function isApple(): boolean {
	if (typeof navigator === 'undefined') return false;
	const nav = navigator as Navigator & { userAgentData?: { platform?: string } };
	return /mac|iphone|ipad|ipod/i.test(nav.userAgentData?.platform || nav.platform || nav.userAgent || '');
}

/** Parses a combo such as "mod+shift+k"; mod becomes meta on Apple devices and ctrl elsewhere. */
export function parseHotkey(combo: string, apple = isApple()): HotkeyCombo {
	// The last part is the key, which may itself be "+": "ctrl++".
	const raw = combo.trim();
	const plus = raw.endsWith('++') || raw === '+';
	if (!plus && raw.endsWith('+')) throw new Error(`hotkey: no key in "${combo}"`);
	const parts = (plus ? raw.slice(0, -1) : raw).split('+').filter(Boolean);
	const keyPart = plus ? '+' : (parts.pop() ?? '');
	const out: HotkeyCombo = { key: '', ctrl: false, alt: false, shift: false, meta: false };
	for (const p of parts.map((x) => x.trim().toLowerCase())) {
		if (p === 'mod') out[apple ? 'meta' : 'ctrl'] = true;
		else if (p === 'ctrl' || p === 'control') out.ctrl = true;
		else if (p === 'alt' || p === 'option' || p === 'opt') out.alt = true;
		else if (p === 'shift') out.shift = true;
		else if (p === 'meta' || p === 'cmd' || p === 'command' || p === 'super' || p === 'win') out.meta = true;
		else throw new Error(`hotkey: unknown modifier "${p}" in "${combo}"`);
	}
	if (!keyPart) throw new Error(`hotkey: no key in "${combo}"`);
	const k = keyPart === ' ' ? ' ' : keyPart.trim().toLowerCase();
	out.key = aliases[k] ?? k;
	return out;
}

// e.code for keys whose e.key Option changes on a Mac: letters, digits and punctuation.
const codes: Record<string, string> = {
	'/': 'Slash',
	'.': 'Period',
	',': 'Comma',
	';': 'Semicolon',
	"'": 'Quote',
	'[': 'BracketLeft',
	']': 'BracketRight',
	'\\': 'Backslash',
	'-': 'Minus',
	'=': 'Equal',
	'`': 'Backquote',
	' ': 'Space'
};
function codeOf(key: string): string | undefined {
	if (/^[a-z]$/.test(key)) return `Key${key.toUpperCase()}`;
	if (/^[0-9]$/.test(key)) return `Digit${key}`;
	return codes[key];
}

/** Whether a key event matches a parsed combo. */
export function matchesHotkey(e: Pick<KeyboardEvent, 'key' | 'code' | 'ctrlKey' | 'altKey' | 'shiftKey' | 'metaKey'>, c: HotkeyCombo, apple = isApple()): boolean {
	if (e.ctrlKey !== c.ctrl || e.altKey !== c.alt || e.metaKey !== c.meta) return false;
	const key = (e.key ?? '').toLowerCase();
	// A symbol such as ? or + needs Shift on some layouts and not on others,
	// so Shift only counts for letters and named keys, or when the combo says so.
	const symbol = c.key.length === 1 && !/[a-z0-9 ]/.test(c.key);
	if (c.shift ? !e.shiftKey : e.shiftKey && !symbol) return false;
	if (key === c.key) return true;
	// Option changes e.key on a Mac (Option+N is a dead key, Option+K is ˚),
	// so alt combos there match the physical key too.
	return c.alt && apple && !!e.code && e.code === codeOf(c.key);
}

/** Whether the event comes from somewhere the user types: a text input, textarea, select or contenteditable. */
export function isEditable(target: EventTarget | null): boolean {
	const el = target as HTMLElement | null;
	if (!el || typeof el !== 'object' || !('tagName' in el)) return false;
	if (el.isContentEditable) return true;
	const tag = el.tagName;
	if (tag === 'TEXTAREA' || tag === 'SELECT') return true;
	if (tag === 'INPUT') {
		const type = ((el as HTMLInputElement).type || 'text').toLowerCase();
		return !['checkbox', 'radio', 'button', 'submit', 'reset', 'range', 'color', 'file', 'image'].includes(type);
	}
	return false;
}

/**
 * Calls handler when the combo is pressed anywhere on the page, and returns
 * a function that stops listening, for $effect. Ignores events while an IME
 * composes text, held-down repeats, and (for combos without mod, ctrl, meta
 * or alt) keys typed into fields. Calls preventDefault when it fires.
 *
 * Browsers keep some combos for themselves, and a page never sees them:
 * Ctrl/⌘+N, ⌘T, ⌘W, Ctrl+Tab, ⌘Q and others. Pick ones they leave alone,
 * such as mod+alt+n, or a single key such as c.
 */
export function hotkey(combo: string, handler: (e: KeyboardEvent) => void, options: HotkeyOptions = {}): () => void {
	const target = options.target ?? (typeof window === 'undefined' ? undefined : window);
	if (!target) return () => {};
	const apple = options.apple ?? isApple();
	const c = parseHotkey(combo, apple);
	const typingOk = options.whileTyping ?? (c.ctrl || c.meta || c.alt);
	const listener = (ev: Event) => {
		const e = ev as KeyboardEvent;
		if (e.isComposing || e.keyCode === 229) return;
		if (e.repeat && !options.repeat) return;
		if (!matchesHotkey(e, c, apple)) return;
		if (!typingOk && isEditable(e.composedPath?.()[0] ?? e.target)) return;
		if (options.preventDefault ?? true) e.preventDefault();
		handler(e);
	};
	target.addEventListener('keydown', listener);
	return () => target.removeEventListener('keydown', listener);
}
