import { beforeEach, describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which a
// test of the nodes doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
const invalidated = vi.hoisted(() => ({ n: 0 }));
vi.mock('../runtime/router.svelte.js', () => ({ invalidateAll: async () => void invalidated.n++ }));
import { dispatch, drain, NativeNode, nodes } from './renderer.js';
import { Blob as NBlob, File as NFile, FileReader as NReader, createObjectURL, fromBase64, pickedFile, toBase64 } from './blob.js';
import { FormData as NFormData, fetch as nfetch } from './web.js';
import { GeolocationPositionError, PublicKeyCredential as NCredential, creationJSON, fileName, openFile, saveToPhotos, fileTexts, mediaChanged, nativeText, requestJSON, setOnline, settleDevice } from './webapis.js';
import { passkeysSupported, toBase64url } from '../runtime/passkeys.js';
import { configureI18n, i18n, setLocale, useLocaleSync } from '../runtime/i18n.svelte.js';

// A fake host: what package mobile answers through __tern_host.
const store = new Map<string, string>();
const files = new Map<string, string>();
let dark = false;
const calls: unknown[][] = [];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, ...args: unknown[]) => {
	calls.push([kind, ...args]);
	switch (kind) {
		case 'env':
			return JSON.stringify({ languages: ['de-DE', 'en-US'], online: true, passkeys: true });
		case 'media':
			return args[0] === '(prefers-color-scheme: dark)' ? dark : args[0] === '(prefers-reduced-motion: reduce)';
		case 'storage': {
			const [, op, k, v] = args as string[];
			if (op === 'get') return store.get(k!);
			if (op === 'set') {
				if (String(v).length > 100) return false;
				store.set(k!, v!);
				return true;
			}
			if (op === 'remove') store.delete(k!);
			if (op === 'clear') store.clear();
			if (op === 'length') return store.size;
			if (op === 'key') return [...store.keys()][Number(k)];
			if (op === 'keys') return JSON.stringify([...store.keys()]);
			return undefined;
		}
		case 'file': {
			const [op, path] = args as string[];
			if (op === 'share') return '/shared/' + path;
			const data = files.get(path!) ?? '';
			return op === 'text' ? data : toBase64(new TextEncoder().encode(data));
		}
		case 'http':
			return undefined;
		case 'language': {
			// Go's answer: the app's language first, Intl's locale with the phone's region.
			const tag = String(args[0]);
			const phone = ['de-DE', 'en-US'];
			return JSON.stringify({ languages: tag ? [tag, ...phone.filter((l) => l !== tag)] : phone, online: true, passkeys: true, locale: tag ? `${tag}-DE` : 'de-DE' });
		}
	}
	return undefined;
};

const g = globalThis as unknown as {
	navigator: Navigator & Record<string, unknown>;
	localStorage: Storage & Record<string, unknown>;
	matchMedia(q: string): MediaQueryList;
	addEventListener(t: string, f: (e: { type: string }) => void): void;
};

async function settle() {
	for (let i = 0; i < 10; i++) await Promise.resolve();
}

type Req = [number, string, string];

// The device requests recorded since the last call: [id, api, args]
// (typed as at least one, for destructuring).
function requests(): [Req, ...Req[]] {
	const flat = drain();
	const ARGS = [2, 2, 1, 1, 3, 1, 2, 3, 2, 2, 2, 3, 1, 2, 1, 2, 2, 2, 1, 2, 1, 3];
	const out: [number, string, string][] = [];
	for (let i = 0; i < flat.length; ) {
		const k = flat[i] as number;
		if (k === 21) out.push([flat[i + 1] as number, flat[i + 2] as string, flat[i + 3] as string]);
		i += 1 + ARGS[k]!;
	}
	return out as [Req, ...Req[]];
}

const fix = { coords: { latitude: 52.52, longitude: 13.405, accuracy: 5, altitude: 34 }, timestamp: 1765900000000 };

