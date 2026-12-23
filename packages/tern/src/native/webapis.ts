// Experimental: part of Tern Native.
//
// The web's device APIs, implemented natively (ADR 0035): an app uses the
// standard API and the same code runs in a browser.
//
//   navigator.geolocation      Core Location, Android's LocationManager
//   navigator.clipboard        UIPasteboard, ClipboardManager (text)
//   navigator.share, canShare  the share sheet
//   navigator.credentials      passkeys: AuthenticationServices on iOS,
//                              Credential Manager on Android 14 and later
//   <input type="file">        the photo picker, the camera, the files app
//   localStorage, sessionStorage   Go, in the app's container
//   navigator.onLine, language(s), online and offline events
//   matchMedia                 Go's media queries, with the phone's settings
//
// What the platform does, the host does: the app records a device
// request (renderer operation 21), Go turns it into a device patch, and
// the host answers through Go (package mobile's device.go), which delivers
// the answer at the next tick. What Go knows (storage, media queries) is a
// call of the host function. Evaluated after the server's polyfills, so
// that URL, TextEncoder and DOMException's stand-ins exist.
import { Blob, File, FileReader, createObjectURL, fileList, fromBase64, pickedFile, toBase64, type PickedFile } from './blob.js';
import { host } from './timers.js';
import { dispatch, documentListeners, documentNode, measure, record, setFilePicker, setWindowPhase, type NativeEvent, type NativeNode, type ScrollToOptions } from './renderer.js';
import { fetch as nativeFetch, resolve, type Response as NativeResponse } from './web.js';
import { setIntlDefaults } from '../server/intl.js';
import { i18n, setNativeLocale, tb } from '../runtime/i18n.svelte.js';
import { nativeTexts } from './texts.js';
import { format } from '../runtime/format.js';

const g = globalThis as Record<string, unknown>;

// Requests: requests.ts, which native modules share.
import { ask, nextRequestId, stop, watch, type DeviceAnswer } from './requests.js';
export { ask, request, settleDevice, stop, watch } from './requests.js';
export type { DeviceAnswer } from './requests.js';

/** A DOMException, as browsers reject with: name says what went wrong. */
class DOMExceptionShim extends Error {
	constructor(message = '', name = 'Error') {
		super(message);
		this.name = name;
	}
}
g.DOMException ??= DOMExceptionShim;

function domError(name: string, message: string): Error {
	const D = g.DOMException as new (message: string, name: string) => Error;
	return new D(message, name);
}

function failure(a: DeviceAnswer): Error {
	return domError(a.error ?? 'UnknownError', a.message ?? a.error ?? 'failed');
}

// Window events: online, offline, storage (never in a one-window app).

type Listener = (e: Record<string, unknown>) => void;
const windowListeners = new Map<string, Listener[]>();

function fireWindow(type: string, extra: Record<string, unknown> = {}): void {
	const e: Record<string, unknown> = { type, target: g, currentTarget: g, defaultPrevented: false, preventDefault() {}, stopPropagation() {}, ...extra };
	const on = g['on' + type];
	if (typeof on === 'function') (on as Listener)(e);
	for (const f of [...(windowListeners.get(type) ?? [])]) f(e);
}

// window and self are the global object, as in a browser: its event
// methods are window's (code such as a component's hotkey listens on window).
g.window ??= g;
g.self ??= g;

// reportError, as in a browser: an exception the app didn't catch goes to
// the engine, which logs it and passes it to the host (the dev host's
// error screen); the app goes on. tern native dev's engine has its own.
g.reportError ??= (e: unknown) => {
	const report = g.__tern_report_error;
	if (typeof report !== 'function') {
		console.error(e);
		return;
	}
	let parts: [string, string, string];
	try {
		parts = e instanceof Error ? [String(e.name), String(e.message), String(e.stack ?? '')] : ['', String(e), ''];
	} catch {
		parts = ['', 'a value that has no string', ''];
	}
	(report as (...a: string[]) => void)(...parts);
};

g.addEventListener = (type: string, fn: Listener | { handleEvent: Listener } | null) => {
	if (!fn) return;
	const f = typeof fn === 'function' ? fn : (e: Record<string, unknown>) => fn.handleEvent(e);
	const list = windowListeners.get(type) ?? [];
	list.push(f);
	windowListeners.set(type, list);
	// Go tells about the page's scrolling only to an app that listens.
	if (type === 'scroll' && list.length === 1) record([9, documentNode().id, 'scroll']);
};
g.removeEventListener = (type: string, fn: Listener) => {
	const list = windowListeners.get(type);
	if (list) windowListeners.set(type, list.filter((f) => f !== fn));
};
// Events that bubbled through a screen reach window's listeners last
// (renderer.ts), with window as currentTarget.
setWindowPhase((e: NativeEvent) => {
	const ev = e as unknown as Record<string, unknown>;
	ev.currentTarget = g;
	const on = g['on' + e.type];
	if (typeof on === 'function') (on as Listener)(ev);
	for (const f of [...(windowListeners.get(e.type) ?? [])]) f(ev);
});
g.dispatchEvent = (e: { type: string } & Record<string, unknown>) => {
	fireWindow(e.type, e);
	return true;
};

