// A custom renderer whose nodes are plain objects: a tree any target can
// read. toText draws it for a terminal, toNative turns it into the view
// tree a native shell (SwiftUI, Compose) would build widgets from.
import { createRenderer } from 'svelte/renderer';

// Counts what Svelte asks the renderer to do, to show how fine-grained
// updates are.
export const stats = { create: 0, insert: 0, remove: 0, setText: 0, setAttribute: 0, listen: 0 };

let ids = 0;
function node(type, name) {
	return { type, name, id: ++ids, parent: null, children: [], attrs: {}, listeners: {}, text: '' };
}

function detach(n) {
	const p = n.parent;
	if (!p) return;
	p.children.splice(p.children.indexOf(n), 1);
	n.parent = null;
}

export default createRenderer({
	createFragment: () => (stats.create++, node('fragment')),
	createElement: (name) => (stats.create++, node('element', name)),
	createText(data) {
		stats.create++;
		const n = node('text');
		n.text = data;
		return n;
	},
	createComment(data) {
		const n = node('comment');
		n.text = data;
		return n;
	},
	getNodeType: (n) => n.type,
	getText: (n) => n.text,
	setText(n, text) {
		stats.setText++;
		n.text = text;
	},
	getAttribute: (e, k) => (k in e.attrs ? String(e.attrs[k]) : null),
	setAttribute(e, k, v) {
		stats.setAttribute++;
		e.attrs[k] = v;
	},
	removeAttribute(e, k) {
		delete e.attrs[k];
	},
	hasAttribute: (e, k) => k in e.attrs,
	getFirstChild: (e) => e.children[0] ?? null,
	getLastChild: (e) => e.children[e.children.length - 1] ?? null,
	getNextSibling(n) {
		const p = n.parent;
		return p ? (p.children[p.children.indexOf(n) + 1] ?? null) : null;
	},
	getParent: (n) => n.parent,
	insert(parent, n, anchor) {
		stats.insert++;
		// Inserting a fragment inserts its children and leaves it empty.
		const nodes = n.type === 'fragment' ? n.children.splice(0) : [n];
		for (const c of nodes) {
			detach(c);
			c.parent = parent;
		}
		const at = anchor ? parent.children.indexOf(anchor) : parent.children.length;
		parent.children.splice(at, 0, ...nodes);
	},
	remove(n) {
		stats.remove++;
		detach(n);
	},
	addEventListener(target, type, handler) {
		stats.listen++;
		target.listeners[type] = handler;
	},
	removeEventListener(target, type, handler) {
		if (target.listeners[type] === handler) delete target.listeners[type];
	},
});

export function find(root, id) {
	if (root.attrs?.id === id) return root;
	for (const c of root.children) {
		const hit = find(c, id);
		if (hit) return hit;
	}
	return null;
}

export function dispatch(target, type) {
	const event = { type, target, currentTarget: target, preventDefault() {}, stopPropagation() {} };
	// No bubbling: the target's own handler only.
	target.listeners[type]?.call(target, event);
}

const textOf = (n) => (n.type === 'text' ? n.text : n.type === 'element' ? n.children.map(textOf).join('') : '');

// toText draws <box>, <row>, <text> and <button> as terminal lines.
export function toText(root) {
	const lines = [];
	const walk = (n, depth) => {
		if (n.type === 'fragment') return n.children.forEach((c) => walk(c, depth));
		if (n.type !== 'element') return;
		const pad = '  '.repeat(depth);
		switch (n.name) {
			case 'box': {
				const inner = [];
				const saved = lines.splice(0);
				n.children.forEach((c) => walk(c, 0));
				inner.push(...lines.splice(0), ...[]);
				lines.push(...saved);
				const w = Math.max(String(n.attrs.title ?? '').length + 2, ...inner.map((l) => [...l].length)) + 2;
				lines.push(pad + '┌─ ' + (n.attrs.title ?? '') + ' ' + '─'.repeat(Math.max(0, w - String(n.attrs.title ?? '').length - 3)) + '┐');
				for (const l of inner) lines.push(pad + '│ ' + l + ' '.repeat(w - [...l].length - 1) + '│');
				lines.push(pad + '└' + '─'.repeat(w) + '┘');
				return;
			}
			case 'row':
				lines.push(pad + n.children.filter((c) => c.type === 'element').map(inline).join(' '));
				return;
			default:
				lines.push(pad + inline(n));
		}
	};
	const inline = (n) => {
		const t = textOf(n);
		if (n.name === 'button') return `[${t}]`;
		if (n.attrs.dim) return `~${t}~`;
		if (n.attrs.bold) return t.toUpperCase();
		return t;
	};
	walk(root, 0);
	return lines.join('\n');
}

// toNative maps the tree to view types a native shell would know.
const views = { box: 'VStack', row: 'HStack', text: 'Text', button: 'Button' };
export function toNative(n) {
	if (n.type === 'fragment') return n.children.map(toNative).filter(Boolean);
	if (n.type !== 'element') return null;
	const out = { view: views[n.name] ?? n.name };
	const props = { ...n.attrs };
	if (Object.keys(props).length) out.props = props;
	if (n.name === 'text' || n.name === 'button') out.label = textOf(n);
	else out.children = n.children.map(toNative).filter(Boolean);
	if (Object.keys(n.listeners).length) out.events = Object.keys(n.listeners);
	return out;
}
