// Experimental: Tern Native, which runs Svelte 5 components as native views.
// The protocol below may change between releases.
//
// A Svelte custom renderer (svelte/renderer) whose nodes are plain objects.
// It keeps no tree for anyone to read: every change Svelte makes is
// recorded as an operation, and the native host drains them after each
// flush and replays them on its own tree, which it lays out with CSS and
// turns into native views.
//
// Operations, each a kind and its arguments. drain returns them flat, one
// after the other: [0, 5, "div", 4, 1, 5, 0] is a create and an insert.
// Each kind has a fixed number of arguments (OP_ARGS), so the host can
// read them without an array per operation, which a long list would make
// tens of thousands of.
//   [0, id, tag]            create element
//   [1, id, text]           create text
//   [2, id]                 create comment
//   [3, id]                 create fragment
//   [4, parent, id, anchor] insert (anchor 0: append); a fragment moves its children
//   [5, id]                 remove
//   [6, id, text]           set text
//   [7, id, name, value]    set attribute
//   [8, id, name]           remove attribute
//   [9, id, type]           listen
//   [10, id, type]          stop listening
//   [11, screen, root, url] open a screen, with root (an element) as its body
//   [12, screen]            close a screen
//   [13, screen, url]       a screen shows another URL
//   [14, id]                focus an element: a text field gets the keyboard, any element accessibility focus
//   [15, 0, url]            open a URL in the system's browser
//   [16, 0, tabs]           show a tab bar: tabs is JSON, [{path, title, icon}]
//   [17, screen, tab]       the next screen opens in tab's stack (before 11)
//   [18, tab]               show a tab
//   [19, 0, what]           haptic feedback: light, medium, heavy, selection,
//                           success, warning, error, or vibrate:200,100,200
//   [20, id]                the refresh that fired on id is done (its spinner stops)
//   [21, id, api, args]     ask the host for something only it can do: a
//                           position, the clipboard, the share sheet, a
//                           picked file (args is JSON; webapis.ts)
//   [22, id, spec]          scroll: spec is JSON, {k: "to"|"by", x, y,
//                           smooth} for an element's own scroll view (id
//                           0: the page), {k: "into", block, inline,
//                           smooth} to scroll an element into view
//   [23, id, start, end]    select a text field's text from start to end
//                           (UTF-16 offsets; end -1: to its end)
//   [24, id, kind, spec]    an element's transition or animation (motion.ts):
//                           kind "in", "out" or "flip"; spec is JSON the
//                           first time, then "#n", the nth spec sent ("":
//                           none)
//   [25, stack, style]      present a stack over the one shown: style is
//                           "sheet" or "fullscreen"; its screens have stack
//                           as their tab (17)
//   [26, stack]             dismiss a presented stack, whose screens closed
//   [27, id, target, data]  iframe id's contentWindow.postMessage: data is
//                           JSON, {data, origin}; target "*" or the origin
//                           the page must have (frames.ts)
//   [28, id]                blur an element: a text field gives up the keyboard
//
// The default export is the renderer itself, so this module can be given to
// Svelte's compilerOptions.experimental.customRenderer (see rendererPath in
// @ternkit/tern/native/build).
import { createRenderer } from 'svelte/renderer';
import { flipSpec, specRef, transitionSpec } from './motion.js';

/** The kind of a node, as Svelte's renderer API names it. */
export type NativeNodeType = 'fragment' | 'element' | 'text' | 'comment';

/** An event handler as Svelte attaches it. */
export type NativeHandler = (this: NativeNode, event: NativeEvent) => void;

/** The event a handler receives: the event's detail plus the DOM's basics. Experimental. */
export interface NativeEvent {
	type: string;
	target: NativeNode;
	currentTarget: NativeNode;
	defaultPrevented: boolean;
	preventDefault(): void;
	stopPropagation(): void;
	/**
	 * Extends the event until promise settles, as ExtendableEvent does: a
	 * refresh's spinner stops then. Handlers may also return the promise.
	 */
	waitUntil(promise: PromiseLike<unknown>): void;
	[detail: string]: unknown;
}

/** One recorded operation; see the list at the top of this module. */
export type NativeOp = (string | number)[];

/** How many arguments each kind of operation has, by kind. */
export const OP_ARGS = [2, 2, 1, 1, 3, 1, 2, 3, 2, 2, 2, 3, 1, 2, 1, 2, 2, 2, 1, 2, 1, 3, 2, 3, 3, 2, 1, 3, 1];

let ops: (string | number)[] = [];

/** Fields made since the last drain, whose first value it keeps. */
const fresh: NativeNode[] = [];

/** Every live element by id, so the host can address them in events. */
export const nodes = new Map<number, NativeNode>();

/** Returns the operations recorded since the last call, flat, and forgets them. */
export function drain(): (string | number)[] {
	// A field's first value is the one it was rendered with, in the flush
	// that made it: what a later render or the user sets isn't (reset).
	for (const f of fresh) f.defaultValue ??= f.value ?? '';
	fresh.length = 0;
	const out = ops;
	ops = [];
	return out;
}

/** Records an operation that isn't Svelte's, such as opening a screen. Experimental. */
export function record(op: NativeOp): void {
	for (const v of op) ops.push(v);
}

let ids = 0;

/** The attributes of nodes that aren't elements: none. */
const noAttrs: Record<string, unknown> = Object.freeze({});

/** An element's style object: properties set on it are kept, not applied. */
export type NativeStyle = Record<string, unknown> & { setProperty(k: string, v: string): void; removeProperty(k: string): void };

const styleProto = {
	setProperty(this: Record<string, unknown>, k: string, v: string) {
		this[k] = v;
	},
	removeProperty(this: Record<string, unknown>, k: string) {
		delete this[k];
	}
};

// A boolean attribute's value as Svelte passes it: true/false for checked,
// or a string as in markup ('' means present).
function truthy(v: unknown): boolean {
	return v != null && v !== false && v !== 'false';
}

/**
 * A node of the native tree. Experimental.
 *
 * value and checked mirror the attributes of the same name, and dispatch
 * updates them from the event's detail, so handlers can read
 * `event.target.value` and `event.target.checked` as in the DOM. Elements
 * also have the parts of the DOM's API that components commonly use:
 * attributes, closest, querySelector, focus, and event listeners.
 */
export class NativeNode {
	/** The tag of an element, lower case; undefined for other nodes. */
	tag: string | undefined;
	id: number;
	parent: NativeNode | null = null;
	first: NativeNode | null = null;
	last: NativeNode | null = null;
	prev: NativeNode | null = null;
	next: NativeNode | null = null;
	/** The attributes of an element; other nodes share an empty, frozen object. */
	attrs: Record<string, unknown>;
	// The fields below are on few nodes: they are declared, with their
	// defaults on the prototype (after the class), so that a node gets
	// its own only when one is set. An app keeps thousands of nodes.
	/** Svelte's handlers, one per event type; null until it has one. */
	declare listeners: Record<string, NativeHandler> | null;
	/** Handlers added with addEventListener, as use: actions do. */
	declare extra: Record<string, ((event: NativeEvent) => void)[]> | null;
	/** The text of a text node or the data of a comment. */
	declare text: string;
	declare value: string;
	declare checked: boolean;
	/** setCustomValidity's message. */
	declare customError: string;
	/** A blocked submit found the control invalid: :user-invalid matches until it's valid. */
	declare userInvalid: boolean;
	/** A form's value as it was first rendered, for reset(). */
	declare defaultValue: string | undefined;
	/** A dialog's return value, which close() sets. */
	declare returnValue: string;
	/** A file input's files, once the user picked some (a FileList). */
	declare files: unknown[] | null;
	/** @internal The style object, made when first asked for. */
	declare _style: NativeStyle | null;
	/** @internal Removed: the host forgot it and its subtree (see forget). */
	declare gone: boolean;
	/** @internal The specs of its transitions sent to Go, by kind (motion.ts). */
	declare motion: Record<string, string> | null;
	/** @internal What bind:clientWidth and the like set (compat.ts's tern-measure), and the observer that measures. */
	declare measure: Record<string, (v: unknown) => void> | null;
	declare measuring: { disconnect(): void } | null;
	/** What CSS would set: kept, not applied (native views follow the stylesheet). */
	get style(): NativeStyle {
		return (this._style ??= Object.create(styleProto) as NativeStyle);
	}

	/** What kind of node this is. */
	kind: NativeNodeType;

	constructor(kind: NativeNodeType, tag?: string) {
		this.kind = kind;
		this.tag = tag;
		this.id = ++ids;
		// Most nodes are text and anchors: objects for each would add up.
		this.attrs = kind === 'element' ? {} : noAttrs;
	}