// The page's scrolling and size, from Go's layout (renderer.ts's measure).
const page = () => measure(null);
g.scrollTo = (x?: number | ScrollToOptions, y?: number) => documentNode().scrollTo(x, y);
g.scroll = g.scrollTo;
g.scrollBy = (x?: number | ScrollToOptions, y?: number) => documentNode().scrollBy(x, y);
for (const [name, get] of [
	['scrollX', () => page()?.sl ?? 0],
	['scrollY', () => page()?.st ?? 0],
	['pageXOffset', () => page()?.sl ?? 0],
	['pageYOffset', () => page()?.st ?? 0],
	['innerWidth', () => page()?.cw ?? 0],
	['innerHeight', () => page()?.ch ?? 0],
] as const) {
	Object.defineProperty(g, name, { get, configurable: true });
}

/** The page scrolled (the host told Go): window's scroll listeners hear it. Experimental. */
export function windowScrolled(): void {
	fireWindow('scroll');
	for (const l of [...(documentListeners.get('scroll') ?? [])]) l.fn({ type: 'scroll', target: documentNode(), currentTarget: documentNode(), defaultPrevented: false, preventDefault() {}, stopPropagation() {}, waitUntil() {} } as NativeEvent);
}

// navigator: languages and the network, from the host.

// locale is the phone's region format (iOS's Locale.current, Android's
// format locale), timeZone its IANA zone: Intl's defaults.
type Env = { languages: string[]; online: boolean; passkeys?: boolean; locale?: string; timeZone?: string; platform?: string };
let env: Env | null = null;

function phone(): Env {
	if (env) return env;
	try {
		env = JSON.parse(String(host('env'))) as Env;
		Object.freeze(env.languages);
		return env;
	} catch {
		return { languages: ['en-US'], online: true }; // no host: a test
	}
}

/** The phone's network changed (the host told Go). Experimental. */
export function setOnline(online: boolean): void {
	phone().online = online;
	fireWindow(online ? 'online' : 'offline');
}

g.navigator ??= { userAgent: 'TernNative' };
const nav = g.navigator as Record<string, unknown>;
const getter = (name: string, get: () => unknown) => Object.defineProperty(nav, name, { get, configurable: true, enumerable: true });
getter('language', () => phone().languages[0] ?? 'en-US');
getter('languages', () => phone().languages);
getter('onLine', () => phone().online);
// MacIntel on a Mac, as Safari says there (hotkey's mod is ⌘); "" elsewhere.
getter('platform', () => phone().platform ?? '');

// Intl (the server's shim, which the engines need) formats with the
// phone's locale and zone when an app names none.
setIntlDefaults({ locale: () => phone().locale || phone().languages[0] || 'en-US', timeZone: () => phone().timeZone || undefined });

// setLocale from @ternkit/tern: Go makes the tag the app's language and
// keeps it (navigator.languages, Intl's default, Accept-Language), and the
// host makes the system's sheets follow it. Tern's own texts follow at once.
setNativeLocale(async (locale) => {
	const next = JSON.parse(String(host('language', locale))) as Env;
	Object.freeze(next.languages);
	env = next;
	const a = await ask('locale.set', { locale: locale ? next.languages[0] : '' });
	if (a.error && a.error !== 'NotSupportedError') console.error(`setLocale: ${a.message ?? a.error}`);
	fileTexts();
	return next.languages;
});

// matchMedia, evaluated by Go with the phone's screen, dark mode and
// reduced motion. Lists with listeners hear changes (dark mode).

type MediaListener = (e: { matches: boolean; media: string }) => void;
const watched = new Set<MediaQueryList>();

/** The web's MediaQueryList. Experimental. */
export class MediaQueryList {
	readonly media: string;
	onchange: MediaListener | null = null;
	/** @internal */
	_last: boolean;
	/** @internal */
	_listeners: MediaListener[] = [];
	constructor(media: string) {
		this.media = media;
		this._last = this.matches;
	}
	get matches(): boolean {
		try {
			return host('media', this.media) === true;
		} catch {
			return false;
		}
	}
	addEventListener(_type: string, fn: MediaListener): void {
		this._listeners.push(fn);
		watched.add(this);
	}
	removeEventListener(_type: string, fn: MediaListener): void {
		this._listeners = this._listeners.filter((f) => f !== fn);
	}
	addListener(fn: MediaListener): void {
		this.addEventListener('change', fn);
	}
	removeListener(fn: MediaListener): void {
		this.removeEventListener('change', fn);
	}
}

