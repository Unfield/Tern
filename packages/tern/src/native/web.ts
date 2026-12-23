// Experimental: part of Tern Native.
//
// The web APIs a Tern app's client code uses that the native engines
// don't have: fetch (Headers, Request, Response) and FormData, sent
// through the host, which makes the request with Go's net/http and the
// app's cookie jar; location, for the page the app shows; history, for
// the app's stacks of screens; and a small
// document. Evaluated after timers.ts and before the server's polyfills
// (URL, TextEncoder, AbortController, Intl, …).
import { host } from './timers.js';
import { activeElement, byId, createElement, documentListeners, documentNode, formControls, NativeNode, record, type NativeEvent } from './renderer.js';
import { Blob, File, fromBase64, toBase64 } from './blob.js';

type HeadersInit = Headers | Record<string, string> | Iterable<[string, string]> | [string, string][];

/** fetch's Headers: names are case-insensitive, values joined with ", ". */
export class Headers {
	#map = new Map<string, string>();

	constructor(init?: HeadersInit | null) {
		if (!init) return;
		if (init instanceof Headers) {
			init.forEach((v, k) => this.append(k, v));
		} else if (typeof (init as Iterable<[string, string]>)[Symbol.iterator] === 'function') {
			for (const [k, v] of init as Iterable<[string, string]>) this.append(k, v);
		} else {
			for (const [k, v] of Object.entries(init as Record<string, string>)) this.append(k, v);
		}
	}
	append(k: string, v: string): void {
		const key = String(k).toLowerCase();
		const old = this.#map.get(key);
		this.#map.set(key, old === undefined ? String(v) : `${old}, ${v}`);
	}
	set(k: string, v: string): void {
		this.#map.set(String(k).toLowerCase(), String(v));
	}
	get(k: string): string | null {
		return this.#map.get(String(k).toLowerCase()) ?? null;
	}
	has(k: string): boolean {
		return this.#map.has(String(k).toLowerCase());
	}
	delete(k: string): void {
		this.#map.delete(String(k).toLowerCase());
	}
	forEach(fn: (value: string, key: string, h: Headers) => void): void {
		for (const [k, v] of [...this.#map].sort()) fn(v, k, this);
	}
	*entries(): IterableIterator<[string, string]> {
		yield* [...this.#map].sort();
	}
	*keys(): IterableIterator<string> {
		for (const [k] of this.entries()) yield k;
	}
	*values(): IterableIterator<string> {
		for (const [, v] of this.entries()) yield v;
	}
	[Symbol.iterator](): IterableIterator<[string, string]> {
		return this.entries();
	}
	getSetCookie(): string[] {
		return [];
	}
}

/** A select's value when nothing set it: its selected option's, else its first's. */
function selectedValue(sel: NativeNode): string {
	const opts = sel.querySelectorAll('option');
	const o = opts.filter((x) => x.attrs.selected != null && x.attrs.selected !== false).pop() ?? opts[0];
	if (!o) return '';
	return o.attrs.value != null ? String(o.attrs.value) : o.textContent.trim();
}

type FormValue = string | File;

// A FormData value: a string, or a blob as a File (with a filename).
function formValue(v: unknown, filename?: string): FormValue {
	if (v instanceof Blob) {
		if (v instanceof File && filename === undefined) return v;
		const f = new File([], filename ?? (v instanceof File ? v.name : 'blob'), { type: v.type, lastModified: v instanceof File ? v.lastModified : undefined });
		f._data = v._data;
		f._path = v._path;
		f._size = v._size;
		return f;
	}
	return String(v);
}

/** A form's fields, or fields added by hand; a file input's files are Files. */
export class FormData {
	#list: [string, FormValue][] = [];

	constructor(form?: NativeNode | null, submitter?: NativeNode | null) {
		if (!form) return;
		// Its controls, with those outside it that name it (form="id").
		for (const el of formControls(form, 'input, textarea, select, button')) {
			const name = el.name;
			if (!name || el.disabled || el.closest('fieldset[disabled]')) continue;
			const tag = el.tag;
			const type = el.type;
			if (tag === 'button' || type === 'submit' || type === 'image' || type === 'reset' || type === 'button') {
				if (el === submitter) this.#list.push([name, el.value || String(el.attrs.value ?? '')]);
				continue;
			}
			if (type === 'checkbox' || type === 'radio') {
				if (el.checked) this.#list.push([name, el.attrs.value != null && el.attrs.value !== '' ? String(el.attrs.value) : 'on']);
				continue;
			}
			if (type === 'file') {
				// As browsers do: each file, or an empty one without a name.
				const files = (el.files ?? []) as File[];
				if (files.length === 0) this.#list.push([name, new File([], '', { type: 'application/octet-stream' })]);
				for (const f of files) this.#list.push([name, f]);
				continue;
			}
			if (tag === 'select' && el.hasAttribute('multiple')) {
				// Each selected option, as browsers post them.
				for (const o of el.selectedOptions) this.#list.push([name, o.value]);
				continue;
			}
			this.#list.push([name, tag === 'select' && !el.value ? selectedValue(el) : el.value]);
		}
	}
	append(k: string, v: unknown, filename?: string): void {
		this.#list.push([String(k), formValue(v, filename)]);
	}
	set(k: string, v: unknown, filename?: string): void {
		this.delete(k);
		this.append(k, v, filename);
	}
	get(k: string): FormValue | null {
		return this.#list.find(([n]) => n === k)?.[1] ?? null;
	}
	getAll(k: string): FormValue[] {
		return this.#list.filter(([n]) => n === k).map(([, v]) => v);
	}
	has(k: string): boolean {
		return this.#list.some(([n]) => n === k);
	}
	delete(k: string): void {
		this.#list = this.#list.filter(([n]) => n !== k);
	}
	forEach(fn: (value: FormValue, key: string, f: FormData) => void): void {
		for (const [k, v] of this.#list) fn(v, k, this);
	}
	*entries(): IterableIterator<[string, FormValue]> {
		yield* this.#list;
	}
	*keys(): IterableIterator<string> {
		for (const [k] of this.#list) yield k;
	}
	*values(): IterableIterator<FormValue> {
		for (const [, v] of this.#list) yield v;
	}
	[Symbol.iterator](): IterableIterator<[string, FormValue]> {
		return this.entries();
	}
	/** Whether a value is a file with a name or content (it is sent as multipart/form-data). Experimental. */
	hasFiles(): boolean {
		return this.#list.some(([, v]) => v instanceof File && (v.name !== '' || v.size > 0));
	}
}

type BodyInit = string | URLSearchParams | FormData | Blob | ArrayBuffer | ArrayBufferView | null | undefined;

// The body of a request, as the host sends it: text, a FormData with
// files as multipart/form-data parts (picked files streamed from disk),
// or bytes, as a file's path or base64.
interface WireBody {
	body?: string | null;
	form?: ({ name: string; value: string } | { name: string; filename: string; type: string; path?: string; data?: string })[];
	bodyPath?: string;
	body64?: string;
}

function wireBody(b: BodyInit, headers: Headers): WireBody {
	if (b == null) return { body: null };
	if (typeof b === 'string') {
		if (!headers.has('content-type')) headers.set('content-type', 'text/plain;charset=UTF-8');
		return { body: b };
	}
	if (b instanceof FormData && b.hasFiles()) {
		const form: NonNullable<WireBody['form']> = [];
		for (const [name, v] of b) {
			if (typeof v === 'string') form.push({ name, value: v });
			else if (v._path && !v._data) form.push({ name, filename: v.name, type: v.type, path: v._path });
			else form.push({ name, filename: v.name, type: v.type, data: toBase64(v._bytes()) });
		}
		headers.delete('content-type'); // the boundary is Go's
		return { form };
	}
	if (b instanceof URLSearchParams || b instanceof FormData) {
		const pairs = b instanceof FormData ? [...b].map(([k, v]) => [k, typeof v === 'string' ? v : v.name] as [string, string]) : b;
		if (!headers.has('content-type')) headers.set('content-type', 'application/x-www-form-urlencoded;charset=UTF-8');
		return { body: new URLSearchParams(pairs).toString() };
	}
	if (b instanceof Blob) {
		if (b.type && !headers.has('content-type')) headers.set('content-type', b.type);
		return b._path && !b._data ? { bodyPath: b._path } : { body64: toBase64(b._bytes()) };
	}
	if (b instanceof ArrayBuffer) return { body64: toBase64(new Uint8Array(b)) };
	if (ArrayBuffer.isView(b)) return { body64: toBase64(new Uint8Array(b.buffer, b.byteOffset, b.byteLength)) };
	return { body: String(b) };
}

interface RequestInit {
	method?: string;
	headers?: HeadersInit;
	body?: BodyInit;
	redirect?: 'follow' | 'manual' | 'error';
	signal?: AbortSignal | null;
	credentials?: string;
	cache?: string;
	mode?: string;
	keepalive?: boolean;
}

/** fetch's Request, enough to pass one to fetch. */
export class Request {
	readonly url: string;
	readonly method: string;
	readonly headers: Headers;
	readonly body: BodyInit;
	readonly redirect: string;
	readonly signal: AbortSignal | null;
	constructor(input: string | URL | Request, init: RequestInit = {}) {
		const from = input instanceof Request ? input : null;
		// A data: URL is its own, without parsing megabytes of it.
		const href = String(input);
		this.url = from ? from.url : /^(data|blob):/i.test(href) ? href : resolve(href);
		this.method = (init.method ?? from?.method ?? 'GET').toUpperCase();
		this.headers = new Headers(init.headers ?? from?.headers);
		this.body = init.body ?? from?.body ?? null;
		this.redirect = init.redirect ?? from?.redirect ?? 'follow';
		this.signal = init.signal ?? from?.signal ?? null;
	}
}

/** fetch's Response: the body is read whole, as text or as bytes. */
export class Response {
	readonly status: number;
	readonly statusText: string;
	readonly headers: Headers;
	readonly url: string;
	readonly redirected = false;
	readonly type = 'basic';
	/** The body as a stream isn't supported: readers fall back to text(). */
	readonly body = null;
	bodyUsed = false;
	// The body as it came: text, or bytes that aren't UTF-8 (or were
	// given as bytes). Each is made from the other only when asked for.
	#text: string | null;
	#bytes: Uint8Array | null;

	constructor(body?: string | Uint8Array | ArrayBuffer | Blob | null, init: { status?: number; statusText?: string; headers?: HeadersInit; url?: string } = {}) {
		this.#text = null;
		this.#bytes = null;
		if (body == null) this.#text = '';
		else if (typeof body === 'string') this.#text = body;
		else if (body instanceof Uint8Array) this.#bytes = body;
		else if (body instanceof ArrayBuffer) this.#bytes = new Uint8Array(body);
		else if (body instanceof Blob) this.#bytes = body._bytes();
		else this.#text = String(body);
		this.status = init.status ?? 200;
		this.statusText = init.statusText ?? '';
		this.headers = new Headers(init.headers);
		this.url = init.url ?? '';
	}
	get ok(): boolean {
		return this.status >= 200 && this.status < 300;
	}
	#take(): void {
		if (this.bodyUsed) throw new TypeError('Body has already been consumed.');
		this.bodyUsed = true;
	}
	#asBytes(): Uint8Array {
		return this.#bytes ?? new TextEncoder().encode(this.#text ?? '');
	}
	async text(): Promise<string> {
		this.#take();
		return this.#text ?? new TextDecoder().decode(this.#bytes!);
	}
	async json(): Promise<unknown> {
		return JSON.parse(await this.text());
	}
	async arrayBuffer(): Promise<ArrayBuffer> {
		this.#take();
		const b = this.#asBytes();
		return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength) as ArrayBuffer;
	}
	async bytes(): Promise<Uint8Array> {
		return new Uint8Array(await this.arrayBuffer());
	}
	async blob(): Promise<Blob> {
		this.#take();
		return new Blob([this.#asBytes()], { type: this.headers.get('content-type') ?? '' });
	}
	clone(): Response {
		if (this.bodyUsed) throw new TypeError('Body has already been consumed.');
		const init = { status: this.status, statusText: this.statusText, headers: this.headers, url: this.url };
		return new Response(this.#bytes ? this.#bytes.slice() : this.#text, init);
	}
	static json(data: unknown, init: { status?: number; headers?: HeadersInit } = {}): Response {
		const headers = new Headers(init.headers);
		if (!headers.has('content-type')) headers.set('content-type', 'application/json');
		return new Response(JSON.stringify(data), { ...init, headers });
	}
}

interface Pending {
	resolve(r: Response): void;
	reject(e: unknown): void;
}

const pending = new Map<number, Pending>();
let nextRequest = 1;

/** The response or failure of request id, from the host. Experimental. */
export interface HttpEvent {
	k: 'http';
	id: number;
	status?: number;
	url?: string;
	headers?: [string, string][];
	body?: string;
	/** A body that isn't UTF-8 text, in base64. */
	body64?: string;
	error?: string;
}

/** Settles the fetch the host answered. Experimental. */
export function settleFetch(e: HttpEvent): void {
	const p = pending.get(e.id);
	if (!p) return; // aborted
	pending.delete(e.id);
	if (e.error) p.reject(new TypeError(`fetch failed: ${e.error}`));
	else p.resolve(new Response(e.body64 !== undefined ? fromBase64(e.body64) : (e.body ?? ''), { status: e.status ?? 0, headers: e.headers ?? [], url: e.url }));
}

function abortError(): Error {
	const e = new Error('The operation was aborted.');
	e.name = 'AbortError';
	return e;
}

/**
 * The response to a fetch of a URL that names its bytes itself, without
 * the network: a data: URL, or a file: URL of a file the user picked. In
 * Tern Native URL.createObjectURL makes these (see blob.ts), so fetch
 * reads an object URL back as a browser reads a blob: one. null for
 * another URL. A blob: URL, which only a browser makes, is a network
 * error, as a revoked one is in a browser.
 */
export function localResponse(req: { url: string; method: string }): Response | null {
	const u = req.url;
	const scheme = u.slice(0, u.indexOf(':') + 1).toLowerCase();
	if (scheme !== 'data:' && scheme !== 'file:' && scheme !== 'blob:') return null;
	if (req.method !== 'GET' && req.method !== 'HEAD') throw new TypeError(`fetch ${scheme}: only GET`);
	if (scheme === 'data:') {
		const m = /^data:([^,]*?)(;base64)?,(.*)$/is.exec(u);
		if (!m) throw new TypeError('fetch failed: a malformed data: URL');
		const type = m[1] || 'text/plain;charset=US-ASCII';
		let bytes: Uint8Array;
		if (m[2]) bytes = fromBase64(m[3]!.replace(/[\s]/g, ''));
		else {
			// Percent-decoded bytes: %FF is one byte, not a character.
			const raw = m[3]!;
			const out: number[] = [];
			for (let i = 0; i < raw.length; i++) {
				const c = raw.charCodeAt(i);
				if (c === 37 && /^[0-9a-f]{2}$/i.test(raw.slice(i + 1, i + 3))) {
					out.push(parseInt(raw.slice(i + 1, i + 3), 16));
					i += 2;
				} else if (c < 128) out.push(c);
				else for (const b of new TextEncoder().encode(raw[i]!)) out.push(b);
			}
			bytes = new Uint8Array(out);
		}
		return new Response(req.method === 'HEAD' ? null : bytes, { status: 200, statusText: 'OK', headers: [['content-type', type]], url: u });
	}
	if (scheme === 'file:') {
		// Only a picked file: Go refuses any other path.
		const path = decodeURI(u.slice(u.startsWith('file://') ? 'file://'.length : 'file:'.length));
		let b64: string;
		try {
			b64 = String(host('file', 'read', path));
		} catch (err) {
			throw new TypeError(`fetch failed: ${err instanceof Error ? err.message : String(err)}`);
		}
		return new Response(req.method === 'HEAD' ? null : fromBase64(b64), { status: 200, statusText: 'OK', url: u });
	}
	throw new TypeError(`fetch failed: ${u}: no such blob (URL.createObjectURL makes data: and file: URLs in Tern Native)`);
}

/**
 * fetch, through the host. Relative URLs are relative to the page the
 * app shows, on its server. data: URLs and the file: URLs of picked
 * files, which URL.createObjectURL makes, are read without the host.
 */
export function fetch(input: string | URL | Request, init: RequestInit = {}): Promise<Response> {
	const req = new Request(input, init);
	return new Promise((resolve, reject) => {
		if (req.signal?.aborted) {
			reject(abortError());
			return;
		}
		try {
			const local = localResponse(req);
			if (local) {
				resolve(local);
				return;
			}
		} catch (err) {
			reject(err);
			return;
		}
		const id = nextRequest++;
		const headers = req.headers;
		pending.set(id, { resolve, reject });
		req.signal?.addEventListener('abort', () => {
			if (pending.delete(id)) reject(abortError());
		});
		try {
			const body = wireBody(req.body, headers);
			host('http', JSON.stringify({ id, method: req.method, url: req.url, headers: [...headers], ...body, redirect: req.redirect }));
		} catch (err) {
			pending.delete(id);
			reject(err instanceof Error ? new TypeError(err.message) : err);
		}
	});
}

// The page the app shows: its URL on the app's server. The router sets
// it as it navigates.
let here = '';

/** The app's server, from the host ('' when it has none). Experimental. */
export function baseURL(): string {
	try {
		return String(host('base') ?? '');
	} catch {
		return '';
	}
}

/** Resolves a URL against the page the app shows. Experimental. */
export function resolve(url: string): string {
	const base = here || baseURL() || 'http://localhost/';
	return new URL(url, base).href;
}

/** Sets the URL the app shows (the router does). Experimental. */
export function setHere(url: string): void {
	here = url;
}

const loc = {
	get href() {
		return here || baseURL() || 'http://localhost/';
	},
	set href(v: string) {
		void import('./router.svelte.js').then((r) => r.goto(v));
	},
	get origin() {
		return new URL(loc.href).origin;
	},
	get protocol() {
		return new URL(loc.href).protocol;
	},
	get host() {
		return new URL(loc.href).host;
	},
	get hostname() {
		return new URL(loc.href).hostname;
	},
	get port() {
		return new URL(loc.href).port;
	},
	get pathname() {
		return new URL(loc.href).pathname;
	},
	get search() {
		return new URL(loc.href).search;
	},
	get hash() {
		return new URL(loc.href).hash;
	},
	assign(v: string) {
		loc.href = v;
	},
	replace(v: string) {
		void import('./router.svelte.js').then((r) => r.goto(v, { replaceState: true }));
	},
	reload() {
		void import('./router.svelte.js').then((r) => r.invalidateAll());
	},
	toString() {
		return loc.href;
	}
};

/** What the history global does, which the router sets. Experimental. */
export interface NativeHistory {
	length(): number;
	state(): unknown;
	go(n: number): void;
	entry(push: boolean, state: unknown, url?: string | URL | null): void;
}

let hist: NativeHistory | null = null;

/** Sets what history does (the router does). Experimental. */
export function setHistory(h: NativeHistory): void {
	hist = h;
}

// history, for the app's stacks of screens (see router.svelte.ts): back()
// pops the screen on top, or closes the sheet whose first screen it is;
// pushState and replaceState change the entry of the screen on top,
// without loading its page. There is no forward.
const historyGlobal = {
	get length() {
		return hist?.length() ?? 1;
	},
	get state() {
		return hist?.state() ?? null;
	},
	/** Kept for code that sets it; the router places the page itself. */
	scrollRestoration: 'auto' as 'auto' | 'manual',
	back() {
		hist?.go(-1);
	},
	forward() {
		hist?.go(1);
	},
	go(n?: number) {
		hist?.go(Number(n) || 0);
	},
	pushState(state: unknown, _unused: string, url?: string | URL | null) {
		hist?.entry(true, state, url);
	},
	replaceState(state: unknown, _unused: string, url?: string | URL | null) {
		hist?.entry(false, state, url);
	}
};

const g = globalThis as Record<string, unknown>;
g.history = historyGlobal;
g.fetch = fetch;
g.Headers = Headers;
g.Request = Request;
g.Response = Response;
g.FormData = FormData;
g.location = loc;
// Enough of document for components that look an element up by id or ask
// what has focus. There is no document tree: each screen is its own.
// Its element, <html>, carries attributes to every screen's root
// (data-theme, lang); listeners hear events that bubble from any screen,
// and the presses a tap starts (renderer.ts).
type Listener = ((e: NativeEvent) => void) | { handleEvent(e: NativeEvent): void };
const wrapped = new WeakMap<object, (e: NativeEvent) => void>();
const capturing = (o?: boolean | { capture?: boolean }) => (typeof o === 'boolean' ? o : !!o?.capture);
// Nodes that are no screen's: document.body and document.head, for code
// that appends an announcer or a style to them.
let body: NativeNode | null = null;
let head: NativeNode | null = null;
g.document ??= {
	getElementById: byId,
	/** The element that has focus, else document.body, as in a browser. */
	get activeElement() {
		return activeElement() ?? (body ??= new NativeNode('element', 'body'));
	},
	get documentElement() {
		return documentNode();
	},
	/** The page's scrolling element: scrollTop and scrollTo are the page's. */
	get scrollingElement() {
		return documentNode();
	},
	get body() {
		return (body ??= new NativeNode('element', 'body'));
	},
	get head() {
		return (head ??= new NativeNode('element', 'head'));
	},
	createElement,
	createTextNode: (data: string) => Object.assign(new NativeNode('text'), { text: String(data) }),
	querySelector: () => null,
	querySelectorAll: () => [],
	addEventListener(type: string, fn: Listener | null, options?: boolean | { capture?: boolean }) {
		if (!fn) return;
		let f = typeof fn === 'function' ? fn : wrapped.get(fn);
		if (!f) {
			const obj = fn as { handleEvent(e: NativeEvent): void };
			f = (e: NativeEvent) => obj.handleEvent(e);
			wrapped.set(fn, f);
		}
		const list = documentListeners.get(type) ?? [];
		const capture = capturing(options);
		if (!list.some((l) => l.fn === f && l.capture === capture)) list.push({ fn: f, capture });
		documentListeners.set(type, list);
	},
	removeEventListener(type: string, fn: Listener | null, options?: boolean | { capture?: boolean }) {
		if (!fn) return;
		const f = typeof fn === 'function' ? fn : wrapped.get(fn);
		const capture = capturing(options);
		const list = documentListeners.get(type);
		if (list) documentListeners.set(type, list.filter((l) => !(l.fn === f && l.capture === capture)));
	},
	execCommand: () => false,
	hasFocus: () => true,
	visibilityState: 'visible',
	hidden: false,
	get title() {
		return '';
	},
	set title(_v: string) {}
};

// The DOM's classes, for instanceof: every node is a NativeNode, and an
// element is an instance of the classes its tag would make.
function domClass(name: string, test: (n: NativeNode) => boolean, statics: Record<string, number> = {}) {
	const C = class {
		static [Symbol.hasInstance](v: unknown): boolean {
			return v instanceof NativeNode && test(v);
		}
	};
	Object.defineProperty(C, 'name', { value: name });
	Object.assign(C, statics);
	if (g[name] === undefined) g[name] = C;
}
const isElement = (n: NativeNode) => n.kind === 'element';
const svgTags = new Set(['svg', 'path', 'circle', 'rect', 'line', 'polyline', 'polygon', 'ellipse', 'g', 'use', 'text', 'defs']);
domClass('Node', () => true, { ELEMENT_NODE: 1, TEXT_NODE: 3, COMMENT_NODE: 8, DOCUMENT_POSITION_PRECEDING: 2, DOCUMENT_POSITION_FOLLOWING: 4, DOCUMENT_POSITION_CONTAINS: 8, DOCUMENT_POSITION_CONTAINED_BY: 16 });
domClass('Element', isElement);
domClass('HTMLElement', (n) => isElement(n) && !svgTags.has(n.tag!));
domClass('SVGElement', (n) => isElement(n) && svgTags.has(n.tag!));
domClass('SVGAElement', () => false);
for (const [name, tag] of [
	['HTMLInputElement', 'input'],
	['HTMLTextAreaElement', 'textarea'],
	['HTMLSelectElement', 'select'],
	['HTMLButtonElement', 'button'],
	['HTMLAnchorElement', 'a'],
	['HTMLFormElement', 'form'],
	['HTMLDialogElement', 'dialog'],
	['HTMLImageElement', 'img'],
	['HTMLIFrameElement', 'iframe'],
	['HTMLLabelElement', 'label']
] as const) {
	domClass(name, (n) => n.tag === tag);
}

// MutationObserver never calls back: the app's own changes are all
// there is. ResizeObserver and IntersectionObserver are observers.ts's.
class NoObserver {
	observe(): void {}
	unobserve(): void {}
	disconnect(): void {}
	takeRecords(): unknown[] {
		return [];
	}
}
g.MutationObserver ??= NoObserver;
g.getComputedStyle ??= (el: NativeNode) => el.style;
// navigator's languages, network and device APIs: webapis.ts.
g.navigator ??= { userAgent: 'TernNative' };
// navigator.vibrate, as on the web: a pattern of milliseconds on, off,
// on, …; 0 or [] stops. The host plays it with the platform's haptics.
(g.navigator as Record<string, unknown>).vibrate ??= vibrate;

function vibrate(pattern: number | number[]): boolean {
	const list = (Array.isArray(pattern) ? pattern : [pattern]).map((n) => Math.max(0, Math.min(10000, Math.floor(Number(n) || 0))));
	record([19, 0, 'vibrate:' + (list.some((n) => n > 0) ? list.join(',') : '')]);
	return true;
}
