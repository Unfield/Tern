// Experimental: Tern Native, which runs Svelte 5 components as native views.
// The protocol below may change between releases.
//
// A Svelte custom renderer (svelte/renderer) whose nodes are plain objects.
// It keeps no tree for anyone to read: every change Svelte makes is
// recorded as an operation, and the native host drains them after each
// flush and replays them on its own tree, which it lays out with CSS and
// turns into native views.
//
// Operations, each an array:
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
//
// The default export is the renderer itself, so this module can be given to
// Svelte's compilerOptions.experimental.customRenderer (see rendererPath in
// @ternkit/tern/native/build).
import { createRenderer } from 'svelte/renderer';

/** The kind of a node, as Svelte's renderer API names it. */
export type NativeNodeType = 'fragment' | 'element' | 'text' | 'comment';

/** An event handler as Svelte attaches it. */
export type NativeHandler = (this: NativeNode, event: NativeEvent) => void;

/**
 * A node of the native tree. Experimental.
 *
 * value and checked mirror the attributes of the same name, and dispatch
 * updates them from the event's detail, so handlers can read
 * `event.target.value` and `event.target.checked` as in the DOM.
 */
export interface NativeNode {
	type: NativeNodeType;
	/** The tag of an element; undefined for other nodes. */
	name: string | undefined;
	id: number;
	parent: NativeNode | null;
	first: NativeNode | null;
	last: NativeNode | null;
	prev: NativeNode | null;
	next: NativeNode | null;
	attrs: Record<string, unknown>;
	listeners: Record<string, NativeHandler>;
	/** The text of a text node or the data of a comment. */
	text: string;
	value: string;
	checked: boolean;
}

/** The event a handler receives: the event's detail plus the DOM's basics. Experimental. */
export interface NativeEvent {
	type: string;
	target: NativeNode;
	currentTarget: NativeNode;
	defaultPrevented: boolean;
	preventDefault(): void;
	stopPropagation(): void;
	[detail: string]: unknown;
}

/** One recorded operation; see the list at the top of this module. */
export type NativeOp = (string | number)[];

let ops: NativeOp[] = [];

/** Every live element by id, so the host can address them in events. */
export const nodes = new Map<number, NativeNode>();

/** Returns the operations recorded since the last call and forgets them. */
export function drain(): NativeOp[] {
	const out = ops;
	ops = [];
	return out;
}

let ids = 0;
// Children are a doubly linked list: Svelte walks siblings a lot, and an
// array's indexOf made a list of 500 rows quadratic.
function node(type: NativeNodeType, name?: string): NativeNode {
	const n: NativeNode = {
		type,
		name,
		id: ++ids,
		parent: null,
		first: null,
		last: null,
		prev: null,
		next: null,
		attrs: {},
		listeners: {},
		text: '',
		value: '',
		checked: false,
	};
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

// A removed node is gone for good: drop it and its subtree from nodes, so
// that a long-running app doesn't keep every node it ever made.
function forget(n: NativeNode): void {
	nodes.delete(n.id);
	for (let c = n.first; c; c = c.next) forget(c);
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

// A boolean attribute's value as Svelte passes it: true/false for checked,
// or a string as in markup ('' means present).
function truthy(v: unknown): boolean {
	return v != null && v !== false && v !== 'false';
}

const renderer = createRenderer<{ fragment: NativeNode; element: NativeNode; text: NativeNode; comment: NativeNode }>({
	createFragment() {
		const n = node('fragment');
		ops.push([3, n.id]);
		return n;
	},
	createElement(name) {
		const n = node('element', name);
		ops.push([0, n.id, name]);
		return n;
	},
	createText(data) {
		const n = node('text');
		n.text = data;
		ops.push([1, n.id, data]);
		return n;
	},
	createComment(data) {
		const n = node('comment');
		n.text = data;
		ops.push([2, n.id]);
		return n;
	},
	getNodeType: (n) => n.type,
	getText: (n) => n.text,
	setText(n, text) {
		n.text = text;
		ops.push([6, n.id, text]);
	},
	getAttribute: (e, k) => (k in e.attrs ? String(e.attrs[k]) : null),
	setAttribute(e, k, v) {
		e.attrs[k] = v;
		if (k === 'value') e.value = v == null ? '' : String(v);
		else if (k === 'checked') e.checked = truthy(v);
		ops.push([7, e.id, k, v == null ? '' : String(v)]);
	},
	removeAttribute(e, k) {
		delete e.attrs[k];
		if (k === 'value') e.value = '';
		else if (k === 'checked') e.checked = false;
		ops.push([8, e.id, k]);
	},
	hasAttribute: (e, k) => k in e.attrs,
	getFirstChild: (e) => e.first,
	getLastChild: (e) => e.last,
	getNextSibling: (n) => n.next,
	getParent: (n) => n.parent,
	insert(parent, n, anchor) {
		if (n.type === 'fragment') {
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
		ops.push([4, parent.id, n.id, anchor ? anchor.id : 0]);
	},
	remove(n) {
		detach(n);
		forget(n);
		ops.push([5, n.id]);
	},
	addEventListener(target, type, handler: NativeHandler) {
		target.listeners[type] = handler;
		ops.push([9, target.id, type]);
	},
	removeEventListener(target, type, handler: NativeHandler) {
		if (target.listeners[type] !== handler) return;
		delete target.listeners[type];
		ops.push([10, target.id, type]);
	},
});

export default renderer;

/**
 * Sends an event to a node and lets it bubble to its ancestors, as the DOM
 * does. Experimental.
 *
 * detail is copied onto the event (key for keydown). Its value is also set
 * on the target (input), and so is checked when it is a boolean (change on
 * a checkbox or radio), before any handler runs. Returns false when no
 * node has the id.
 */
export function dispatch(id: number, type: string, detail?: Record<string, unknown>): boolean {
	const target = nodes.get(id);
	if (!target) return false;
	if (detail && 'value' in detail) {
		const v = detail.value;
		target.value = v == null ? '' : String(v);
		target.attrs.value = v;
	}
	if (detail && typeof detail.checked === 'boolean') {
		target.checked = detail.checked;
		target.attrs.checked = detail.checked;
	}
	let stopped = false;
	const event: NativeEvent = {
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
		...detail,
	};
	for (let n: NativeNode | null = target; n && !stopped; n = n.parent) {
		const h = n.listeners[type];
		if (!h) continue;
		event.currentTarget = n;
		h.call(n, event);
	}
	return true;
}