describe('native web APIs', () => {
	beforeEach(() => {
		drain();
		calls.length = 0;
	});

	it('gets a position, and fails as the spec says', async () => {
		const got: unknown[] = [];
		g.navigator.geolocation.getCurrentPosition(
			(p) => got.push(p.coords.latitude, p.coords.altitudeAccuracy, p.timestamp),
			(e) => got.push(e.code),
			{ enableHighAccuracy: true },
		);
		const [[id, api, args]] = requests();
		expect(api).toBe('geo.get');
		expect(JSON.parse(args)).toEqual({ high: true, maxAge: 0 });
		settleDevice(id, JSON.stringify({ value: fix }));
		await settle();
		expect(got).toEqual([52.52, null, fix.timestamp]);

		// A recent position is reused with maximumAge.
		got.length = 0;
		vi.useFakeTimers();
		try {
			vi.setSystemTime(fix.timestamp + 1000);
			g.navigator.geolocation.getCurrentPosition((p) => got.push(p.coords.longitude), null, { maximumAge: 60000 });
		} finally {
			vi.useRealTimers();
		}
		expect(requests()).toEqual([]);

		g.navigator.geolocation.getCurrentPosition(
			() => got.push('ok'),
			(e) => got.push(e.code, e instanceof GeolocationPositionError, e.PERMISSION_DENIED),
		);
		const [[id2]] = requests();
		settleDevice(id2, JSON.stringify({ error: 'GeolocationPositionError', code: 1, message: 'denied' }));
		await settle();
		expect(got).toContain(1);
		expect(got).toContain(true);
	});

	it('watches positions until cleared', async () => {
		const seen: number[] = [];
		const id = g.navigator.geolocation.watchPosition((p) => seen.push(p.coords.latitude));
		const [[rid, api]] = requests();
		expect([rid, api]).toEqual([id, 'geo.watch']);
		settleDevice(id, JSON.stringify({ value: fix }));
		settleDevice(id, JSON.stringify({ value: { ...fix, coords: { ...fix.coords, latitude: 48.1 } } }));
		expect(seen).toEqual([52.52, 48.1]);
		g.navigator.geolocation.clearWatch(id);
		expect(requests()).toEqual([[id, 'geo.stop', '']]);
		settleDevice(id, JSON.stringify({ value: fix }));
		expect(seen).toHaveLength(2);
	});

	it('writes and reads the clipboard, and shares', async () => {
		const w = g.navigator.clipboard.writeText('Hallo');
		const [[id, api, args]] = requests();
		expect([api, JSON.parse(args)]).toEqual(['clip.write', { text: 'Hallo' }]);
		settleDevice(id, '{}');
		await expect(w).resolves.toBeUndefined();

		const r = g.navigator.clipboard.readText();
		settleDevice(requests()[0]![0], JSON.stringify({ value: 'kopiert' }));
		await expect(r).resolves.toBe('kopiert');

		// read and write: ClipboardItems of text/plain, through the same requests.
		const CI = (g as unknown as { ClipboardItem: { new (i: Record<string, unknown>): { types: string[]; getType(t: string): Promise<Blob> }; supports(t: string): boolean } }).ClipboardItem;
		expect(CI.supports('text/plain')).toBe(true);
		expect(CI.supports('image/png')).toBe(false);
		const rd = (g.navigator.clipboard as unknown as { read(): Promise<{ types: string[]; getType(t: string): Promise<Blob> }[]> }).read();
		await settle();
		settleDevice(requests()[0]![0], JSON.stringify({ value: 'gelesen' }));
		const items = await rd;
		expect(items.map((i) => i.types)).toEqual([['text/plain']]);
		await expect((await items[0]!.getType('text/plain')).text()).resolves.toBe('gelesen');
		const wr = (g.navigator.clipboard as unknown as { write(i: unknown[]): Promise<void> }).write([new CI({ 'text/plain': Promise.resolve('geschrieben') })]);
		await settle();
		const [[wid, wapi, wargs]] = requests();
		expect([wapi, JSON.parse(wargs)]).toEqual(['clip.write', { text: 'geschrieben' }]);
		settleDevice(wid, '{}');
		await expect(wr).resolves.toBeUndefined();
		await expect((g.navigator.clipboard as unknown as { write(i: unknown[]): Promise<void> }).write([new CI({ 'image/png': new Blob([]) })])).rejects.toMatchObject({ name: 'NotAllowedError' });

		expect(g.navigator.canShare({ url: 'https://tern.land' })).toBe(true);
		expect(g.navigator.canShare({})).toBe(false);
		await expect(g.navigator.share({})).rejects.toThrow(TypeError);
		const s = g.navigator.share({ title: 'Tern', url: '/docs' });
		const [[sid, sapi, sargs]] = requests();
		expect(sapi).toBe('share');
		expect(JSON.parse(sargs)).toEqual({ title: 'Tern', text: '', url: 'http://localhost/docs', files: [] });
		settleDevice(sid, JSON.stringify({ error: 'AbortError', message: 'Share canceled' }));
		await expect(s).rejects.toMatchObject({ name: 'AbortError' });
	});

	it('shares files: picked ones from disk, made ones written by Go', async () => {
		const made = new NFile(['a,b\n1,2\n'], 'table.csv', { type: 'text/csv' });
		const picked = pickedFile({ path: '/cache/tern-files/IMG_1.jpg', name: 'IMG_1.jpg', type: 'image/jpeg', size: 1234 });
		const files = [made, picked] as unknown as File[];
		expect(g.navigator.canShare({ files })).toBe(true);
		expect(g.navigator.canShare({ files: ['not a file'] as unknown as File[] })).toBe(false);
		expect(g.navigator.canShare({ files: [] })).toBe(false);
		calls.length = 0;
		const s = g.navigator.share({ files, title: 'Export' });
		const shares = calls.filter((c) => c[0] === 'file' && c[1] === 'share');
		expect(shares).toEqual([
			['file', 'share', 'table.csv', '', toBase64(new TextEncoder().encode('a,b\n1,2\n'))],
			['file', 'share', 'IMG_1.jpg', '/cache/tern-files/IMG_1.jpg', ''],
		]);
		const [[sid, sapi, sargs]] = requests();
		expect(sapi).toBe('share');
		expect(JSON.parse(sargs).files).toEqual([
			{ path: '/shared/table.csv', name: 'table.csv', type: 'text/csv' },
			{ path: '/shared/IMG_1.jpg', name: 'IMG_1.jpg', type: 'image/jpeg' },
		]);
		settleDevice(sid, JSON.stringify({ value: null }));
		await expect(s).resolves.toBeUndefined();
		await expect(g.navigator.share({ files: [{ name: 'x' }] as unknown as File[] })).rejects.toMatchObject({ name: 'NotAllowedError' });
	});

	it('opens files: written to disk as for a share, then file.open', async () => {
		calls.length = 0;
		// A file made in memory, under another name.
		const o = openFile(new NFile(['a,b\n'], 'x.csv', { type: 'text/csv' }) as unknown as Blob, { name: 'teams.csv' });
		await settle();
		expect(calls.filter((c) => c[0] === 'file')).toEqual([['file', 'share', 'teams.csv', '', toBase64(new TextEncoder().encode('a,b\n'))]]);
		const [[id, api, args]] = requests();
		expect([api, JSON.parse(args)]).toEqual(['file.open', { path: '/shared/teams.csv', name: 'teams.csv', type: 'text/csv' }]);
		// One at a time.
		await expect(openFile(new NBlob(['x']) as unknown as Blob)).rejects.toMatchObject({ name: 'InvalidStateError' });
		settleDevice(id, JSON.stringify({ value: null }));
		await expect(o).resolves.toBeUndefined();

		// A picked file is copied by Go, not read into memory; its object URL works too.
		const picked = pickedFile({ path: '/cache/tern-files/IMG_1.jpg', name: 'IMG_1.jpg', type: 'image/jpeg', size: 1234 });
		for (const src of [picked, createObjectURL(picked)]) {
			calls.length = 0;
			const p = openFile(src as unknown as Blob);
			await settle();
			expect(calls.filter((c) => c[0] === 'file')).toEqual([['file', 'share', 'IMG_1.jpg', '/cache/tern-files/IMG_1.jpg', '']]);
			const [[pid, , pargs]] = requests();
			expect(JSON.parse(pargs)).toMatchObject({ path: '/shared/IMG_1.jpg', name: 'IMG_1.jpg' });
			settleDevice(pid, JSON.stringify({ value: null }));
			await p;
		}

		// A blob's data: URL, with a name; the host's error rejects.
		calls.length = 0;
		const d = openFile(createObjectURL(new NBlob(['%PDF'], { type: 'application/pdf' })), { name: 'a.pdf' });
		await settle();
		expect(calls.filter((c) => c[0] === 'file')).toEqual([['file', 'share', 'a.pdf', '', toBase64(new TextEncoder().encode('%PDF'))]]);
		const [[did, , dargs]] = requests();
		expect(JSON.parse(dargs).type).toBe('application/pdf');
		settleDevice(did, JSON.stringify({ error: 'NotSupportedError', message: 'No app opens this file' }));
		await expect(d).rejects.toMatchObject({ name: 'NotSupportedError' });
	});

	it('saves to Photos from a Blob, a File, an object URL, a data: URL and a URL, each with an extension', async () => {
		const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3]);
		const blob = new NBlob([jpeg], { type: 'image/jpeg' });
		const save = async (src: unknown, options?: { name?: string }) => {
			calls.length = 0;
			const p = saveToPhotos(src as Blob, options);
			for (let i = 0; i < 5; i++) await settle();
			const shared = calls.filter((c) => c[0] === 'file');
			const [[id, api, args]] = requests();
			settleDevice(id, JSON.stringify({ value: null }));
			await p;
			return { api, args: JSON.parse(args), shared };
		};
		// A Blob has no name: the file is named for its type, as Photos needs.
		let r = await save(blob);
		expect(r.api).toBe('file.photos');
		expect(r.args).toEqual({ path: '/shared/image.jpg', name: 'image.jpg', type: 'image/jpeg' });
		expect(r.shared).toEqual([['file', 'share', 'image.jpg', '', toBase64(jpeg)]]);
		// A File keeps its name; one without an extension gets one.
		r = await save(new NFile([jpeg], 'IMG_7.JPG', { type: 'image/jpeg' }));
		expect(r.args.name).toBe('IMG_7.JPG');
		r = await save(new NFile([jpeg], 'waterfall', { type: 'image/jpeg' }));
		expect(r.args.name).toBe('waterfall.jpg');
		// An object URL (a data: URL in Tern Native) and a data: URL: the
		// bytes and type from the URL, no name from its base64.
		for (const url of [createObjectURL(blob), 'data:image/jpeg;base64,' + toBase64(jpeg)]) {
			r = await save(url);
			expect(r.args).toEqual({ path: '/shared/image.jpg', name: 'image.jpg', type: 'image/jpeg' });
			expect(r.shared).toEqual([['file', 'share', 'image.jpg', '', toBase64(jpeg)]]);
		}
		r = await save(createObjectURL(blob), { name: 'sunset.jpg' });
		expect(r.args.name).toBe('sunset.jpg');
		// No image or video: rejected before the host.
		await expect(saveToPhotos(new NBlob(['x'], { type: 'text/plain' }) as unknown as Blob)).rejects.toMatchObject({ name: 'NotSupportedError' });
		// A blob: URL, which only a browser makes, is a network error.
		await expect(saveToPhotos('blob:http://localhost/1234')).rejects.toMatchObject({ name: 'NetworkError' });
	});

	it('names files for their types', () => {
		expect(fileName('', 'image/jpeg')).toBe('image.jpg');
		expect(fileName('', 'video/quicktime')).toBe('video.mov');
		expect(fileName('photo', 'image/png;charset=x')).toBe('photo.png');
		expect(fileName('a.heic', 'image/jpeg')).toBe('a.heic');
		expect(fileName('', 'application/x-unknown')).toBe('file');
		expect(fileName('notes', '')).toBe('notes');
	});

	it('keeps localStorage through the host', () => {
		g.localStorage.clear();
		g.localStorage.setItem('count', 3 as unknown as string);
		expect(g.localStorage.getItem('count')).toBe('3');
		expect(g.localStorage.getItem('nothing')).toBeNull();
		g.localStorage.theme = 'dark';
		expect(g.localStorage.theme).toBe('dark');
		expect(g.localStorage.length).toBe(2);
		expect(Object.keys(g.localStorage)).toEqual(['count', 'theme']);
		expect(() => g.localStorage.setItem('big', 'x'.repeat(200))).toThrow(expect.objectContaining({ name: 'QuotaExceededError' }));
		g.localStorage.removeItem('count');
		expect(g.localStorage.key(0)).toBe('theme');
		expect(calls.every((c) => c[0] !== 'storage' || c[1] === 'local')).toBe(true);
	});

	it('answers matchMedia and tells about changes; navigator and online events', () => {
		expect(g.matchMedia('(prefers-reduced-motion: reduce)').matches).toBe(true);
		const q = g.matchMedia('(prefers-color-scheme: dark)');
		const changes: boolean[] = [];
		q.addEventListener('change', (e) => changes.push(e.matches));
		dark = true;
		mediaChanged();
		mediaChanged();
		expect(changes).toEqual([true]);

		expect(g.navigator.language).toBe('de-DE');
		expect(g.navigator.languages).toEqual(['de-DE', 'en-US']);
		expect(g.navigator.onLine).toBe(true);
		const events: string[] = [];
		g.addEventListener('offline', (e) => events.push(e.type));
		g.addEventListener('online', (e) => events.push(e.type));
		setOnline(false);
		expect(g.navigator.onLine).toBe(false);
		setOnline(true);
		expect(events).toEqual(['offline', 'online']);
	});

	it('picks files for an input: change fires, the files upload as multipart', async () => {
		files.set('/tmp/tern/IMG_1.jpg', 'JPEG');
		const form = new NativeNode('element', 'form');
		const input = new NativeNode('element', 'input');
		const label = new NativeNode('element', 'label');
		const text = new NativeNode('text');
		for (const n of [form, input, label]) nodes.set(n.id, n);
		input.attrs = { type: 'file', name: 'photo', accept: 'image/*', capture: '' };
		label.first = label.last = text;
		text.parent = label;
		label.attrs = { for: 'pic' };
		input.attrs.id = 'pic';
		input.parent = form;
		form.first = form.last = input;
		const seen: string[] = [];
		input.addEventListener('change', (e) => seen.push(e.type + ':' + ((e.target as NativeNode).files?.length ?? 0)));
		input.addEventListener('cancel', (e) => seen.push(e.type));
		drain();

		dispatch(input.id, 'click');
		const [[id, api, args]] = requests();
		expect(api).toBe('file.pick');
		// The menu's texts in the phone's language (de-DE): the app has no src/locales.
		expect(JSON.parse(args)).toEqual({
			accept: 'image/*',
			multiple: false,
			capture: 'environment',
			labels: { library: 'Fotomediathek', camera: 'Foto aufnehmen', cameraVideo: 'Foto oder Video aufnehmen', files: 'Datei auswählen', cancel: 'Abbrechen' },
			anchor: [input.id],
		});
		settleDevice(id, JSON.stringify({ value: [{ path: '/tmp/tern/IMG_1.jpg', name: 'IMG_1.jpg', type: 'image/jpeg', size: 4 }] }));
		await settle();
		expect(seen).toEqual(['change:1']);
		expect(drain()).toEqual(expect.arrayContaining([7, input.id, 'value', 'C:\\fakepath\\IMG_1.jpg']));
		const file = input.files![0] as NFile;
		expect([file.name, file.type, file.size]).toEqual(['IMG_1.jpg', 'image/jpeg', 4]);
		expect(await file.text()).toBe('JPEG');
		expect(new Uint8Array(await file.arrayBuffer())).toEqual(new TextEncoder().encode('JPEG'));
		expect(createObjectURL(file)).toBe('file:///tmp/tern/IMG_1.jpg');

		// The picker canceled: cancel fires. (Not connected: byId finds nothing,
		// so the label is tested with the input inside it.)
		dispatch(input.id, 'click');
		settleDevice(requests()[0]![0], JSON.stringify({ value: [] }));
		await settle();
		expect(seen).toEqual(['change:1', 'cancel']);

		const fd = new NFormData(form);
		fd.append('note', new NBlob(['hallo'], { type: 'text/plain' }), 'note.txt');
		fd.append('title', 'Urlaub');
		expect(fd.hasFiles()).toBe(true);
		calls.length = 0;
		void nfetch('/upload', { method: 'POST', body: fd as never });
		const http = calls.find((c) => c[0] === 'http')!;
		const req = JSON.parse(http[1] as string);
		expect(req.body).toBeUndefined();
		expect(req.form).toEqual([
			{ name: 'photo', filename: 'IMG_1.jpg', type: 'image/jpeg', path: '/tmp/tern/IMG_1.jpg' },
			{ name: 'note', filename: 'note.txt', type: 'text/plain', data: toBase64(new TextEncoder().encode('hallo')) },
			{ name: 'title', value: 'Urlaub' },
		]);
		expect(req.headers.find((h: string[]) => h[0] === 'content-type')).toBeUndefined();
	});

	it('opens the picker from a label around the input', async () => {
		const label = new NativeNode('element', 'label');
		const span = new NativeNode('element', 'span');
		const input = new NativeNode('element', 'input');
		for (const n of [label, span, input]) nodes.set(n.id, n);
		input.attrs = { type: 'file', multiple: '' };
		label.first = span;
		span.next = input;
		label.last = input;
		span.parent = input.parent = label;
		drain();
		dispatch(span.id, 'click');
		const [[id, api, args]] = requests();
		expect(api).toBe('file.pick');
		// The menu shows from the input, else from the span tapped or its label.
		expect(JSON.parse(args)).toMatchObject({ accept: '', multiple: true, capture: null, anchor: [input.id, span.id, label.id] });

		// Two files: the input shows their count, in the phone's language (de-DE).
		const two = [1, 2].map((i) => ({ path: `/tmp/tern/f${i}.txt`, name: `f${i}.txt`, type: 'text/plain', size: 1 }));
		settleDevice(id, JSON.stringify({ value: two }));
		await settle();
		expect(drain()).toEqual(expect.arrayContaining([7, input.id, 'tern-files', '2 Dateien']));
	});

	it("gives Go the file input's Choose File text once", () => {
		drain();
		fileTexts();
		const ops = drain();
		expect(ops.slice(-2)).toEqual(['tern-file-choose', 'Datei auswählen']);
		fileTexts();
		expect(drain()).toEqual([]);
	});

	it('makes blobs, files and data URLs; FileReader reads them', async () => {
		const bytes = new Uint8Array([0, 1, 2, 250, 251, 252, 253]);
		for (let n = 0; n <= bytes.length; n++) {
			const b = bytes.slice(0, n);
			expect(fromBase64(toBase64(b))).toEqual(b);
			expect(toBase64(b)).toBe(Buffer.from(b).toString('base64'));
		}
		const b = new NBlob(['héllo ', new Uint8Array([33])], { type: 'Text/Plain' });
		expect(b.type).toBe('text/plain');
		expect(b.size).toBe(8);
		expect(await b.text()).toBe('héllo !');
		expect(await b.slice(-1).text()).toBe('!');
		expect(createObjectURL(b)).toBe('data:text/plain;base64,' + Buffer.from('héllo !').toString('base64'));
		const r = new NReader();
		const done = new Promise<void>((ok) => (r.onload = () => ok()));
		r.readAsDataURL(pickedFile({ path: '/tmp/tern/IMG_1.jpg', name: 'IMG_1.jpg', type: 'image/jpeg', size: 4 }));
		await done;
		expect(r.result).toBe('data:image/jpeg;base64,' + Buffer.from('JPEG').toString('base64'));
	});
});

