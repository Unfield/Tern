import { describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which a
// test of the nodes doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import renderer, { dispatch, drain, NativeNode, screenRoot } from './renderer.js';
import './web.js';
import './webapis.js';
import { cloneJSON, FrameWindow, targetOrigin } from './frames.js';

(globalThis as Record<string, unknown>).__tern_host = (kind: string) => (kind === 'base' ? 'https://app.example' : kind === 'env' ? JSON.stringify({ languages: ['en-US'], online: true }) : undefined);

const g = globalThis as unknown as {
	addEventListener(t: string, f: (e: Record<string, unknown>) => void): void;
	removeEventListener(t: string, f: (e: Record<string, unknown>) => void): void;
	location: { origin: string };
};

function frame(): { root: NativeNode; iframe: NativeNode } {
	const r = renderer as unknown as { createElement(t: string): NativeNode; insert(p: NativeNode, n: NativeNode, a: NativeNode | null): void };
	const root = r.createElement('body');
	screenRoot(root, true);
	const iframe = r.createElement('iframe');
	r.insert(root, iframe, null);
	drain();
	return { root, iframe };
}

describe('iframe', () => {
	it('has a contentWindow while connected, the same each time', () => {
		const { root, iframe } = frame();
		const w = iframe.contentWindow;
		expect(w).toBeInstanceOf(FrameWindow);
		expect(iframe.contentWindow).toBe(w);
		expect(iframe.contentDocument).toBeNull();
		expect(new NativeNode('element', 'div').contentWindow).toBeNull();
		screenRoot(root, false);
		expect(iframe.contentWindow).toBeNull();
	});

	it('posts to the page as operation 27, with the target origin resolved', () => {
		const { iframe } = frame();
		const w = iframe.contentWindow as FrameWindow;
		expect(g.location.origin).toBe('https://app.example');
		w.postMessage({ text: 'hi', n: [1, 2] }, 'https://call.example/room?x=1');
		w.postMessage('plain', '*');
		w.postMessage(null, '/');
		w.postMessage(undefined, { targetOrigin: '*' });
		expect(drain()).toEqual([
			27, iframe.id, 'https://call.example', '{"data":{"text":"hi","n":[1,2]},"origin":"https://app.example"}',
			27, iframe.id, '*', '{"data":"plain","origin":"https://app.example"}',
			27, iframe.id, 'https://app.example', '{"data":null,"origin":"https://app.example"}',
			27, iframe.id, '*', '{"data":null,"origin":"https://app.example"}',
		]);
	});

	it('refuses what a browser refuses', () => {
		const { iframe } = frame();
		const w = iframe.contentWindow as FrameWindow;
		expect(() => w.postMessage('x', 'call.example')).toThrow(expect.objectContaining({ name: 'SyntaxError' }));
		expect(() => w.postMessage({ f() {} }, '*')).toThrow(expect.objectContaining({ name: 'DataCloneError' }));
		expect(drain()).toEqual([]);
		expect(targetOrigin('/', 'https://a.example')).toBe('https://a.example');
		expect(cloneJSON([1, 'a', { b: true }])).toBe('{"d":[1,"a",{"b":true}]}');
	});

	it("fires the page's messages on window, with the iframe's window as their source", () => {
		const { iframe } = frame();
		const got: Record<string, unknown>[] = [];
		const listen = (e: Record<string, unknown>) => got.push(e);
		g.addEventListener('message', listen);
		dispatch(iframe.id, 'tern:message', { data: { text: 'ready' }, origin: 'https://call.example', target: '*' });
		dispatch(iframe.id, 'tern:message', { data: 'mine', origin: 'https://call.example', target: 'https://app.example/x' });
		// Meant for another parent: dropped, as a browser does.
		dispatch(iframe.id, 'tern:message', { data: 'secret', origin: 'https://call.example', target: 'https://other.example' });
		dispatch(iframe.id, 'tern:message', { data: 'same', origin: 'https://call.example', target: '/' });
		g.removeEventListener('message', listen);
		expect(got.map((e) => e.data)).toEqual([{ text: 'ready' }, 'mine']);
		expect(got[0]!.type).toBe('message');
		expect(got[0]!.origin).toBe('https://call.example');
		expect(got[0]!.source).toBe(iframe.contentWindow);
	});
});
