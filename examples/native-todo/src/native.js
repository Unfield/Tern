// The native entry: what the Go host (core/) calls. Built by build.mjs for
// the custom renderer and compiled to Go by Tern's native compiler, so no
// JavaScript engine runs on the device.
import { mount, unmount, flushSync } from 'svelte';
import renderer, { dispatch, drain } from './renderer.js';
import App from './App.svelte';

let inst;

globalThis.app = {
	// mount mounts App on a fresh root and returns the root's id and the
	// operations that built the tree, as JSON.
	mount(props) {
		const root = renderer.createElement('body');
		inst = mount(App, { target: root, renderer, props: JSON.parse(props) });
		flushSync();
		return JSON.stringify({ root: root.id, ops: drain() });
	},
	// event dispatches an event and returns the operations it caused.
	event(id, type, detail) {
		dispatch(id, type, detail ? JSON.parse(detail) : undefined);
		flushSync();
		return JSON.stringify(drain());
	},
	unmount() {
		unmount(inst);
		flushSync();
		return JSON.stringify(drain());
	},
};