	/**
	 * An <iframe>'s window, which the app posts messages to (frames.ts);
	 * null for other elements and an iframe that isn't connected.
	 */
	get contentWindow(): unknown {
		return this.tag === 'iframe' && this.isConnected ? (frameWindow?.(this) ?? null) : null;
	}

	/** An iframe's document: null, as for a page of another origin. */
	get contentDocument(): null {
		return null;
	}

	get tagName(): string {
		return (this.tag ?? '').toUpperCase();
	}
	get nodeName(): string {
		return this.kind === 'element' ? this.tagName : this.kind === 'text' ? '#text' : '#' + this.kind;
	}
	get nodeType(): number {
		return this.kind === 'element' ? 1 : this.kind === 'text' ? 3 : this.kind === 'comment' ? 8 : 11;
	}
	get parentNode(): NativeNode | null {
		return this.parent;
	}
	get parentElement(): NativeNode | null {
		return this.parent?.kind === 'element' ? this.parent : null;
	}
	get firstChild(): NativeNode | null {
		return this.first;
	}
	get nextSibling(): NativeNode | null {
		return this.next;
	}
	get children(): NativeNode[] {
		const out: NativeNode[] = [];
		for (let c = this.first; c; c = c.next) if (c.kind === 'element') out.push(c);
		return out;
	}
	get textContent(): string {
		if (this.kind === 'text') return this.text;
		let s = '';
		for (let c = this.first; c; c = c.next) if (c.kind !== 'comment') s += c.textContent;
		return s;
	}
	/** The name attribute, as on a form control. */
	get name(): string {
		return String(this.attrs.name ?? '');
	}
	/** The type attribute of a control, with the DOM's defaults. */
	get type(): string {
		return String(this.attrs.type ?? (this.tag === 'button' ? 'submit' : this.tag === 'input' ? 'text' : ''));
	}
	get disabled(): boolean {
		return truthy(this.attrs.disabled);
	}
	/** The form a control belongs to: the one its form attribute names, else its closest. */
	get form(): NativeNode | null {
		return formOwner(this);
	}
	/** A form's controls, in tree order: its own and those that name it with a form attribute. */
	get elements(): NativeNode[] {
		return this.tag === 'form' ? formControls(this, 'input, textarea, select, button, fieldset, output, object') : [];
	}
	get isConnected(): boolean {
		let n: NativeNode | null = this;
		while (n.parent) n = n.parent;
		return screens.has(n);
	}

	getAttribute(k: string): string | null {
		return k in this.attrs && this.attrs[k] !== false && this.attrs[k] != null ? String(this.attrs[k]) : null;
	}
	hasAttribute(k: string): boolean {
		return this.getAttribute(k) !== null;
	}
	setAttribute(k: string, v: unknown): void {
		setAttr(this, k, v);
	}
	removeAttribute(k: string): void {
		removeAttr(this, k);
	}
	toggleAttribute(k: string, force?: boolean): boolean {
		const on = force ?? !this.hasAttribute(k);
		if (on) setAttr(this, k, '');
		else removeAttr(this, k);
		return on;
	}

	matches(selector: string): boolean {
		return this.kind === 'element' && matches(this, selector);
	}
	closest(selector: string): NativeNode | null {
		for (let n: NativeNode | null = this; n; n = n.parent) {
			if (n.kind === 'element' && matches(n, selector)) return n;
		}
		return null;
	}
	querySelectorAll(selector: string): NativeNode[] {
		const out: NativeNode[] = [];
		const walk = (n: NativeNode) => {
			for (let c = n.first; c; c = c.next) {
				if (c.kind === 'element' && matches(c, selector)) out.push(c);
				walk(c);
			}
		};
		walk(this);
		return out;
	}
	querySelector(selector: string): NativeNode | null {
		return this.querySelectorAll(selector)[0] ?? null;
	}
	contains(other: NativeNode | null): boolean {
		for (let n = other; n; n = n.parent) if (n === this) return true;
		return false;
	}

	/** Shows the keyboard for a text field, and moves VoiceOver's or TalkBack's focus to the element. */
	focus(): void {
		// Only an element of the app's: document.body (web.ts) takes no focus.
		if (this.kind === 'element' && nodes.get(this.id) === this) {
			blurred.delete(this);
			focused = this;
			ops.push(14, this.id);
		}
	}
	/**
	 * Takes focus away, as in a browser: a text field gives up the
	 * keyboard, and blur and focusout fire. document.activeElement is
	 * then document.body.
	 */
	blur(): void {
		if (focused !== this) return;
		focused = null;
		// The host's blur and focusout for it, once the field let the
		// keyboard go, were heard here already.
		blurred.add(this);
		ops.push(28, this.id);
		fire(this, 'blur');
		fire(this, 'focusout');
	}
	click(): void {
		dispatch(this.id, 'click');
	}
	// Scrolling: Go scrolls the element's scroll view (or the page, for
	// the document's elements) after the next layout.
	/** Scrolls the element's scroll views and the page so that it shows. */
	scrollIntoView(options?: boolean | { block?: string; inline?: string; behavior?: string }): void {
		const o = typeof options === 'object' && options ? options : {};
		const block = o.block ?? (options === false ? 'end' : 'start');
		scrollOp(this.id, { k: 'into', block, inline: o.inline ?? 'nearest', smooth: o.behavior === 'smooth' });
	}
	scrollTo(x?: number | ScrollToOptions, y?: number): void {
		scrollOp(this.kind === 'element' && this.tag !== 'html' ? this.id : 0, scrollSpec('to', x, y));
	}
	scrollBy(x?: number | ScrollToOptions, y?: number): void {
		scrollOp(this.kind === 'element' && this.tag !== 'html' ? this.id : 0, scrollSpec('by', x, y));
	}
	get scrollTop(): number {
		return measure(this)?.st ?? 0;
	}
	set scrollTop(v: number) {
		this.scrollTo({ top: Number(v) || 0 });
	}
	get scrollLeft(): number {
		return measure(this)?.sl ?? 0;
	}
	set scrollLeft(v: number) {
		this.scrollTo({ left: Number(v) || 0 });
	}
	get scrollHeight(): number {
		return measure(this)?.sh ?? 0;
	}
	get scrollWidth(): number {
		return measure(this)?.sw ?? 0;
	}
	get clientHeight(): number {
		return measure(this)?.ch ?? 0;
	}
	get clientWidth(): number {
		return measure(this)?.cw ?? 0;
	}
	get offsetHeight(): number {
		return measure(this)?.h ?? 0;
	}
	get offsetWidth(): number {
		return measure(this)?.w ?? 0;
	}
	/** From the top of the scroll view (or the page) the element is in. */
	get offsetTop(): number {
		return measure(this)?.ot ?? 0;
	}
	get offsetLeft(): number {
		return measure(this)?.ol ?? 0;
	}
	/** The element's scroll view or the page, as far as offsetTop goes; null when it isn't laid out. */
	get offsetParent(): NativeNode | null {
		return measure(this) ? (this.parent ?? null) : null;
	}
	getBoundingClientRect() {
		const m = measure(this);
		const x = m?.x ?? 0,
			y = m?.y ?? 0,
			width = m?.w ?? 0,
			height = m?.h ?? 0;
		return { x, y, top: y, left: x, right: x + width, bottom: y + height, width, height, toJSON: () => ({ x, y, width, height }) };
	}
	/** Selects the field's text from start to end (the host shows it while the field has focus). */
	setSelectionRange(start: number, end: number): void {
		const s = Math.max(0, Math.trunc(Number(start) || 0));
		const e = end == null ? s : Math.max(s, Math.trunc(Number(end) || 0));
		this.selection = [s, e];
		record([23, this.id, s, e]);
	}
	/** Focuses the field and selects all its text. */
	select(): void {
		this.focus();
		this.selection = [0, String(this.value ?? '').length];
		record([23, this.id, 0, -1]);
	}
	get selectionStart(): number {
		return this.userSelection()?.[0] ?? this.selection?.[0] ?? String(this.value ?? '').length;
	}
	get selectionEnd(): number {
		return this.userSelection()?.[1] ?? this.selection?.[1] ?? String(this.value ?? '').length;
	}
	/** The selection script set last. */
	private selection?: [number, number];
	/** The field's selection as Go knows it (the user's, or script's), clamped to the value; null when it knows none. */
	private userSelection(): [number, number] | null {
		const h = (globalThis as { __tern_host?: (...a: unknown[]) => unknown }).__tern_host;
		if (typeof h !== 'function' || this.kind !== 'element') return null;
		let s: unknown;
		try {
			s = h('selection', this.id);
		} catch {
			return null;
		}
		const m = /^(\d+) (\d+)$/.exec(String(s ?? ''));
		if (!m) return null;
		const n = String(this.value ?? '').length;
		return [Math.min(Number(m[1]), n), Math.min(Number(m[2]), n)];
	}