/** Media queries may match otherwise (dark mode changed). Experimental. */
export function mediaChanged(): void {
	for (const q of watched) {
		const now = q.matches;
		if (now === q._last) continue;
		q._last = now;
		const e = { matches: now, media: q.media };
		q.onchange?.(e);
		for (const f of [...q._listeners]) f(e);
	}
}

g.matchMedia = (q: string) => {
	const l = new MediaQueryList(String(q));
	// onchange set later needs the list watched too.
	watched.add(l);
	return l;
};

// Storage: localStorage is kept in the app's container, sessionStorage
// for as long as the process runs. Go keeps both, so that every screen
// and a reload in tern native dev see the same.

class Storage {
	/** @internal */
	_area: string;
	constructor(area: string) {
		this._area = area;
	}
	get length(): number {
		return Number(host('storage', this._area, 'length'));
	}
	key(i: number): string | null {
		return (host('storage', this._area, 'key', Math.floor(Number(i) || 0)) as string | undefined) ?? null;
	}
	getItem(k: string): string | null {
		return (host('storage', this._area, 'get', String(k)) as string | undefined) ?? null;
	}
	setItem(k: string, v: unknown): void {
		if (host('storage', this._area, 'set', String(k), String(v)) === false) {
			throw domError('QuotaExceededError', `Setting the value of '${k}' exceeded the quota.`);
		}
	}
	removeItem(k: string): void {
		host('storage', this._area, 'remove', String(k));
	}
	clear(): void {
		host('storage', this._area, 'clear');
	}
}

// localStorage.name works as in browsers where the engine has Proxy.
function storage(area: string): Storage {
	const s = new Storage(area);
	if (typeof Proxy !== 'function') return s;
	return new Proxy(s, {
		get(t, k, r) {
			if (typeof k === 'symbol' || k in t) return Reflect.get(t, k, r);
			return t.getItem(k) ?? undefined;
		},
		set(t, k, v) {
			if (typeof k === 'symbol' || k in t) return Reflect.set(t, k, v);
			t.setItem(k, v);
			return true;
		},
		deleteProperty(t, k) {
			if (typeof k !== 'symbol') t.removeItem(k);
			return true;
		},
		has(t, k) {
			return typeof k === 'symbol' || k in t || t.getItem(k) !== null;
		},
		ownKeys(t) {
			return JSON.parse(String(host('storage', t._area, 'keys'))) as string[];
		},
		getOwnPropertyDescriptor(t, k) {
			if (typeof k === 'symbol') return undefined;
			const v = t.getItem(k);
			return v === null ? undefined : { value: v, writable: true, enumerable: true, configurable: true };
		},
	});
}

let local: Storage | undefined;
let session: Storage | undefined;
Object.defineProperty(g, 'localStorage', { get: () => (local ??= storage('local')), configurable: true });
Object.defineProperty(g, 'sessionStorage', { get: () => (session ??= storage('session')), configurable: true });
g.Storage ??= Storage;

// Geolocation.

/** The web's GeolocationPositionError. Experimental. */
export class GeolocationPositionError {
	static readonly PERMISSION_DENIED = 1;
	static readonly POSITION_UNAVAILABLE = 2;
	static readonly TIMEOUT = 3;
	readonly PERMISSION_DENIED = 1;
	readonly POSITION_UNAVAILABLE = 2;
	readonly TIMEOUT = 3;
	constructor(
		readonly code: number,
		readonly message: string,
	) {}
}
g.GeolocationPositionError ??= GeolocationPositionError;

/** A position, as the host answers it: GeolocationPosition's shape. */
interface Position {
	coords: {
		latitude: number;
		longitude: number;
		accuracy: number;
		altitude: number | null;
		altitudeAccuracy: number | null;
		heading: number | null;
		speed: number | null;
	};
	timestamp: number;
}

interface PositionOptions {
	enableHighAccuracy?: boolean;
	timeout?: number;
	maximumAge?: number;
}

type PositionCallback = (p: Position) => void;
type ErrorCallback = ((e: GeolocationPositionError) => void) | null | undefined;

let lastPosition: Position | null = null;

function position(v: unknown): Position {
	const p = v as Position;
	const c = p.coords;
	const pos = {
		coords: {
			latitude: c.latitude,
			longitude: c.longitude,
			accuracy: c.accuracy,
			altitude: c.altitude ?? null,
			altitudeAccuracy: c.altitudeAccuracy ?? null,
			heading: c.heading ?? null,
			speed: c.speed ?? null,
			toJSON() {
				const { toJSON: _, ...rest } = this;
				return rest;
			},
		},
		timestamp: p.timestamp,
		toJSON() {
			return { coords: pos.coords.toJSON(), timestamp: pos.timestamp };
		},
	};
	lastPosition = pos;
	return pos;
}