describe('window', () => {
	it('is the global object, with its event methods, as in a browser', () => {
		const g = globalThis as unknown as { window: unknown; self: unknown };
		expect(g.window).toBe(globalThis);
		expect(g.self).toBe(globalThis);
		let heard = 0;
		const f = () => heard++;
		window.addEventListener('online', f);
		setOnline(false);
		setOnline(true);
		window.removeEventListener('online', f);
		expect(heard).toBe(1);
	});

	it('makes passkeys through the host: options as JSON, the credential with ArrayBuffers', async () => {
		expect(passkeysSupported()).toBe(true);
		await expect(NCredential.isUserVerifyingPlatformAuthenticatorAvailable()).resolves.toBe(true);
		const bytes = (...b: number[]) => new Uint8Array(b);
		const made = g.navigator.credentials.create({
			publicKey: {
				rp: { id: 'example.com', name: 'Example' },
				user: { id: bytes(49, 50), name: 'a@example.com', displayName: 'Ann' },
				challenge: bytes(251, 255, 0),
				pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
				excludeCredentials: [{ type: 'public-key', id: bytes(1, 2, 3) }],
				authenticatorSelection: { residentKey: 'required', userVerification: 'preferred' },
				attestation: 'none',
				timeout: 300000,
			},
		});
		const [[id, api, args]] = requests();
		expect(api).toBe('passkey.create');
		expect(JSON.parse(args)).toEqual({
			rp: { id: 'example.com', name: 'Example' },
			user: { id: 'MTI', name: 'a@example.com', displayName: 'Ann' },
			challenge: '-_8A',
			pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
			excludeCredentials: [{ type: 'public-key', id: 'AQID' }],
			authenticatorSelection: { residentKey: 'required', userVerification: 'preferred' },
			attestation: 'none',
			timeout: 300000,
		});
		const clientData = new TextEncoder().encode('{"type":"webauthn.create"}');
		settleDevice(
			id,
			JSON.stringify({
				value: { id: 'AQID', rawId: 'AQID', type: 'public-key', response: { clientDataJSON: toBase64url(clientData), attestationObject: 'o2NmbXQ', transports: ['internal'] } },
			}),
		);
		const cred = (await made) as unknown as {
			id: string;
			rawId: ArrayBuffer;
			response: { clientDataJSON: ArrayBuffer; attestationObject: ArrayBuffer; getTransports(): string[] };
		};
		expect(cred.id).toBe('AQID');
		expect([...new Uint8Array(cred.rawId)]).toEqual([1, 2, 3]);
		expect(new TextDecoder().decode(cred.response.clientDataJSON)).toBe('{"type":"webauthn.create"}');
		expect(toBase64url(cred.response.attestationObject)).toBe('o2NmbXQ');
		expect(cred.response.getTransports()).toEqual(['internal']);

		// Signing in: rpId defaults to the server's host.
		const got = g.navigator.credentials.get({ publicKey: { challenge: bytes(9), userVerification: 'required' } });
		const [[gid, gapi, gargs]] = requests();
		expect(gapi).toBe('passkey.get');
		expect(JSON.parse(gargs)).toMatchObject({ challenge: 'CQ', allowCredentials: [], userVerification: 'required' });
		expect(typeof JSON.parse(gargs).rpId).toBe('string');
		settleDevice(gid, JSON.stringify({ error: 'NotAllowedError', message: 'The user cancelled the passkey request' }));
		await expect(got).rejects.toMatchObject({ name: 'NotAllowedError' });

		const asserted = g.navigator.credentials.get({ publicKey: { challenge: bytes(9), rpId: 'example.com' } });
		const [[aid]] = requests();
		settleDevice(aid, JSON.stringify({ value: { id: 'AQID', type: 'public-key', response: { clientDataJSON: 'e30', authenticatorData: 'AAAA', signature: 'MEU', userHandle: 'MTI' } } }));
		const a = (await asserted) as unknown as { response: { userHandle: ArrayBuffer; signature: ArrayBuffer } };
		expect(new TextDecoder().decode(a.response.userHandle)).toBe('12');
		expect(toBase64url(a.response.signature)).toBe('MEU');

		await expect(g.navigator.credentials.get({} as CredentialRequestOptions)).rejects.toMatchObject({ name: 'NotSupportedError' });
		expect(creationJSON({ rp: { name: 'x' }, user: { id: bytes(1) }, challenge: bytes(2) }).rp).toHaveProperty('id');
		expect(requestJSON({ challenge: bytes(2), allowCredentials: [{ type: 'public-key', id: bytes(7) }] }).allowCredentials).toEqual([{ type: 'public-key', id: 'Bw' }]);
	});
});