	// A select's options. A <select multiple>'s value attribute is the
	// selected values (an array: bind:value sets it, the host's change
	// event sends it as JSON); its value property is the first, as in the
	// DOM. Otherwise an option is selected by its selected attribute.
	/** A select's options, in order (through optgroups). */
	get options(): NativeNode[] {
		return this.tag === 'select' ? this.querySelectorAll('option') : [];
	}
	/** A select's selected options; each option's value is set from its text when it has no value attribute. */
	get selectedOptions(): NativeNode[] {
		const opts = this.options;
		for (const o of opts) o.value = optionValue(o);
		if (this.tag !== 'select') return [];
		if (truthy(this.attrs.multiple)) {
			const vals = multiValues(this.attrs.value);
			if (vals) return opts.filter((o) => vals.includes(o.value));
			return opts.filter((o) => truthy(o.attrs.selected));
		}
		const i = this.selectedIndex;
		return i >= 0 ? [opts[i]!] : [];
	}
	/** The first selected option's index, -1 for none. */
	get selectedIndex(): number {
		const opts = this.options;
		if (opts.length === 0) return -1;
		if (truthy(this.attrs.multiple)) {
			const vals = multiValues(this.attrs.value);
			return vals ? opts.findIndex((o) => vals.includes(optionValue(o))) : opts.findIndex((o) => truthy(o.attrs.selected));
		}
		if ('value' in this.attrs) {
			const i = opts.findIndex((o) => optionValue(o) === String(this.attrs.value ?? ''));
			if (i >= 0) return i;
		}
		let last = -1;
		opts.forEach((o, i) => {
			if (truthy(o.attrs.selected)) last = i;
		});
		return last < 0 ? 0 : last;
	}
	set selectedIndex(i: number) {
		const o = this.options[i];
		setAttr(this, 'value', truthy(this.attrs.multiple) ? (o ? [optionValue(o)] : []) : o ? optionValue(o) : '');
	}

	// Constraint validation, as in a browser: a custom error, required,
	// minlength and maxlength, pattern, type email and url, and min and
	// max of a number. Submitting a form checks it (submit); the native
	// controls show no browser bubbles, but the first invalid field gets
	// the keyboard and :user-invalid matches the invalid ones.
	setCustomValidity(message: string): void {
		this.customError = String(message ?? '');
	}
	get validationMessage(): string {
		const v = this.validity;
		if (v.valid) return '';
		if (v.customError) return this.customError;
		if (v.valueMissing) return this.type === 'checkbox' ? 'Please check this box.' : this.type === 'radio' ? 'Please select one of these options.' : 'Please fill out this field.';
		if (v.typeMismatch) return this.type === 'email' ? 'Please enter an email address.' : 'Please enter a URL.';
		if (v.tooShort) return `Please use at least ${this.attrs.minlength} characters.`;
		if (v.tooLong) return `Please use no more than ${this.attrs.maxlength} characters.`;
		if (v.rangeUnderflow) return `Value must be ${this.attrs.min} or more.`;
		if (v.rangeOverflow) return `Value must be ${this.attrs.max} or less.`;
		return 'Please match the requested format.';
	}
	get validity(): NativeValidity {
		const v: NativeValidity = {
			valid: true,
			customError: !!this.customError,
			valueMissing: false,
			typeMismatch: false,
			patternMismatch: false,
			tooShort: false,
			tooLong: false,
			rangeUnderflow: false,
			rangeOverflow: false,
		};
		if (this.willValidate) {
			const t = this.type;
			const value = this.value;
			if (truthy(this.attrs.required)) {
				if (t === 'checkbox') v.valueMissing = !this.checked;
				else if (t === 'radio') v.valueMissing = !radioGroup(this).some((r) => r.checked);
				else v.valueMissing = value === '';
			}
			if (value !== '' && t !== 'checkbox' && t !== 'radio' && this.tag !== 'select') {
				if (t === 'email') v.typeMismatch = !value.split(truthy(this.attrs.multiple) ? ',' : '\u0000').every((e) => emailRe.test(e.trim()));
				else if (t === 'url') v.typeMismatch = !urlRe.test(value);
				const len = [...value].length;
				const min = intAttr(this.attrs.minlength);
				const max = intAttr(this.attrs.maxlength);
				v.tooShort = min !== null && len < min;
				v.tooLong = max !== null && len > max;
				const pattern = this.attrs.pattern;
				if (pattern != null && pattern !== false && this.tag === 'input') {
					try {
						v.patternMismatch = !new RegExp(`^(?:${String(pattern)})$`, 'u').test(value);
					} catch {
						// An invalid pattern is ignored, as in a browser.
					}
				}
				if (t === 'number' || t === 'range') {
					const n = Number(value);
					const lo = numAttr(this.attrs.min);
					const hi = numAttr(this.attrs.max);
					v.rangeUnderflow = lo !== null && n < lo;
					v.rangeOverflow = hi !== null && n > hi;
				}
			}
		}
		v.valid = !(v.customError || v.valueMissing || v.typeMismatch || v.patternMismatch || v.tooShort || v.tooLong || v.rangeUnderflow || v.rangeOverflow);
		return v;
	}
	/** Whether the control is checked: not disabled, read-only, hidden or a button. */
	get willValidate(): boolean {
		if (this.tag !== 'input' && this.tag !== 'textarea' && this.tag !== 'select') return false;
		if (this.disabled || this.closest('fieldset[disabled]')) return false;
		if (this.tag === 'select') return true;
		if (truthy(this.attrs.readonly)) return false;
		const t = this.type;
		return t !== 'hidden' && t !== 'submit' && t !== 'reset' && t !== 'button' && t !== 'image';
	}
	checkValidity(): boolean {
		if (this.tag === 'form') {
			let ok = true;
			for (const f of formControls(this, 'input, textarea, select')) if (!f.checkValidity()) ok = false;
			return ok;
		}
		if (!this.willValidate || this.validity.valid) return true;
		fire(this, 'invalid');
		return false;
	}
	/** checkValidity, and marks what's invalid for :user-invalid; the first invalid field gets the keyboard. */
	reportValidity(): boolean {
		const fields = this.tag === 'form' ? formControls(this, 'input, textarea, select') : [this];
		let first: NativeNode | null = null;
		for (const f of fields) {
			if (!f.willValidate || f.validity.valid) continue;
			const e = fire(f, 'invalid');
			markInvalid(f, true);
			if (!first && !e.defaultPrevented) first = f;
		}
		if (first) first.focus();
		return fields.every((f) => !f.willValidate || f.validity.valid);
	}
	/** A form's reset: its fields get their first values back. */
	/** A form's requestSubmit: the submit event, then the default action. */
	requestSubmit(submitter?: NativeNode | null): void {
		submit(this, submitter ?? null);
	}

	reset(): void {
		for (const f of formControls(this, 'input, textarea, select')) {
			const t = f.type;
			if (t === 'checkbox' || t === 'radio') continue;
			if (t === 'hidden' || t === 'submit' || t === 'button') continue;
			setAttr(f, 'value', f.defaultValue ?? '');
		}
	}

	addEventListener(type: string, fn: (event: NativeEvent) => void): void {
		const was = listening(this, type);
		this.extra ??= {};
		(this.extra[type] ??= []).push(fn);
		// The host learns what the element listens to: a use: action's
		// pointermove makes a drag, its click a tap target.
		if (!was && this.kind === 'element') ops.push(9, this.id, type);
	}
	removeEventListener(type: string, fn: (event: NativeEvent) => void): void {
		const list = this.extra?.[type];
		if (!list) return;
		const i = list.indexOf(fn);
		if (i >= 0) list.splice(i, 1);
		if (i >= 0 && !listening(this, type) && this.kind === 'element') ops.push(10, this.id, type);
	}
	// The Popover API. An open popover has the attribute tern-popover-open,
	// which the native layout's :popover-open matches; Go shows it in the
	// screen's top layer (mobile's layers.go).
	showPopover(): void {
		if (this.kind !== 'element' || this.attrs['tern-popover-open'] != null) return;
		setAttr(this, 'tern-popover-open', '');
		fire(this, 'toggle', { oldState: 'closed', newState: 'open' });
	}
	hidePopover(): void {
		if (this.attrs['tern-popover-open'] == null) return;
		removeAttr(this, 'tern-popover-open');
		fire(this, 'toggle', { oldState: 'open', newState: 'closed' });
	}
	togglePopover(force?: boolean): boolean {
		const open = force ?? this.attrs['tern-popover-open'] == null;
		if (open) this.showPopover();
		else this.hidePopover();
		return open;
	}

