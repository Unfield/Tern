import { describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which this
// test doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { Blob as NBlob, createObjectURL, pickedFile, toBase64 } from './blob.js';
import { Response as NResponse, fetch as nfetch, settleFetch } from './web.js';

const sent: string[] = [];
const read: string[] = [];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, arg: string, path: string) => {
	if (kind === 'http') sent.push(arg);
	if (kind === 'file' && arg === 'read') {
		read.push(path);
		return toBase64(new Uint8Array(256).map((_, i) => i));
	}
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

	it('reads data: URLs and object URLs without the host', async () => {
		const before = sent.length;
		const url = createObjectURL(new NBlob([all], { type: 'image/png' }));
		const r = await nfetch(url);
		expect(r.ok).toBe(true);
		expect(r.headers.get('content-type')).toBe('image/png');
		const b = await r.blob();
		expect(b.type).toBe('image/png');
		expect(new Uint8Array(await b.arrayBuffer())).toEqual(all);
		expect(new Uint8Array(await (await nfetch(url)).arrayBuffer())).toEqual(all);
		// Percent-encoded: bytes, and text/plain by default.
		const t = await nfetch('data:,Gr%C3%BC%C3%9Fe%20%E2%82%AC');
		expect(t.headers.get('content-type')).toBe('text/plain;charset=US-ASCII');
		expect(await t.text()).toBe('Grüße €');
		expect(await (await nfetch('data:application/json;base64,eyJhIjoxfQ==')).json()).toEqual({ a: 1 });
		expect(sent.length).toBe(before);
		await expect(nfetch('data:nocomma')).rejects.toThrow(TypeError);
		await expect(nfetch('blob:http://localhost/1')).rejects.toThrow(TypeError);
	});

	it('reads a picked file’s object URL through Go', async () => {
		const url = createObjectURL(pickedFile({ path: '/cache/tern-files/a b.bin', name: 'a b.bin', type: '', size: 256 }));
		expect(url).toBe('file:///cache/tern-files/a%20b.bin');
		const r = await nfetch(url);
		expect(read.at(-1)).toBe('/cache/tern-files/a b.bin');
		expect(new Uint8Array(await r.arrayBuffer())).toEqual(all);
	});
});