describe('setLocale', () => {
	it("makes a language the app's: navigator, Tern's texts, the host's sheets, then the phone's again", async () => {
		drain();
		const before = invalidated.n;
		const done = setLocale('en');
		await settle();
		expect(calls).toContainEqual(['language', 'en']);
		expect(g.navigator.language).toBe('en');
		expect(g.navigator.languages).toEqual(['en', 'de-DE', 'en-US']);
		const [[id, api, arg]] = requests();
		expect(api).toBe('locale.set');
		expect(JSON.parse(arg)).toEqual({ locale: 'en' });
		settleDevice(id, JSON.stringify({ value: null }));
		await done;
		expect(nativeText('tern.native.file.cancel')).toBe('Cancel');
		expect(invalidated.n).toBe(before + 1);

		const back = setLocale('');
		await settle();
		const [[id2, , arg2]] = requests();
		expect(JSON.parse(arg2)).toEqual({ locale: '' });
		settleDevice(id2, JSON.stringify({ error: 'NotSupportedError', message: 'old host' }));
		await back;
		expect(g.navigator.language).toBe('de-DE');
		expect(nativeText('tern.native.file.cancel')).toBe('Abbrechen');
	});

});

// Last: it leaves a locale set.
describe('nativeText', () => {
	it("follows the phone's languages without src/locales, the app's locale with them", () => {
		expect(nativeText('tern.native.file.files')).toBe('Datei auswählen');
		configureI18n({ defaultLocale: 'en', locales: ['en', 'fr'], messages: { en: {}, fr: { tern: { native: { file: { files: 'Choisir un fichier' } } } } } });
		useLocaleSync('en');
		expect(nativeText('tern.native.file.files')).toBe('Choose File');
		useLocaleSync('fr');
		expect(nativeText('tern.native.file.files')).toBe('Choisir un fichier');
		configureI18n(null);
	});
});