	// <dialog>. showModal also sets tern-modal, which :modal matches: Go
	// presents a modal dialog natively, as a sheet or an alert.
	get open(): boolean {
		return this.attrs.open != null && this.attrs.open !== false;
	}
	set open(v: boolean) {
		if (v) setAttr(this, 'open', '');
		else if ('open' in this.attrs) removeAttr(this, 'open');
	}
	show(): void {
		if (!this.open) setAttr(this, 'open', '');
	}
	showModal(): void {
		if (!this.open) setAttr(this, 'open', '');
		if (this.attrs['tern-modal'] == null) setAttr(this, 'tern-modal', '');
		// As in a browser, what has autofocus gets focus.
		this.querySelector('[autofocus]')?.focus();
	}
	close(returnValue?: string): void {
		if (!this.open) return;
		if (returnValue !== undefined) this.returnValue = String(returnValue);
		removeAttr(this, 'open');
		if (this.attrs['tern-modal'] != null) removeAttr(this, 'tern-modal');
		fire(this, 'close');
	}
	/** Asks the dialog to close, as Escape does: cancel, which may be prevented, then close. */
	requestClose(returnValue?: string): void {
		if (!this.open) return;
		if (!fire(this, 'cancel').defaultPrevented) this.close(returnValue);
	}

	/**
	 * Floats the element next to anchor, an element or a point on the
	 * screen, as @ternkit/tern/ui's float() does in a browser: Go places
	 * it in the top layer (tern-anchor). null stops. Experimental.
	 */
	anchorTo(anchor: NativeNode | { x: number; y: number } | null, o: { side?: string; align?: string; offset?: number; matchWidth?: boolean } = {}): void {
		if (!anchor) {
			if (this.attrs['tern-anchor'] != null) removeAttr(this, 'tern-anchor');
			return;
		}
		const at = anchor instanceof NativeNode ? String(anchor.id) : `@${Math.round(anchor.x)},${Math.round(anchor.y)}`;
		const v = `${at} ${o.side ?? 'bottom'} ${o.align ?? 'start'} ${o.offset ?? 6} ${o.matchWidth ? 1 : 0}`;
		if (this.attrs['tern-anchor'] !== v) setAttr(this, 'tern-anchor', v);
	}

	/** The class attribute as a token list. */
	get classList(): ClassList {
		return classList(this);
	}
	get className(): string {
		return String(this.attrs.class ?? '');
	}
	set className(v: string) {
		setAttr(this, 'class', v);
	}
	/** The data-* attributes, by their camel-case names. */
	get dataset(): Record<string, string | undefined> {
		return dataset(this);
	}
	get hidden(): boolean {
		return this.hasAttribute('hidden');
	}
	set hidden(v: boolean) {
		setProp(this, 'hidden', !!v);
	}
	get inert(): boolean {
		return this.hasAttribute('inert');
	}
	set inert(v: boolean) {
		setProp(this, 'inert', !!v);
	}
	get lang(): string {
		return String(this.attrs.lang ?? '');
	}
	set lang(v: string) {
		setAttr(this, 'lang', v);
	}
	/** An <img>'s picture's size in pixels, once it loaded; 0 before. */
	naturalWidth = 0;
	naturalHeight = 0;
	/**
	 * The src attribute, as img.src = … sets it (a URL, or the data: URL
	 * of URL.createObjectURL). Unlike a browser's, it reads the attribute
	 * as written, not resolved against the page's URL.
	 */
	get src(): string {
		return String(this.attrs.src ?? '');
	}
	set src(v: string) {
		if (String(v) !== this.src) this.naturalWidth = this.naturalHeight = 0;
		setAttr(this, 'src', String(v));
	}
	get alt(): string {
		return String(this.attrs.alt ?? '');
	}
	set alt(v: string) {
		setAttr(this, 'alt', String(v));
	}
	/** The dir attribute: rtl lays the element out right to left (document.documentElement.dir: every screen). */
	get dir(): string {
		const v = String(this.attrs.dir ?? '').toLowerCase();
		return v === 'rtl' || v === 'ltr' || v === 'auto' ? v : '';
	}
	set dir(v: string) {
		setAttr(this, 'dir', v);
	}
	append(...kids: (NativeNode | string)[]): void {
		for (const k of kids) insertNode(this, typeof k === 'string' ? textNode(k) : k, null);
	}
	appendChild(k: NativeNode): NativeNode {
		insertNode(this, k, null);
		return k;
	}
	remove(): void {
		if (this.parent) removeNode(this);
	}

	/** Pointer capture is the host's: a drag's events go to the element it started on. */
	setPointerCapture(_id?: number): void {}
	releasePointerCapture(_id?: number): void {}
	hasPointerCapture(_id?: number): boolean {
		return false;
	}
	dispatchEvent(event: { type: string } & Record<string, unknown>): boolean {
		return !fire(this, event.type, event).defaultPrevented;
	}
}

/** An element's classList. */
export interface ClassList {
	readonly length: number;
	add(...tokens: string[]): void;
	remove(...tokens: string[]): void;
	toggle(token: string, force?: boolean): boolean;
	contains(token: string): boolean;
	replace(token: string, by: string): boolean;
	toString(): string;
}

function classList(e: NativeNode): ClassList {
	const get = () => String(e.attrs.class ?? '').split(/\s+/).filter(Boolean);
	const put = (list: string[]) => setAttr(e, 'class', list.join(' '));
	return {
		get length() {
			return get().length;
		},
		add(...tokens) {
			const list = get();
			const more = tokens.filter((t) => !list.includes(t));
			if (more.length) put([...list, ...more]);
		},
		remove(...tokens) {
			const list = get();
			if (tokens.some((t) => list.includes(t))) put(list.filter((t) => !tokens.includes(t)));
		},
		toggle(token, force) {
			const has = get().includes(token);
			const on = force ?? !has;
			if (on && !has) this.add(token);
			else if (!on && has) this.remove(token);
			return on;
		},
		contains: (token) => get().includes(token),
		replace(token, by) {
			const list = get();
			const i = list.indexOf(token);
			if (i < 0) return false;
			list[i] = by;
			put(list);
			return true;
		},
		toString: () => String(e.attrs.class ?? ''),
	};
}

const kebab = (k: string) => 'data-' + k.replace(/[A-Z]/g, (c) => '-' + c.toLowerCase());

function dataset(e: NativeNode): Record<string, string | undefined> {
	return new Proxy({} as Record<string, string | undefined>, {
		get: (_t, k) => (typeof k === 'string' ? (e.getAttribute(kebab(k)) ?? undefined) : undefined),
		set: (_t, k, v) => {
			if (typeof k === 'string') setAttr(e, kebab(k), String(v));
			return true;
		},
		deleteProperty: (_t, k) => {
			if (typeof k === 'string' && kebab(k) in e.attrs) removeAttr(e, kebab(k));
			return true;
		},
		has: (_t, k) => typeof k === 'string' && e.hasAttribute(kebab(k)),
		ownKeys: () =>
			Object.keys(e.attrs)
				.filter((a) => a.startsWith('data-'))
				.map((a) => a.slice(5).replace(/-([a-z])/g, (_m, c: string) => c.toUpperCase())),
		getOwnPropertyDescriptor: (_t, k) => (typeof k === 'string' && e.hasAttribute(kebab(k)) ? { value: e.getAttribute(kebab(k)), enumerable: true, configurable: true } : undefined),
	});
}

Object.assign(NativeNode.prototype, {
	listeners: null,
	extra: null,
	text: '',
	value: '',
	checked: false,
	customError: '',
	userInvalid: false,
	defaultValue: undefined,
	returnValue: '',
	files: null,
	_style: null,
	gone: false,
	motion: null,
	measure: null,
	measuring: null,
});

// listening reports whether n has a handler for type, Svelte's or added.
function listening(n: NativeNode, type: string): boolean {
	return !!n.listeners?.[type] || (n.extra?.[type]?.length ?? 0) > 0;
}

/** The element that has the keyboard, as far as the app knows. */
let focused: NativeNode | null = null;

/** Elements blur() took focus from, until the host says the same. */
const blurred = new WeakSet<NativeNode>();

/** The roots of the open screens: a node under one of them is on screen. */
const screens = new Set<NativeNode>();

/** Marks root as a screen's root (Experimental; the router calls it). */
export function screenRoot(root: NativeNode, open: boolean): void {
	if (open) screens.add(root);
	else screens.delete(root);
}

/** An option's value: its value attribute, else its text. */
function optionValue(o: NativeNode): string {
	return 'value' in o.attrs && o.attrs.value != null ? String(o.attrs.value) : o.textContent.replace(/\s+/g, ' ').trim();
}