function positionError(a: DeviceAnswer): GeolocationPositionError {
	const code = a.code === 1 || a.code === 3 ? a.code : 2;
	return new GeolocationPositionError(code, a.message ?? (code === 1 ? 'User denied Geolocation' : 'Position unavailable'));
}

const watches = new Map<number, { stopTimer(): void }>();

const geolocation = {
	getCurrentPosition(success: PositionCallback, error?: ErrorCallback, options: PositionOptions = {}): void {
		const maxAge = Math.max(0, Number(options.maximumAge) || 0);
		const timeout = options.timeout === undefined ? Infinity : Math.max(0, Number(options.timeout) || 0);
		if (lastPosition && maxAge > 0 && Date.now() - lastPosition.timestamp <= maxAge) {
			const p = lastPosition;
			setTimeout(() => success(p), 0);
			return;
		}
		if (timeout === 0) {
			setTimeout(() => error?.(new GeolocationPositionError(3, 'Timeout expired')), 0);
			return;
		}
		const id = nextRequestId(); // ask's
		let timer = 0;
		void ask('geo.get', { high: !!options.enableHighAccuracy, maxAge }).then((a) => {
			clearTimeout(timer);
			if (a.error) error?.(positionError(a));
			else success(position(a.value));
		});
		if (timeout !== Infinity) {
			timer = setTimeout(() => {
				stop(id, 'geo.stop');
				error?.(new GeolocationPositionError(3, 'Timeout expired'));
			}, timeout) as unknown as number;
		}
	},
	watchPosition(success: PositionCallback, error?: ErrorCallback, options: PositionOptions = {}): number {
		const timeout = options.timeout === undefined ? Infinity : Math.max(0, Number(options.timeout) || 0);
		let timer = 0;
		const arm = () => {
			clearTimeout(timer);
			if (timeout !== Infinity) timer = setTimeout(() => error?.(new GeolocationPositionError(3, 'Timeout expired')), timeout) as unknown as number;
		};
		const id = watch('geo.watch', { high: !!options.enableHighAccuracy }, (a) => {
			if (a.error) {
				const e = positionError(a);
				if (e.code === 1) geolocation.clearWatch(id);
				error?.(e);
				return;
			}
			arm();
			success(position(a.value));
		});
		watches.set(id, { stopTimer: () => clearTimeout(timer) });
		arm();
		return id;
	},
	clearWatch(id: number): void {
		const w = watches.get(id);
		if (!w) return;
		watches.delete(id);
		w.stopTimer();
		stop(id, 'geo.stop');
	},
};

// The clipboard: text, as most apps need. read and write take and give
// ClipboardItems of text/plain. On iOS, reading what another app copied
// shows a Paste button by the element tapped (as Safari does), and the
// promise waits for the user; Android 13 and later show a toast.

type ClipboardData = string | Blob | PromiseLike<string | Blob>;