describe('window hears what bubbled', () => {
	it("sends key events on to window's listeners after the document's", () => {
		const box = new NativeNode('element', 'div');
		nodes.set(box.id, box);
		const heard: string[] = [];
		const g = globalThis as unknown as {
			addEventListener(t: string, f: (e: { key: string; currentTarget: unknown }) => void): void;
			removeEventListener(t: string, f: unknown): void;
		};
		const onWindow = (e: { key: string; currentTarget: unknown }) => heard.push(`window ${e.key} ${e.currentTarget === globalThis}`);
		g.addEventListener('keydown', onWindow);
		box.addEventListener('keydown', (e) => heard.push(`box ${(e as unknown as { key: string }).key}`));
		dispatch(box.id, 'keydown', { key: 'k', metaKey: true });
		g.removeEventListener('keydown', onWindow);
		expect(heard).toEqual(['box k', 'window k true']);
	});
});

// After nativeText's, as it leaves a locale set too.
describe('setLocale with src/locales', () => {
	it('switches src/locales at once, to the closest locale the app has', async () => {
		configureI18n({ defaultLocale: 'en', locales: ['en', 'de'], messages: { en: { hi: 'Hello' }, de: { hi: 'Hallo' } } });
		useLocaleSync('de');
		const done = setLocale('en-GB');
		await settle();
		const [[id]] = requests();
		settleDevice(id, JSON.stringify({ value: null }));
		await done;
		expect(i18n.locale).toBe('en');
		const back = setLocale('');
		await settle();
		const [[id2]] = requests();
		settleDevice(id2, JSON.stringify({ value: null }));
		await back;
		expect(i18n.locale).toBe('de');
		configureI18n(null);
	});
});
