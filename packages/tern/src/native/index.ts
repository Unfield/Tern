/**
 * Tern Native (experimental): runs an ordinary Svelte 5 component as native
 * views. The component is compiled for the custom renderer in this module
 * and, with Svelte's client runtime, compiled to Go; the native host calls
 * the functions createNativeApp installs. The API may change between
 * releases.
 *
 * An app's native entry:
 *
 * ```js
 * import { createNativeApp } from '@ternkit/tern/native';
 * import App from './App.svelte';
 * createNativeApp(App);
 * ```
 *
 * Build it with buildNative from `@ternkit/tern/native/build`.
 */
import { flushSync, mount, unmount, type Component } from 'svelte';
import renderer, { dispatch, drain } from './renderer.js';

export { default as renderer, dispatch, drain, nodes } from './renderer.js';
export type { NativeEvent, NativeHandler, NativeNode, NativeNodeType, NativeOp } from './renderer.js';

/** What the native host calls. Every function returns JSON. Experimental. */
export interface NativeApp {
	/**
	 * Mounts the component on a fresh root with the given props (JSON) and
	 * returns `{"root": id, "ops": [...]}`: the root's id and the operations
	 * that built the tree.
	 */
	mount(props: string): string;
	/** Dispatches an event (detail as JSON, or empty) and returns the operations it caused. */
	event(id: number, type: string, detail?: string): string;
	/** Unmounts the component and returns the operations that took the tree down. */
	unmount(): string;
}

/** Options for createNativeApp. Experimental. */
export interface NativeAppOptions {
	/** The tag of the root element the component mounts into. Default: body. */
	root?: string;
	/** Where to install the app. Default: globalThis.app, which the host looks up. */
	global?: string;
}

/**
 * Installs the functions the native host calls (globalThis.app by default)
 * for the component and returns them. Experimental.
 */
export function createNativeApp(App: Component<any>, options: NativeAppOptions = {}): NativeApp {
	let inst: ReturnType<typeof mount> | undefined;
	const app: NativeApp = {
		mount(props) {
			const root = renderer.createElement(options.root ?? 'body');
			inst = mount(App, { target: root, renderer, props: props ? JSON.parse(props) : {} });
			flushSync();
			return JSON.stringify({ root: root.id, ops: drain() });
		},
		event(id, type, detail) {
			dispatch(id, type, detail ? JSON.parse(detail) : undefined);
			flushSync();
			return JSON.stringify(drain());
		},
		unmount() {
			if (inst) unmount(inst);
			inst = undefined;
			flushSync();
			return JSON.stringify(drain());
		},
	};
	(globalThis as Record<string, unknown>)[options.global ?? 'app'] = app;
	return app;
}
