import { afterEach, describe, expect, it } from 'vitest';
import { isUnreachable, loadPage, settlePage } from './pages.js';

const g = globalThis as { __tern_host?: (kind: string, ...args: unknown[]) => unknown };
let asked: { id: number; url: string }[] = [];

function withHost() {
	asked = [];
	g.__tern_host = (kind, arg) => {
		if (kind === 'page') asked.push(JSON.parse(String(arg)));
		return null;
	};
}

afterEach(() => {
	delete g.__tern_host;
});

const json: [string, string][] = [['content-type', 'application/json']];

describe('loadPage', () => {
	it('resolves the payload with its first line, and streamed values as their lines come', async () => {
		withHost();
		const p = loadPage('http://x/__data.json');
		const { id, url } = asked[0]!;
		expect(url).toBe('http://x/__data.json');
		settlePage({ k: 'page', id, status: 200, headers: json, body: '{"type":"data","status":200,"deferred":true,"nodes":[{"a":{"__tern_deferred":1},"b":{"__tern_deferred":2}}]}\n' });
		const payload = await p;
		const node = payload.nodes![0] as { a: Promise<unknown>; b: Promise<unknown> };
		let a: unknown;
		void node.a.then((v) => (a = v));
		// The first value arrives in two pieces, before the response ends.
		settlePage({ k: 'page', id, body: '{"id":1,' });
		settlePage({ k: 'page', id, body: '"data":"first"}\n' });
		await Promise.resolve();
		expect(a).toBe('first');
		settlePage({ k: 'page', id, done: true });
		await expect(node.b).rejects.toThrow('did not send');
	});

	it('marks cached data with when it was fetched', async () => {
		withHost();
		const p = loadPage('http://x/__data.json');
		settlePage({ k: 'page', id: asked[0]!.id, status: 200, headers: json, body: '{"type":"data","status":200,"nodes":[]}', cached: 1234, done: true });
		expect((await p).cached).toBe(1234);
	});

	it('gives the error page when the server is unreachable and nothing is cached', async () => {
		withHost();
		const p = loadPage('http://x/__data.json');
		settlePage({ k: 'page', id: asked[0]!.id, error: 'connection refused', done: true });
		const payload = await p;
		expect(payload.status).toBe(503);
		expect(isUnreachable(payload)).toBe(true);
	});

	it('gives an error for a response that is not JSON', async () => {
		withHost();
		const p = loadPage('http://x/__data.json');
		settlePage({ k: 'page', id: asked[0]!.id, status: 500, headers: [['content-type', 'text/html']], body: '<h1>oops</h1>', done: true });
		const payload = await p;
		expect(payload).toMatchObject({ type: 'error', status: 500 });
		expect(isUnreachable(payload)).toBe(false);
	});

	it('gives the error page without a host', async () => {
		const payload = await loadPage('http://x/__data.json');
		expect(isUnreachable(payload)).toBe(true);
	});
});
