import { describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which this
// test doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { toBase64 } from './blob.js';
import { Response as NResponse, fetch as nfetch, settleFetch } from './web.js';

const sent: string[] = [];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, arg: string) => {
	if (kind === 'http') sent.push(arg);
	return undefined;
};

const all = new Uint8Array(256).map((_, i) => i);

describe('fetch responses', () => {
	it('keeps every byte of a body that isn’t text', async () => {
		const r = new NResponse(all.slice(), { headers: [['content-type', 'application/octet-stream']] });
		const ab = await r.arrayBuffer();
		expect(new Uint8Array(ab)).toEqual(all);
		await expect(r.text()).rejects.toThrow(TypeError);
		expect(await new NResponse(all.slice()).bytes()).toEqual(all);
		const blob = await new NResponse(all.slice(), { headers: [['content-type', 'application/octet-stream']] }).blob();
		expect(blob.size).toBe(256);
		expect(blob.type).toBe('application/octet-stream');
		expect(new Uint8Array(await blob.arrayBuffer())).toEqual(all);
	});

	it('decodes UTF-8 for text, and encodes text for bytes', async () => {
		expect(await new NResponse(new TextEncoder().encode('Grüße €')).text()).toBe('Grüße €');
		expect(new Uint8Array(await new NResponse('Grüße').arrayBuffer())).toEqual(new TextEncoder().encode('Grüße'));
		expect(await new NResponse('{"a":1}').json()).toEqual({ a: 1 });
	});

	it('clones before reading', async () => {
		const r = new NResponse(all.slice());
		const c = r.clone();
		expect(new Uint8Array(await r.arrayBuffer())).toEqual(all);
		expect(new Uint8Array(await c.arrayBuffer())).toEqual(all);
		expect(() => r.clone()).toThrow(TypeError);
	});

	it('fetch gives the bytes the host sent as base64', async () => {
		const p = nfetch('https://example.test/blob');
		const req = JSON.parse(sent.at(-1)!);
		settleFetch({ k: 'http', id: req.id, status: 200, headers: [['content-type', 'application/octet-stream']], body64: toBase64(all) });
		const res = await p;
		expect(res.ok).toBe(true);
		expect(new Uint8Array(await res.arrayBuffer())).toEqual(all);
	});
});