class ClipboardItem {
	readonly #items: Record<string, ClipboardData>;
	readonly presentationStyle = 'unspecified';
	constructor(items: Record<string, ClipboardData>) {
		if (!items || typeof items !== 'object' || Object.keys(items).length === 0) throw new TypeError('ClipboardItem: give at least one type');
		this.#items = { ...items };
	}
	get types(): string[] {
		return Object.keys(this.#items);
	}
	async getType(type: string): Promise<Blob> {
		if (!(type in this.#items)) throw domError('NotFoundError', `The type ${type} isn't in this item`);
		const v = await this.#items[type];
		return v instanceof Blob ? v : new Blob([String(v)], { type });
	}
	static supports(type: string): boolean {
		return type === 'text/plain';
	}
}

const clipboard = {
	async writeText(text: string): Promise<void> {
		const a = await ask('clip.write', { text: String(text) });
		if (a.error) throw failure(a);
	},
	async readText(): Promise<string> {
		const a = await ask('clip.read');
		if (a.error) throw failure(a);
		return String(a.value ?? '');
	},
	async read(): Promise<ClipboardItem[]> {
		const text = await clipboard.readText();
		return text === '' ? [] : [new ClipboardItem({ 'text/plain': new Blob([text], { type: 'text/plain' }) })];
	},
	async write(items: ClipboardItem[]): Promise<void> {
		const item = Array.from(items ?? []).find((i) => i instanceof ClipboardItem && i.types.includes('text/plain'));
		if (!item) throw domError('NotAllowedError', 'Only text/plain can be written to the clipboard');
		await clipboard.writeText(await (await item.getType('text/plain')).text());
	},
};

g.ClipboardItem ??= ClipboardItem;

// Sharing: the share sheet. Files are shared from disk: a picked file
// from where it is, a file made in memory after Go wrote it to the
// app's cache directory (host 'file', 'share'), under its own name.

interface ShareData {
	title?: string;
	text?: string;
	url?: string;
	files?: unknown[];
}

let sharing = false;

/** The most files one share takes, and their total size: a share sheet isn't a backup tool. */
const maxShareFiles = 64;
const maxShareBytes = 256 << 20;

function shareableFiles(files: unknown[] | undefined): boolean {
	if (files === undefined) return true;
	if (!Array.isArray(files) && !(files && typeof (files as { length?: unknown }).length === 'number')) return false;
	const list = Array.from(files as ArrayLike<unknown>);
	if (list.length > maxShareFiles) return false;
	let total = 0;
	for (const f of list) {
		if (!(f instanceof File) || !f.name) return false;
		total += f.size;
	}
	return total <= maxShareBytes;
}

function shareable(d: ShareData | undefined): boolean {
	if (!d || typeof d !== 'object') return false;
	if (!shareableFiles(d.files)) return false;
	if (d.url !== undefined) {
		try {
			resolve(String(d.url));
		} catch {
			return false;
		}
	}
	return d.title !== undefined || d.text !== undefined || d.url !== undefined || (d.files?.length ?? 0) > 0;
}

/** A shared file on disk: Go copies or writes it under its own name. */
function shareFile(f: File): { path: string; name: string; type: string } {
	const src = !f._data && f._path ? f._path : '';
	const path = String(host('file', 'share', f.name, src, src ? '' : toBase64(f._bytes())));
	return { path, name: f.name, type: f.type || 'application/octet-stream' };
}

async function share(d: ShareData): Promise<void> {
	if (!shareable(d)) {
		if (d?.files !== undefined && !shareableFiles(d.files)) throw domError('NotAllowedError', 'These files can\'t be shared');
		throw new TypeError('navigator.share: give a title, text, url or files');
	}
	if (sharing) throw domError('InvalidStateError', 'A share is already in progress');
	sharing = true;
	try {
		const files = Array.from((d.files ?? []) as File[]).map(shareFile);
		const a = await ask('share', {
			title: d.title === undefined ? '' : String(d.title),
			text: d.text === undefined ? '' : String(d.text),
			url: d.url === undefined ? '' : resolve(String(d.url)),
			files,
		});
		if (a.error) throw failure(a);
	} finally {
		sharing = false;
	}
}

// Opening a file: @ternkit/tern/device's openFile, and <a download>.
// The file goes to disk as for a share, then the host previews it
// (Quick Look on iOS) or hands it to the app that opens its type
// (ACTION_VIEW on Android).

/** OpenFileOptions name the file and its type: the preview shows the name, and the type picks the app. */
export interface OpenFileOptions {
	/** The file's name, such as "invoice.pdf". Default: the File's name, else the URL's last segment, else one for its type ("image.jpg"); a name without an extension gets its type's. */
	name?: string;
	/** Its MIME type. Default: the Blob's, else the response's Content-Type. */
	type?: string;
}

let opening = false;

/** source under another name, without reading a picked file into memory. */
function onDisk(source: Blob, name: string, type: string): File {
	if (!source._data && source._path) return pickedFile({ path: source._path, name, type, size: source.size });
	return new File([source], name, { type });
}

/** A URL's last path segment, decoded: a file's name. */
function urlName(u: string): string {
	try {
		const seg = new URL(u).pathname.split('/').filter(Boolean).pop() ?? '';
		return decodeURIComponent(seg);
	} catch {
		return '';
	}
}

/**
 * Shows a file in the system's preview, from which the user can share or
 * save it (see @ternkit/tern/device's openFile). source is a Blob or File,
 * or a URL, which is fetched as fetch does (with the app's cookies).
 */
export async function openFile(source: Blob | globalThis.Blob | string | URL, options: OpenFileOptions = {}): Promise<void> {
	if (opening) throw domError('InvalidStateError', 'A file is already open');
	opening = true;
	try {
		const { file, type } = await fileOf(source, options, 'openFile');
		const f = shareFile(file);
		const a = await ask('file.open', { path: f.path, name: f.name, type: type || f.type });
		if (a.error) throw failure(a);
	} finally {
		opening = false;
	}
}

/**
 * Saves a photo or a video to the photo library: Photos on iOS, MediaStore
 * on Android (see @ternkit/tern/device's saveToPhotos). The file goes to
 * disk as for a share, then the host adds it.
 */
export async function saveToPhotos(source: Blob | globalThis.Blob | string | URL, options: OpenFileOptions = {}): Promise<void> {
	const { file, type } = await fileOf(source, options, 'saveToPhotos');
	const t = type || file.type;
	if (!/^(image|video)\//.test(t)) throw domError('NotSupportedError', `saveToPhotos: ${t || 'a file without a type'} is no image or video`);
	const f = shareFile(file);
	const a = await ask('file.photos', { path: f.path, name: f.name, type: t });
	if (a.error) throw failure(a);
}

// The extensions of the types a file is shared, opened or saved as: the
// receiving app, Quick Look and Photos go by a file's extension, and
// Photos refuses a picture without one.
const EXTENSIONS: Record<string, string> = {
	'image/jpeg': 'jpg',
	'image/png': 'png',
	'image/gif': 'gif',
	'image/webp': 'webp',
	'image/heic': 'heic',
	'image/heif': 'heif',
	'image/avif': 'avif',
	'image/bmp': 'bmp',
	'image/tiff': 'tiff',
	'image/svg+xml': 'svg',
	'video/mp4': 'mp4',
	'video/quicktime': 'mov',
	'video/webm': 'webm',
	'video/x-m4v': 'm4v',
	'video/3gpp': '3gp',
	'audio/mpeg': 'mp3',
	'audio/mp4': 'm4a',
	'application/pdf': 'pdf',
	'application/json': 'json',
	'application/zip': 'zip',
	'text/plain': 'txt',
	'text/csv': 'csv',
	'text/html': 'html',
};

/**
 * A file's name with an extension for its type: name as given when it
 * has one, else with the type's ("photo" and image/jpeg: "photo.jpg"); a
 * file without a name is named for its kind ("image.jpg"). Experimental.
 */
export function fileName(name: string, type: string): string {
	const t = type.split(';')[0]!.trim().toLowerCase();
	const ext = EXTENSIONS[t] ?? '';
	const kind = t.startsWith('image/') ? 'image' : t.startsWith('video/') ? 'video' : t.startsWith('audio/') ? 'audio' : 'file';
	const base = name.trim() || kind;
	if (/\.[A-Za-z0-9]{1,8}$/.test(base) || !ext) return base;
	return `${base}.${ext}`;
}

/** source as a File, from a Blob or a URL, and its type. */
async function fileOf(source: Blob | globalThis.Blob | string | URL, options: OpenFileOptions, fn: string): Promise<{ file: File; type: string }> {
	let file: File;
	let name = options.name ? String(options.name) : '';
	let type = options.type ? String(options.type) : '';
	if (source instanceof Blob) {
		name ||= source instanceof File ? source.name : '';
		type ||= source.type;
		name = fileName(name, type);
		file = source instanceof File && name === source.name ? source : onDisk(source, name, type);
	} else if (source !== null && typeof source === 'object' && 'size' in source && typeof (source as { arrayBuffer?: unknown }).arrayBuffer === 'function') {
		// A Blob of another realm, such as one an engine has of its own.
		const b = source as unknown as globalThis.Blob & { name?: string };
		name ||= typeof b.name === 'string' ? b.name : '';
		type ||= b.type ?? '';
		name = fileName(name, type);
		file = new File([new Uint8Array(await b.arrayBuffer())], name, { type });
	} else {
		const raw = String(source);
		// data: and blob: URLs are their own: no name in them, and no
		// parsing megabytes as a URL.
		const local = /^(data|blob):/i.test(raw);
		const href = local ? raw : resolve(raw);
		if (!local) name ||= urlName(href);
		if (href.startsWith('file:')) {
			// An object URL of a picked file.
			const path = decodeURI(href.slice('file://'.length));
			name = fileName(name, type);
			file = pickedFile({ path, name, type, size: 0 });
		} else {
			// The network, or a data: URL (an object URL of a blob in memory).
			let r: NativeResponse;
			try {
				r = await nativeFetch(href);
			} catch (err) {
				throw domError('NetworkError', `${fn}: ${err instanceof Error ? err.message : String(err)}`);
			}
			if (!r.ok) throw domError('NetworkError', `${fn}: ${local ? href.slice(0, 5) : href}: ${r.status}`);
			const b = await r.blob();
			type ||= (b.type || r.headers.get('content-type') || '').split(';')[0]!.trim();
			name = fileName(name, type);
			file = new File([b], name, { type });
		}
	}
	return { file, type };
}

nav.geolocation = geolocation;
nav.clipboard = clipboard;
nav.share = share;
nav.canShare = (d?: ShareData) => shareable(d);

// Passkeys: navigator.credentials.create() and get() with publicKey, as
// WebAuthn has them. The options go to the host as JSON (binary fields
// in base64url, as PublicKeyCredential.toJSON() writes them), the host
// runs the platform's passkey sheet for the relying party (rp.id, or the
// server's host) and answers with the credential's JSON, which becomes a
// PublicKeyCredential with ArrayBuffers. The app must be associated with
// the relying party's domain (tern.json's mobile.links): see
// docs/native/device-apis.md. Without passkeys (Android 13 and older),
// navigator.credentials is undefined, as in a browser without WebAuthn.

const b64url = (b: Uint8Array) => toBase64(b).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');

function unb64url(s: unknown): ArrayBuffer {
	const t = String(s ?? '').replace(/-/g, '+').replace(/_/g, '/');
	const u = fromBase64(t + '='.repeat((4 - (t.length % 4)) % 4));
	return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength) as ArrayBuffer;
}

function bytesOf(v: unknown): Uint8Array {
	if (v instanceof ArrayBuffer) return new Uint8Array(v);
	if (ArrayBuffer.isView(v)) return new Uint8Array(v.buffer, v.byteOffset, v.byteLength);
	throw new TypeError('expected an ArrayBuffer or a view of one');
}

type Descriptor = { type?: string; id: unknown; transports?: string[] };
const descriptors = (ds: Descriptor[] | undefined) => (ds ?? []).map((d) => ({ type: d.type ?? 'public-key', id: b64url(bytesOf(d.id)), ...(d.transports ? { transports: d.transports } : {}) }));

/** The relying party when the options name none: the server's host, as a browser uses the page's. */
function serverHost(): string {
	try {
		return new URL(resolve('/')).hostname;
	} catch {
		return '';
	}
}

type Json = Record<string, unknown>;

/** PublicKeyCredentialCreationOptions as JSON (WebAuthn's PublicKeyCredentialCreationOptionsJSON). */
export function creationJSON(o: Json): Json {
	const rp = { ...(o.rp as Json) };
	if (!rp.id) rp.id = serverHost();
	const user = o.user as Json;
	const out: Json = {
		rp,
		user: { id: b64url(bytesOf(user.id)), name: String(user.name ?? ''), displayName: String(user.displayName ?? '') },
		challenge: b64url(bytesOf(o.challenge)),
		pubKeyCredParams: o.pubKeyCredParams ?? [],
		excludeCredentials: descriptors(o.excludeCredentials as Descriptor[]),
		authenticatorSelection: o.authenticatorSelection ?? {},
		attestation: o.attestation ?? 'none',
	};
	if (o.timeout !== undefined) out.timeout = Number(o.timeout);
	return out;
}

/** PublicKeyCredentialRequestOptions as JSON (WebAuthn's PublicKeyCredentialRequestOptionsJSON). */
export function requestJSON(o: Json): Json {
	const out: Json = {
		challenge: b64url(bytesOf(o.challenge)),
		rpId: o.rpId ? String(o.rpId) : serverHost(),
		allowCredentials: descriptors(o.allowCredentials as Descriptor[]),
		userVerification: o.userVerification ?? 'preferred',
	};
	if (o.timeout !== undefined) out.timeout = Number(o.timeout);
	return out;
}

/** A passkey the host made or used, as WebAuthn's PublicKeyCredential. */
export class PublicKeyCredential {
	readonly id: string;
	readonly rawId: ArrayBuffer;
	readonly type = 'public-key';
	readonly authenticatorAttachment: string | null;
	readonly response: Json;
	#json: Json;
	constructor(json: Json) {
		this.#json = json;
		this.id = String(json.id ?? '');
		this.rawId = unb64url(json.rawId ?? json.id);
		this.authenticatorAttachment = (json.authenticatorAttachment as string) ?? 'platform';
		const r = (json.response ?? {}) as Json;
		const clientDataJSON = unb64url(r.clientDataJSON);
		if (r.attestationObject !== undefined) {
			const authData = r.authenticatorData === undefined ? null : unb64url(r.authenticatorData);
			this.response = {
				clientDataJSON,
				attestationObject: unb64url(r.attestationObject),
				getTransports: () => (r.transports as string[]) ?? ['internal', 'hybrid'],
				getAuthenticatorData: () => authData,
				getPublicKey: () => (r.publicKey === undefined ? null : unb64url(r.publicKey)),
				getPublicKeyAlgorithm: () => (r.publicKeyAlgorithm as number) ?? -7,
			};
		} else {
			this.response = {
				clientDataJSON,
				authenticatorData: unb64url(r.authenticatorData),
				signature: unb64url(r.signature),
				userHandle: r.userHandle ? unb64url(r.userHandle) : null,
			};
		}
	}
	getClientExtensionResults(): Json {
		return (this.#json.clientExtensionResults as Json) ?? {};
	}
	toJSON(): Json {
		return this.#json;
	}
	static isUserVerifyingPlatformAuthenticatorAvailable(): Promise<boolean> {
		return Promise.resolve(!!phone().passkeys);
	}
	static isConditionalMediationAvailable(): Promise<boolean> {
		return Promise.resolve(false);
	}
	static async getClientCapabilities(): Promise<Record<string, boolean>> {
		const on = !!phone().passkeys;
		return { passkeyPlatformAuthenticator: on, userVerifyingPlatformAuthenticator: on, conditionalGet: false, conditionalCreate: false, hybridTransport: on };
	}
}

let asking = false;

async function passkey(api: 'passkey.create' | 'passkey.get', options: { publicKey?: Json; signal?: { aborted?: boolean }; mediation?: string } | undefined): Promise<PublicKeyCredential | null> {
	if (!options?.publicKey) throw domError('NotSupportedError', 'Only publicKey credentials are supported');
	if (options.signal?.aborted) throw domError('AbortError', 'The operation was aborted');
	if (options.mediation === 'conditional') throw domError('NotSupportedError', 'Conditional mediation is not supported');
	if (!phone().passkeys) throw domError('NotSupportedError', 'Passkeys need iOS 16 or Android 14');
	if (asking) throw domError('InvalidStateError', 'A passkey request is already in progress');
	const json = api === 'passkey.create' ? creationJSON(options.publicKey) : requestJSON(options.publicKey);
	asking = true;
	try {
		const a = await ask(api, json);
		if (a.error) throw failure(a);
		return new PublicKeyCredential(a.value as Json);
	} finally {
		asking = false;
	}
}

const credentials = {
	create: (o?: { publicKey?: Json; signal?: { aborted?: boolean } }) => passkey('passkey.create', o),
	get: (o?: { publicKey?: Json; signal?: { aborted?: boolean }; mediation?: string }) => passkey('passkey.get', o),
	store: () => Promise.reject(domError('NotSupportedError', 'Only passkeys are supported')),
	preventSilentAccess: () => Promise.resolve(),
};
getter('credentials', () => (phone().passkeys ? credentials : undefined));
g.PublicKeyCredential ??= PublicKeyCredential;

// Files: a click on <input type="file"> (or on its label, or input.click())
// opens the picker; the chosen files become the input's files, and input
// and change fire, as in a browser. Cancel fires cancel.

/**
 * One of Tern Native's own texts (a tern.native.* key), for a menu the host
 * shows: in the app's locale when it has src/locales (its own message for
 * the key wins), else in the first of the phone's languages Tern ships.
 * @internal
 */
export function nativeText(key: string, params?: Record<string, unknown>): string {
	if (i18n.locale) return tb(key, params);
	for (const l of phone().languages) {
		const lang = l.split(/[-_]/)[0]!.toLowerCase();
		const t = nativeTexts[lang]?.[key];
		if (t !== undefined) return format(lang, t, params);
	}
	return format('en', nativeTexts.en?.[key] ?? key, params);
}

/**
 * Tells Go the file input's Choose File text, in the app's locale or the
 * phone's language, on document.documentElement (every screen's <html>).
 * @internal
 */
let fileChoose = '';
export function fileTexts(): void {
	const t = nativeText('tern.native.file.button');
	if (t === fileChoose) return;
	fileChoose = t;
	record([7, documentNode().id, 'tern-file-choose', t]);
}

/**
 * The nodes a file menu is shown from, nearest first: the input, then the
 * element tapped and its parents up to the label or input, so the host
 * anchors the menu at the first of them that has a view (an input with
 * opacity: 0 over a button, a label around a hidden input).
 */
function anchors(input: NativeNode, from?: NativeNode): number[] {
	const ids = [input.id];
	for (let n: NativeNode | null = from ?? null; n && n !== input; n = n.parent) {
		if (n.kind === 'element') ids.push(n.id);
		if (n.tag === 'label') break;
	}
	return ids;
}

async function pick(input: NativeNode, from?: NativeNode): Promise<void> {
	const capture = input.getAttribute('capture');
	const labels: Record<string, string> = {};
	for (const k of ['library', 'camera', 'cameraVideo', 'files', 'cancel']) labels[k] = nativeText(`tern.native.file.${k}`);
	const a = await ask('file.pick', {
		accept: input.getAttribute('accept') ?? '',
		multiple: input.hasAttribute('multiple'),
		capture: capture === null ? null : capture || 'environment',
		labels,
		anchor: anchors(input, from),
	});
	if (a.error) {
		console.error(`file picker: ${a.message ?? a.error}`);
		return;
	}
	const picked = (a.value as PickedFile[] | undefined) ?? [];
	if (picked.length === 0) {
		dispatch(input.id, 'cancel');
		return;
	}
	input.files = fileList(picked.map(pickedFile));
	input.setAttribute('value', 'C:\\fakepath\\' + picked[0]!.name);
	// Several files: the input shows "{count} files", as browsers do.
	record([7, input.id, 'tern-files', picked.length > 1 ? nativeText('tern.native.file.count', { count: picked.length }) : '']);
	dispatch(input.id, 'input');
	dispatch(input.id, 'change');
}

setFilePicker((input, from) => void pick(input, from).catch((err) => console.error(err)));

g.Blob ??= Blob;
g.File ??= File;
g.FileReader ??= FileReader;
const U = g.URL as { createObjectURL?: unknown; revokeObjectURL?: unknown } | undefined;
if (U) {
	U.createObjectURL ??= createObjectURL;
	U.revokeObjectURL ??= () => {};
}
