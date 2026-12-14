// A Svelte custom renderer (svelte/renderer) whose nodes are plain objects.
// It keeps no tree for anyone to read: every change Svelte makes is
// recorded as an operation, and the Go host (core/) drains them after each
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
import { createRenderer } from 'svelte/renderer';

export let ops = [];
export const nodes = new Map();

export function drain() {
	const out = ops;
	ops = [];
	return out;
}

let ids = 0;
// Children are a doubly linked list: Svelte walks siblings a lot, and an
// array's indexOf made a list of 500 rows quadratic.
function node(type, name) {
	const n = { type, name, id: ++ids, parent: null, first: null, last: null, prev: null, next: null, attrs: {}, listeners: {}, text: '', value: '' };
	nodes.set(n.id, n);
	return n;
}

function detach(n) {
	const p = n.parent;
	if (!p) return;
	if (n.prev) n.prev.next = n.next;
	else p.first = n.next;
	if (n.next) n.next.prev = n.prev;
	else p.last = n.prev;
	n.parent = n.prev = n.next = null;
}

function insertBefore(parent, n, anchor) {
	n.parent = parent;
	n.next = anchor;
	n.prev = anchor ? anchor.prev : parent.last;
	if (n.prev) n.prev.next = n;
	else parent.first = n;
	if (anchor) anchor.prev = n;
	else parent.last = n;
}

export default createRenderer({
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
		ops.push([7, e.id, k, v == null ? '' : String(v)]);
	},
	removeAttribute(e, k) {
		delete e.attrs[k];
		if (k === 'value') e.value = '';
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
				const next = c.next;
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
		ops.push([5, n.id]);
	},
	addEventListener(target, type, handler) {
		target.listeners[type] = handler;
		ops.push([9, target.id, type]);
	},
	removeEventListener(target, type, handler) {
		if (target.listeners[type] !== handler) return;
		delete target.listeners[type];
		ops.push([10, target.id, type]);
	},
});

// dispatch sends an event to a node and lets it bubble to its ancestors,
// as the DOM does. detail is copied onto the event (key for keydown) and
// value onto the target (input).
export function dispatch(id, type, detail) {
	const target = nodes.get(id);
	if (!target) return false;
	if (detail && 'value' in detail) {
		target.value = detail.value;
		target.attrs.value = detail.value;
	}
	let stopped = false;
	const event = {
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
	for (let n = target; n && !stopped; n = n.parent) {
		const h = n.listeners[type];
		if (!h) continue;
		event.currentTarget = n;
		h.call(n, event);
	}
	return true;
}
