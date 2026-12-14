// What the host (Node, QuickJS or Tern's native Go) calls: mount the
// component on a tree, send events, read the tree back.
import { mount, unmount, flushSync } from 'svelte';
import renderer, { dispatch, find, stats, toNative, toText } from './tree.js';
import Board from './Board.svelte';

// Tern's realm is made for the server build, which never schedules work;
// the client runtime batches effects in a microtask.
globalThis.queueMicrotask ??= (fn) => void Promise.resolve().then(fn);

let root, inst;
globalThis.app = {
	mount(props) {
		root = renderer.createFragment();
		inst = mount(Board, { target: root, renderer, props: JSON.parse(props) });
		flushSync();
	},
	click(id) {
		const target = find(root, id);
		if (!target) throw new Error(`no element #${id}`);
		dispatch(target, 'click');
		flushSync();
	},
	text: () => toText(root),
	// render mounts on a fresh tree, reads it and unmounts: what a server
	// render through the renderer would be.
	render(props) {
		const target = renderer.createFragment();
		const i = mount(Board, { target, renderer, props: JSON.parse(props) });
		flushSync();
		const out = toText(target);
		unmount(i);
		return out;
	},
	native: () => JSON.stringify(toNative(root)),
	stats: () => JSON.stringify(stats),
	unmount() {
		unmount(inst);
		flushSync();
		return root.children.length;
	},
};