/** A multiple select's values from its value attribute: an array, or JSON of one (the host's change); null when it has none. */
function multiValues(v: unknown): string[] | null {
	if (Array.isArray(v)) return v.map(String);
	if (typeof v === 'string' && v.trimStart().startsWith('[')) {
		try {
			const a = JSON.parse(v) as unknown;
			if (Array.isArray(a)) return a.map(String);
		} catch {
			// not a list
		}
	}
	return null;
}

function setAttr(e: NativeNode, k: string, v: unknown): void {
	if (k === 'value' && e.tag === 'select' && Array.isArray(v)) {
		// <select multiple>'s values (bind:value): JSON for Go.
		const vals = v.map(String);
		e.attrs[k] = vals;
		e.value = vals[0] ?? '';
		ops.push(7, e.id, k, JSON.stringify(vals));
		return;
	}
	e.attrs[k] = v;
	if (k === 'value') {
		e.value = v == null ? '' : String(v);
	} else if (k === 'checked') e.checked = truthy(v);
	ops.push(7, e.id, k, v == null ? '' : String(v));
}

// Boolean attributes: Svelte sets these as properties in a browser
// (button.disabled = false removes the attribute), and passes the
// renderer the boolean. As an attribute, false would be present, so
// [disabled] and [hidden] would match. (checked keeps its value: Go and
// the checked property read it as a boolean.)
const booleanAttrs = new Set(['disabled', 'hidden', 'readonly', 'required', 'multiple', 'open', 'autofocus', 'novalidate', 'inert']);

// The attributes compat.ts makes of transition:, in:, out: and animate:,
// [fn, params]: their specs go to Go (op 24), not the attributes.
const motionAttrs: Record<string, ('in' | 'out' | 'flip')[]> = {
	'tern-transition': ['in', 'out'],
	'tern-in': ['in'],
	'tern-out': ['out'],
	'tern-animate': ['flip']
};

function setMotion(e: NativeNode, kinds: ('in' | 'out' | 'flip')[], v: unknown): void {
	const [fn, params] = Array.isArray(v) ? v : [];
	for (const kind of kinds) {
		let spec: string | null = null;
		if (typeof fn === 'function') {
			spec = kind === 'flip' ? flipSpec(e, fn, params) : transitionSpec(e, fn, params, kind);
		}
		const ref = spec == null ? '' : specRef(spec);
		const m = (e.motion ??= {});
		if (m[kind] === ref) continue;
		m[kind] = ref;
		ops.push(24, e.id, kind, ref);
	}
}

// setMeasure keeps the setters of tern-measure, the attribute compat.ts
// makes of bind:clientWidth, bind:contentRect and the like, and observes
// the element's size with the ResizeObserver Go's layout drives
// (observers.ts): after each layout that changes it, the setters get the
// new values, as Svelte's bindings do in a browser.
function setMeasure(e: NativeNode, v: unknown): void {
	e.measure = v && typeof v === 'object' ? (v as Record<string, (v: unknown) => void>) : null;
	if (!e.measure) {
		e.measuring?.disconnect();
		e.measuring = null;
		return;
	}
	if (e.measuring) return;
	const RO = (globalThis as unknown as { ResizeObserver?: new (cb: (entries: Record<string, unknown>[]) => void) => { observe(t: unknown): void; disconnect(): void } })
		.ResizeObserver;
	if (typeof RO !== 'function') return;
	const ro = new RO((entries) => {
		const m = e.measure;
		if (!m) return;
		for (const entry of entries) {
			for (const [name, set] of Object.entries(m)) {
				if (typeof set !== 'function') continue;
				const value = name in entry ? entry[name] : (e as unknown as Record<string, unknown>)[name];
				set(value);
			}
		}
	});
	e.measuring = ro;
	ro.observe(e);
}

function setProp(e: NativeNode, k: string, v: unknown): void {
	if (k === 'tern-measure') {
		setMeasure(e, v);
		return;
	}
	const motion = motionAttrs[k];
	if (motion) {
		setMotion(e, motion, v);
		return;
	}
	if (typeof v === 'boolean' && booleanAttrs.has(k.toLowerCase())) {
		if (v) setAttr(e, k, '');
		else if (k in e.attrs) removeAttr(e, k);
		return;
	}
	setAttr(e, k, v);
}

function removeAttr(e: NativeNode, k: string): void {
	delete e.attrs[k];
	if (k === 'value') e.value = '';
	else if (k === 'checked') e.checked = false;
	ops.push(8, e.id, k);
}

// Selectors, enough for what components look for: compound selectors of
// a tag, #id, .class and [attr], [attr=value] (with ^= $= *= ~=), and
// :not() of those; descendant combinators; and lists.
function matches(n: NativeNode, selector: string): boolean {
	return selector.split(',').some((s) => {
		const parts = s.trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return false;
		if (!compound(n, parts[parts.length - 1]!)) return false;
		let at: NativeNode | null = n.parent;
		for (let i = parts.length - 2; i >= 0; i--) {
			while (at && !(at.kind === 'element' && compound(at, parts[i]!))) at = at.parent;
			if (!at) return false;
			at = at.parent;
		}
		return true;
	});
}

const TOKEN = /(:not\((?:[^()]|\([^()]*\))*\))|(:[\w-]+)|(#[\w-]+)|(\.[\w-]+)|(\[[^\]]+\])|(\*)|([\w-]+)/g;

// The state pseudo-classes, from the attributes that keep the state.
function pseudoMatches(n: NativeNode, name: string): boolean {
	switch (name) {
		case 'popover-open':
			return n.attrs['tern-popover-open'] != null;
		case 'modal':
			return n.attrs['tern-modal'] != null;
		case 'open':
			return n.open;
		case 'checked':
			return n.checked;
		case 'disabled':
			return n.disabled;
		case 'enabled':
			return !n.disabled;
		case 'focus':
		case 'focus-visible':
			return focused === n;
		case 'focus-within':
			return !!focused && n.contains(focused);
		case 'first-child':
			return n.prev == null || !n.parent?.children.length || n.parent.children[0] === n;
		case 'last-child':
			return n.parent?.children.at(-1) === n;
	}
	return false;
}

function compound(n: NativeNode, sel: string): boolean {
	let m: RegExpExecArray | null;
	TOKEN.lastIndex = 0;
	let rest = sel;
	const tokens: string[] = [];
	while ((m = TOKEN.exec(sel))) tokens.push(m[0]);
	rest = tokens.join('');
	if (rest.length !== sel.length) return false; // something we don't read
	for (const t of tokens) {
		if (t.startsWith(':not(')) {
			if (compound(n, t.slice(5, -1))) return false;
		} else if (t[0] === ':') {
			if (!pseudoMatches(n, t.slice(1))) return false;
		} else if (t[0] === '#') {
			if (n.attrs.id !== t.slice(1)) return false;
		} else if (t[0] === '.') {
			if (!String(n.attrs.class ?? '').split(/\s+/).includes(t.slice(1))) return false;
		} else if (t[0] === '[') {
			const am = /^\[\s*([\w:-]+)\s*(?:([~^$*|]?=)\s*(?:"([^"]*)"|'([^']*)'|([^\]\s]*)))?\s*\]$/.exec(t);
			if (!am) return false;
			const have = n.getAttribute(am[1]!);
			if (have === null) return false;
			const want = am[3] ?? am[4] ?? am[5];
			if (want === undefined) continue;
			switch (am[2]) {
				case '=':
					if (have !== want) return false;
					break;
				case '^=':
					if (!have.startsWith(want)) return false;
					break;
				case '$=':
					if (!have.endsWith(want)) return false;
					break;
				case '*=':
					if (!have.includes(want)) return false;
					break;
				case '~=':
					if (!have.split(/\s+/).includes(want)) return false;
					break;
				case '|=':
					if (have !== want && !have.startsWith(want + '-')) return false;
			}
		} else if (t !== '*' && t.toLowerCase() !== n.tag) {
			return false;
		}
	}
	return true;
}

// Children are a doubly linked list: Svelte walks siblings a lot, and an
// array's indexOf made a list of 500 rows quadratic.
function node(type: NativeNodeType, name?: string): NativeNode {
	const n = new NativeNode(type, name);
	// Only elements get events, so only they need to be found by id.
	if (type === 'element') nodes.set(n.id, n);
	return n;
}

function detach(n: NativeNode): void {
	const p = n.parent;
	if (!p) return;
	if (n.prev) n.prev.next = n.next;
	else p.first = n.next;
	if (n.next) n.next.prev = n.prev;
	else p.last = n.prev;
	n.parent = n.prev = n.next = null;
}

// A removed node is gone: drop it and its subtree from nodes, so that a
// long-running app doesn't keep every node it ever made. The host forgets
// it too. Only the removed node is marked: its subtree is gone with it
// (isGone), and nodes of many shapes each getting a property would cost
// more than the walk does.
function forget(n: NativeNode): void {
	n.gone = true;
	drop(n);
}

function drop(n: NativeNode): void {
	if (n.kind === 'element') nodes.delete(n.id);
	if (focused === n) focused = null;
	for (let c = n.first; c; c = c.next) drop(c);
}

// isGone reports whether n was removed: it or an ancestor was forgotten.
function isGone(n: NativeNode): boolean {
	for (let p: NativeNode | null = n; p; p = p.parent) if (p.gone) return true;
	return false;
}

// Svelte may insert a node it removed: an {#each} that is the only child
// of its element empties the element and puts its anchor back. The host
// forgot the node, so it is made again, with its subtree.
function revive(n: NativeNode): void {
	if (n.gone) n.gone = false;
	switch (n.kind) {
		case 'element':
			nodes.set(n.id, n);
			ops.push(0, n.id, n.tag ?? '');
			for (const k in n.attrs) ops.push(7, n.id, k, n.attrs[k] == null ? '' : String(n.attrs[k]));
			for (const type in n.listeners ?? {}) ops.push(9, n.id, type);
			// The specs Go knows by number still: it numbers every one.
			for (const kind in n.motion ?? {}) if (n.motion![kind]) ops.push(24, n.id, kind, n.motion![kind]!);
			break;
		case 'text':
			ops.push(1, n.id, n.text);
			break;
		case 'comment':
			ops.push(2, n.id);
			break;
		default:
			ops.push(3, n.id);
	}
	for (let c = n.first; c; c = c.next) {
		revive(c);
		ops.push(4, n.id, c.id, 0);
	}
}

function insertBefore(parent: NativeNode, n: NativeNode, anchor: NativeNode | null): void {
	n.parent = parent;
	n.next = anchor;
	n.prev = anchor ? anchor.prev : parent.last;
	if (n.prev) n.prev.next = n;
	else parent.first = n;
	if (anchor) anchor.prev = n;
	else parent.last = n;
}

function insertNode(parent: NativeNode, n: NativeNode, anchor: NativeNode | null): void {
	if (isGone(n)) revive(n);
	if (n.kind === 'fragment') {
		for (let c = n.first; c; ) {
			const next: NativeNode | null = c.next;
			detach(c);
			insertBefore(parent, c, anchor);
			c = next;
		}
	} else {
		detach(n);
		insertBefore(parent, n, anchor);
	}
	ops.push(4, parent.id, n.id, anchor ? anchor.id : 0);
}

function removeNode(n: NativeNode): void {
	detach(n);
	forget(n);
	ops.push(5, n.id);
}

function textNode(data: string): NativeNode {
	const n = node('text');
	n.text = data;
	ops.push(1, n.id, data);
	return n;
}

/** Makes an element, as document.createElement does. Experimental. */
export function createElement(tag: string): NativeNode {
	const n = node('element', tag.toLowerCase());
	ops.push(0, n.id, n.tag!);
	return n;
}

const renderer = createRenderer<{ fragment: NativeNode; element: NativeNode; text: NativeNode; comment: NativeNode }>({
	createFragment() {
		const n = node('fragment');
		ops.push(3, n.id);
		return n;
	},
	createElement(name) {
		const n = node('element', name);
		if (name === 'input' || name === 'textarea' || name === 'select') fresh.push(n);
		ops.push(0, n.id, name);
		return n;
	},
	createText: textNode,
	createComment(data) {
		const n = node('comment');
		n.text = data;
		ops.push(2, n.id);
		return n;
	},
	getNodeType: (n) => n.kind,
	getText: (n) => n.text,
	setText(n, text) {
		n.text = text;
		ops.push(6, n.id, text);
	},
	getAttribute: (e, k) => (k in e.attrs ? String(e.attrs[k]) : null),
	setAttribute: setProp,
	removeAttribute: removeAttr,
	hasAttribute: (e, k) => k in e.attrs,
	getFirstChild: (e) => e.first,
	getLastChild: (e) => e.last,
	getNextSibling: (n) => n.next,
	getParent: (n) => n.parent,
	insert: insertNode,
	remove: removeNode,
	addEventListener(target, type, handler: NativeHandler) {
		(target.listeners ??= {})[type] = handler;
		ops.push(9, target.id, type);
	},
	removeEventListener(target, type, handler: NativeHandler) {
		if (target.listeners?.[type] !== handler) return;
		delete target.listeners[type];
		if (!listening(target, type)) ops.push(10, target.id, type);
	},
});

export default renderer;

/** scrollTo's and scrollBy's options. */
export interface ScrollToOptions {
	left?: number;
	top?: number;
	behavior?: string;
}

function scrollSpec(k: 'to' | 'by', x?: number | ScrollToOptions, y?: number): Record<string, unknown> {
	if (typeof x === 'object' && x) {
		const n = (v: unknown) => (v === undefined || !Number.isFinite(Number(v)) ? undefined : Number(v));
		return { k, x: n(x.left), y: n(x.top), smooth: x.behavior === 'smooth' };
	}
	return { k, x: Number(x) || 0, y: Number(y) || 0, smooth: false };
}

function scrollOp(id: number, spec: Record<string, unknown>): void {
	ops.push(22, id, JSON.stringify(spec));
}

/**
 * An element's place and size from Go's layout, in CSS pixels: its
 * border box on screen (x, y, w, h), its scroll offset (sl, st), the
 * size of what scrolls (sw, sh), the inside of its border (cw, ch), and
 * where it is in the scroll view or the page it is in (ol, ot).
 * Experimental.
 */
export interface Metrics {
	x: number;
	y: number;
	w: number;
	h: number;
	sl: number;
	st: number;
	sw: number;
	sh: number;
	cw: number;
	ch: number;
	ol: number;
	ot: number;
}

/**
 * Measures n (id 0, or the document's element: the page) in Go's
 * layout. The operations recorded so far go to Go first, so that it lays
 * out what the app has made; null without a host, or when n isn't laid
 * out. Experimental.
 */
export function measure(n: NativeNode | null): Metrics | null {
	const h = (globalThis as { __tern_host?: (...a: unknown[]) => unknown }).__tern_host;
	if (typeof h !== 'function' || (n && n.kind !== 'element')) return null;
	const pending = drain();
	try {
		const out = h('measure', n && n.tag !== 'html' ? n.id : 0, JSON.stringify(pending));
		return out ? (JSON.parse(String(out)) as Metrics) : null;
	} catch (err) {
		// Go has none of them: they go with the next drain.
		ops = pending.concat(ops);
		console.error(err);
		return null;
	}
}

/** A scroll view the host scrolled: its own scroll listeners hear it (scroll doesn't bubble). Experimental. */
export function scrolled(id: number): void {
	const n = nodes.get(id);
	if (!n) return;
	const event = { type: 'scroll', target: n, currentTarget: n, defaultPrevented: false, preventDefault() {}, stopPropagation() {}, waitUntil() {} } as NativeEvent;
	n.listeners?.scroll?.call(n, event);
	for (const f of [...(n.extra?.scroll ?? [])]) f.call(n, event);
}

/**
 * What a tap or a key does when no handler prevents it, as a browser's
 * default actions: follow a link, submit a form. The router installs
 * them. Experimental.
 */
export interface DefaultActions {
	/** A tap on a link, a, which has an href. */
	link?(a: NativeNode): void;
	/** A form submitted with submitter (a button, or null for the return key). */
	submit?(form: NativeNode, submitter: NativeNode | null): void;
	/** A finger went down on a link, a, before the tap: its data can load (tern:press). */
	press?(a: NativeNode): void;
}

let defaults: DefaultActions = {};

let frameWindow: ((frame: NativeNode) => unknown) | null = null;
let frameMessage: ((frame: NativeNode, detail: Record<string, unknown>) => void) | null = null;

/**
 * Sets what an iframe's contentWindow is and what a message from its page
 * does (frames.ts). Experimental.
 */
export function setFrames(win: (frame: NativeNode) => unknown, message: (frame: NativeNode, detail: Record<string, unknown>) => void): void {
	frameWindow = win;
	frameMessage = message;
}

let picker: ((input: NativeNode, from?: NativeNode) => void) | null = null;

/** Sets what a click on a file input does: open the picker (webapis.ts), from the element clicked. Experimental. */
export function setFilePicker(fn: (input: NativeNode, from?: NativeNode) => void): void {
	picker = fn;
}

function isFileInput(n: NativeNode | null): boolean {
	return !!n && n.tag === 'input' && n.attrs.type === 'file' && !n.disabled;
}

// The control a label is for: its for attribute's element, else the
// first input inside it.
function labeled(label: NativeNode): NativeNode | null {
	const f = label.attrs.for ?? label.attrs.htmlFor;
	return f != null && f !== '' ? byId(String(f)) : label.querySelector('input');
}

/** Sets the default actions (the router does). Experimental. */
export function setDefaultActions(d: DefaultActions): void {
	defaults = d;
}

// fire sends an event to target and its ancestors and returns it. waits,
// if given, gets the promises handlers return or pass to waitUntil.
function fire(target: NativeNode, type: string, detail?: Record<string, unknown>, waits?: PromiseLike<unknown>[]): NativeEvent {
	let stopped = false;
	const wait = (r: unknown) => {
		if (r == null || typeof (r as PromiseLike<unknown>).then !== 'function') return;
		// An async handler's rejection is logged, as a browser's console
		// shows an unhandled one: it would vanish otherwise.
		Promise.resolve(r).then(undefined, (err: unknown) => console.error(`Uncaught (in promise) in a ${type} handler:`, err));
		if (waits) waits.push(r as PromiseLike<unknown>);
	};
	const event: NativeEvent = {
		...detail,
		type,
		target,
		currentTarget: target,
		defaultPrevented: false,
		preventDefault() {
			this.defaultPrevented = true;
		},
		stopPropagation() {
			stopped = true;
		},
		waitUntil: wait,
	};
	// A detail's own preventDefault (an Event passed to dispatchEvent) is replaced.
	const bubbles = !noBubble.has(type);
	if (bubbles) documentPhase(event, type, true);
	for (let n: NativeNode | null = target; n && !stopped; n = n.parent) {
		const h = n.listeners?.[type];
		const more = n.extra?.[type];
		if (h || more) {
			event.currentTarget = n;
			if (h) wait(h.call(n, event));
			if (more) for (const f of [...more]) wait(f.call(n, event));
		}
		if (!bubbles) break;
	}
	if (!stopped && bubbles) documentPhase(event, type, false);
	// Then window's listeners, as in a browser: keys, clicks and the
	// pointer's events (a component's hotkey listens on window).
	if (!stopped && windowPhase && windowTypes.has(type)) {
		const current = event.currentTarget;
		windowPhase(event);
		event.currentTarget = current;
	}
	return event;
}

// Events that don't bubble: the pointer entering and leaving an element.
const noBubble = new Set(['pointerenter', 'pointerleave', 'mouseenter', 'mouseleave']);

// Events that reach window's listeners after the document's.
const windowTypes = new Set([
	'keydown',
	'keyup',
	'click',
	'contextmenu',
	'pointerdown',
	'pointerup',
	'pointermove',
	'pointerover',
	'pointerout',
	'mousedown',
	'mouseup',
	'mousemove',
	'mouseover',
	'mouseout',
]);

let windowPhase: ((event: NativeEvent) => void) | null = null;

/** Sets what runs window's listeners for an event that bubbled (webapis.ts). Experimental. */
export function setWindowPhase(fn: (event: NativeEvent) => void): void {
	windowPhase = fn;
}

// hover fires what a browser does when the element under a mouse pointer
// changes from from to to (either null): Go's tern:hover, on a Mac.
function hover(from: NativeNode | null, to: NativeNode | null, x: unknown, y: unknown): void {
	const chain = (n: NativeNode | null) => {
		const out: NativeNode[] = [];
		for (let p = n; p; p = p.parent) if (p.kind === 'element') out.push(p);
		return out;
	};
	const left = chain(from);
	const entered = chain(to);
	const inTo = new Set(entered);
	const inFrom = new Set(left);
	const base = {
		clientX: x,
		clientY: y,
		pointerType: 'mouse',
		pointerId: 1,
		isPrimary: true,
		button: -1,
		buttons: 0,
	};
	for (const kind of ['pointer', 'mouse']) {
		if (from) {
			fire(from, kind + 'out', { ...base, relatedTarget: to });
			for (const n of left) if (!inTo.has(n)) fire(n, kind + 'leave', { ...base, relatedTarget: to });
		}
	}
	for (const kind of ['pointer', 'mouse']) {
		if (to) {
			fire(to, kind + 'over', { ...base, relatedTarget: from });
			for (const n of [...entered].reverse()) if (!inFrom.has(n)) fire(n, kind + 'enter', { ...base, relatedTarget: from });
		}
	}
}

/** A listener added with document.addEventListener. */
interface DocListener {
	fn: (event: NativeEvent) => void;
	capture: boolean;
}

/** The document's listeners, by event type (web.ts's document adds them). Experimental. */
export const documentListeners = new Map<string, DocListener[]>();

// documentPhase runs the document's listeners for an event: those that
// capture before the target's, the others after it bubbled.
function documentPhase(event: NativeEvent, type: string, capture: boolean): void {
	const list = documentListeners.get(type);
	if (!list?.length) return;
	const current = event.currentTarget;
	for (const l of [...list]) {
		if (l.capture !== capture) continue;
		event.currentTarget = documentNode();
		l.fn(event);
	}
	event.currentTarget = current;
}

let docNode: NativeNode | null = null;

/**
 * The document's element, <html>: its attributes (data-theme, lang,
 * class) apply to every screen's root, which Go keeps (an element made
 * with the tag html). Experimental.
 */
export function documentNode(): NativeNode {
	if (!docNode) {
		docNode = node('element', 'html');
		ops.push(0, docNode.id, 'html');
	}
	return docNode;
}

// refresh fires a pull to refresh on target and tells the host when the
// promises its handlers returned have settled: the spinner stops then.
function refresh(target: NativeNode, detail?: Record<string, unknown>): void {
	const waits: PromiseLike<unknown>[] = [];
	fire(target, 'refresh', detail, waits);
	const done = () => {
		ops.push(20, target.id);
	};
	if (waits.length === 0) return done();
	void Promise.all(waits.map((p) => Promise.resolve(p).catch((err) => console.error(err)))).then(done);
}

/**
 * Submits a form as a browser would: its fields' constraints are checked
 * first (unless the form has novalidate or the submitter formnovalidate),
 * then a submit event, then the default action. Experimental.
 */
export function submit(form: NativeNode, submitter: NativeNode | null): void {
	if (!truthy(form.attrs.novalidate) && !truthy(submitter?.attrs.formnovalidate) && !form.reportValidity()) return;
	const e = fire(form, 'submit', { submitter });
	if (!e.defaultPrevented) defaults.submit?.(form, submitter);
}

// A button that submits its form: <button> without type or with type
// submit, and <input type="submit">.
function submitsForm(n: NativeNode): boolean {
	if (n.tag === 'button') return (String(n.attrs.type ?? 'submit') || 'submit') === 'submit';
	return n.tag === 'input' && (n.attrs.type === 'submit' || n.attrs.type === 'image');
}

/**
 * Sends an event to a node and lets it bubble to its ancestors, as the DOM
 * does. Experimental.
 *
 * detail is copied onto the event (key for keydown). Its value is also set
 * on the target (input), and so is checked when it is a boolean (change on
 * a checkbox or radio), before any handler runs. A click on a link or a
 * submit button, and the return key in a form's field, then do what they
 * do in a browser unless a handler called preventDefault. Returns false
 * when no node has the id.
 */
export function dispatch(id: number, type: string, detail?: Record<string, unknown>): boolean {
	const target = nodes.get(id);
	if (!target) return false;
	if (type === 'tern:hover') {
		// Go's: the element under a mouse pointer changed (mobile/hover.go).
		const d = detail ?? {};
		hover(nodes.get(Number(d.from)) ?? null, nodes.get(Number(d.to)) ?? null, d.x, d.y);
		return true;
	}
	if (type === 'tern:message') {
		// The iframe's page posted to window.parent (frames.ts).
		frameMessage?.(target, detail ?? {});
		return true;
	}
	if (detail && 'value' in detail) {
		const v = detail.value;
		const vals = target.tag === 'select' && truthy(target.attrs.multiple) ? multiValues(v) : null;
		if (vals) {
			// A multiple select's change: the values, as JSON.
			target.value = vals[0] ?? '';
			target.attrs.value = vals;
		} else {
			target.value = v == null ? '' : String(v);
			target.attrs.value = v;
		}
	}
	if (type === 'load' && target.tag === 'img' && detail && typeof detail.naturalWidth === 'number') {
		// The picture's size in pixels, from the host.
		target.naturalWidth = detail.naturalWidth;
		target.naturalHeight = Number(detail.naturalHeight) || 0;
	}
	if (detail && typeof detail.checked === 'boolean') {
		target.checked = detail.checked;
		target.attrs.checked = detail.checked;
	}
	if (target.userInvalid && (type === 'input' || type === 'change')) {
		// Fixed: :user-invalid stops matching. (A group's other radios
		// change with it.)
		for (const f of target.type === 'radio' ? radioGroup(target) : [target]) if (f.userInvalid && f.validity.valid) markInvalid(f, false);
	}
	if (type === 'focus') {
		blurred.delete(target);
		focused = target;
	}
	if (type === 'blur' || type === 'focusout') {
		if (blurred.has(target)) {
			// blur() fired them already.
			if (type === 'focusout') blurred.delete(target);
			return true;
		}
		if (focused === target) focused = null;
	}
	if (type === 'refresh') {
		refresh(target, detail);
		return true;
	}
	if (type === 'tern:press') {
		// Go's, not the DOM's: no listener hears it.
		const a = target.closest('a');
		if (a && a.attrs.href != null && a.attrs.href !== false) defaults.press?.(a);
		return true;
	}
	if (type === 'click' && documentListeners.get('pointerdown')?.length) {
		// A tap presses before it clicks: code that closes a popover on a
		// press outside it (document pointerdown listeners) hears it.
		const down = { ...detail, type: 'pointerdown', target, currentTarget: target, defaultPrevented: false, pointerType: 'touch', preventDefault() {}, stopPropagation() {}, waitUntil() {} } as NativeEvent;
		documentPhase(down, 'pointerdown', true);
		documentPhase(down, 'pointerdown', false);
	}
	if (type === 'outside') {
		// A tap outside a field's list (a popover the host lets taps pass
		// by): a press on what it landed on (detail.at), which closes such
		// a list in a browser unless it is in the list's field.
		const at = typeof detail?.at === 'number' ? nodes.get(detail.at) : undefined;
		const outside = at ?? documentNode();
		const down = { type: 'pointerdown', target: outside, currentTarget: outside, defaultPrevented: false, pointerType: 'touch', preventDefault() {}, stopPropagation() {}, waitUntil() {} } as NativeEvent;
		documentPhase(down, 'pointerdown', true);
		documentPhase(down, 'pointerdown', false);
		return true;
	}
	if (type === 'dismiss') {
		// The host closed a top-layer element: a sheet swiped down, a tap
		// outside a popover or a menu, the system's back.
		dismiss(target);
		return true;
	}
	const event = fire(target, type, detail);
	if (event.defaultPrevented) return true;
	if (type === 'click') {
		for (let n: NativeNode | null = target; n; n = n.parent) {
			if (n.kind !== 'element') continue;
			if (n.tag === 'a' && n.attrs.href != null && n.attrs.href !== false) {
				defaults.link?.(n);
				break;
			}
			if (isFileInput(n)) {
				picker?.(n, target);
				break;
			}
			if (n.tag === 'label') {
				// A click on a label clicks its file input, as in a browser.
				const c = labeled(n);
				if (c && isFileInput(c) && !c.contains(target)) {
					picker?.(c, target);
					break;
				}
				// And toggles its checkbox or radio button (a tap on the
				// label's text, VoiceOver or TalkBack activating the label).
				if (c && isToggle(c) && !c.contains(target) && !c.disabled) {
					toggle(c);
					break;
				}
				// And focuses its text field, as in a browser.
				if (c && isTextField(c) && !c.contains(target) && !c.disabled) {
					c.focus();
					break;
				}
			}
			if ((n.tag === 'button' || n.tag === 'input') && !n.disabled) {
				// Its form: the one its form attribute names (a dialog's
				// footer button for the form in its body), else its closest.
				const form = formOwner(n);
				if (form && submitsForm(n)) submit(form, n);
				else if (form && n.type === 'reset') {
					const e = fire(form, 'reset');
					if (!e.defaultPrevented) form.reset();
				}
				break;
			}
		}
	} else if (type === 'keydown' && detail?.key === 'Enter' && target.tag === 'input') {
		const form = formOwner(target);
		if (form) submit(form, formControls(form, 'button, input').find((b) => submitsForm(b) && !b.disabled) ?? null);
	}
	return true;
}

/** The validity state of a control, as the DOM's ValidityState. */
export interface NativeValidity {
	valid: boolean;
	customError: boolean;
	valueMissing: boolean;
	typeMismatch: boolean;
	patternMismatch: boolean;
	tooShort: boolean;
	tooLong: boolean;
	rangeUnderflow: boolean;
	rangeOverflow: boolean;
}

// The HTML standard's valid email address, and an absolute URL.
const emailRe = /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/;
const urlRe = /^[a-zA-Z][a-zA-Z0-9+.-]*:\S*$/;

function intAttr(v: unknown): number | null {
	if (v == null || v === false || v === '') return null;
	const n = Number(v);
	return Number.isInteger(n) && n >= 0 ? n : null;
}

function numAttr(v: unknown): number | null {
	if (v == null || v === false || v === '') return null;
	const n = Number(v);
	return Number.isFinite(n) ? n : null;
}

// radioGroup is a radio button's group: the radios of its form (or
// screen) with its name.
function radioGroup(r: NativeNode): NativeNode[] {
	if (!r.name) return [r];
	let root: NativeNode = r;
	const form = r.closest('form');
	if (form) root = form;
	else while (root.parent) root = root.parent;
	return root.querySelectorAll('input').filter((i) => i.type === 'radio' && i.name === r.name);
}

/** The attribute :user-invalid matches (internal/layout). */
const userInvalidAttr = 'tern-user-invalid';

// markInvalid sets or clears a control's :user-invalid mark in Go's tree,
// which also tells VoiceOver and TalkBack that it's invalid. The app's
// attributes don't show it.
function markInvalid(n: NativeNode, on: boolean): void {
	if (on === !!n.userInvalid) return;
	n.userInvalid = on;
	if (on) ops.push(7, n.id, userInvalidAttr, '');
	else ops.push(8, n.id, userInvalidAttr);
}

const textTypes = new Set(['', 'text', 'search', 'email', 'password', 'tel', 'url', 'number']);

function isTextField(n: NativeNode): boolean {
	return n.tag === 'textarea' || (n.tag === 'input' && textTypes.has(String(n.attrs.type ?? '').toLowerCase()));
}

function isToggle(n: NativeNode): boolean {
	const t = String(n.attrs.type ?? '').toLowerCase();
	return n.tag === 'input' && (t === 'checkbox' || t === 'radio');
}

// toggle does what clicking a checkbox or radio button does: checks it
// (a checkbox the other way), then fires click, input and change.
function toggle(c: NativeNode): void {
	const radio = String(c.attrs.type).toLowerCase() === 'radio';
	if (radio && c.checked) {
		fire(c, 'click');
		return;
	}
	if (c.checked) removeAttr(c, 'checked');
	else setAttr(c, 'checked', true);
	if (c.attrs.indeterminate != null && c.attrs.indeterminate !== false) removeAttr(c, 'indeterminate');
	fire(c, 'click');
	fire(c, 'input');
	fire(c, 'change');
}

// formOwner is a control's form, as a browser finds it: with a form
// attribute, the form of that id in the same tree (or none); else its
// closest form.
function formOwner(n: NativeNode): NativeNode | null {
	const id = n.attrs.form;
	if (id == null || id === false) return n.closest('form');
	let root: NativeNode = n;
	while (root.parent) root = root.parent;
	const f = root.querySelectorAll('form').find((x) => x.attrs.id === String(id));
	return f ?? null;
}

/** The elements matching sel whose form is form: those inside it without a form attribute of their own, and those anywhere in its tree that name it, in tree order. Experimental. */
export function formControls(form: NativeNode, sel: string): NativeNode[] {
	let root: NativeNode = form;
	while (root.parent) root = root.parent;
	const id = form.attrs.id;
	const inside = form.querySelectorAll(sel);
	if (id == null || id === false || id === '') return inside.filter((c) => formOwner(c) === form);
	return root.querySelectorAll(sel).filter((c) => formOwner(c) === form);
}

/** The element with the given id attribute, on any screen, or null. Experimental. */
export function byId(id: string): NativeNode | null {
	for (const n of nodes.values()) if (n.attrs.id === id && n.isConnected) return n;
	return null;
}

/** The element that has the keyboard, or null. Experimental. */
export function activeElement(): NativeNode | null {
	return focused;
}

// dismiss closes a top-layer element the host closed (dispatch's
// dismiss): a modal dialog as Escape does (cancel, then close), a
// popover as a press outside it does (the document hears a pointerdown
// on the document's element, then it hides).
function dismiss(target: NativeNode): void {
	if (target.attrs['tern-modal'] != null || (target.tag === 'dialog' && target.open)) {
		target.requestClose();
		return;
	}
	const outside = documentNode();
	const down = { type: 'pointerdown', target: outside, currentTarget: outside, defaultPrevented: false, pointerType: 'touch', preventDefault() {}, stopPropagation() {}, waitUntil() {} } as NativeEvent;
	documentPhase(down, 'pointerdown', true);
	documentPhase(down, 'pointerdown', false);
	// Escape, which menus and listboxes close on.
	fire(target, 'keydown', { key: 'Escape', code: 'Escape' });
	target.hidePopover();
}
