// Experimental: part of Tern Native.
//
// Blob, File, FileList and FileReader for the native engines, which have
// none. A file the user picked (<input type="file">) stays on disk, in the
// app's container: its File has the path, and its bytes are read through
// the host only when the app asks (arrayBuffer, text), so a photo of
// several megabytes costs nothing until then. An upload streams it from
// disk (fetch with FormData, see web.ts), and URL.createObjectURL gives
// the image view a file: URL, which the host decodes at the size it shows.
import { host } from './timers.js';

const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
const B64_INDEX = new Uint8Array(128);
for (let i = 0; i < B64.length; i++) B64_INDEX[B64.charCodeAt(i)] = i;

/** Encodes bytes as base64. Experimental. */
export function toBase64(b: Uint8Array): string {
	let out = '';
	const n = b.length;
	let i = 0;
	for (; i + 2 < n; i += 3) {
		const v = (b[i]! << 16) | (b[i + 1]! << 8) | b[i + 2]!;
		out += B64[v >> 18]! + B64[(v >> 12) & 63]! + B64[(v >> 6) & 63]! + B64[v & 63]!;
	}
	if (i < n) {
		const v = (b[i]! << 16) | ((i + 1 < n ? b[i + 1]! : 0) << 8);
		out += B64[v >> 18]! + B64[(v >> 12) & 63]! + (i + 1 < n ? B64[(v >> 6) & 63]! : '=') + '=';
	}
	return out;
}

/** Decodes base64 into bytes. Experimental. */
export function fromBase64(s: string): Uint8Array {
	let len = s.length;
	while (len > 0 && s.charCodeAt(len - 1) === 61) len--; // '='
	const out = new Uint8Array(Math.floor((len * 3) / 4));
	let o = 0;
	let i = 0;
	for (; i + 3 < len; i += 4) {
		const v =
			(B64_INDEX[s.charCodeAt(i)]! << 18) | (B64_INDEX[s.charCodeAt(i + 1)]! << 12) | (B64_INDEX[s.charCodeAt(i + 2)]! << 6) | B64_INDEX[s.charCodeAt(i + 3)]!;
		out[o++] = v >> 16;
		out[o++] = (v >> 8) & 255;
		out[o++] = v & 255;
	}
	if (len - i >= 2) {
		const v = (B64_INDEX[s.charCodeAt(i)]! << 18) | (B64_INDEX[s.charCodeAt(i + 1)]! << 12) | (len - i > 2 ? B64_INDEX[s.charCodeAt(i + 2)]! << 6 : 0);
		out[o++] = v >> 16;
		if (len - i > 2) out[o++] = (v >> 8) & 255;
	}
	return out;
}

type BlobPart = string | ArrayBuffer | ArrayBufferView | Blob;

function utf8(s: string): Uint8Array {
	return new TextEncoder().encode(s);
}

function concat(list: Uint8Array[]): Uint8Array {
	if (list.length === 1) return list[0]!;
	let n = 0;
	for (const b of list) n += b.length;
	const out = new Uint8Array(n);
	let o = 0;
	for (const b of list) {
		out.set(b, o);
		o += b.length;
	}
	return out;
}

/**
 * The web's Blob: bytes in memory, or a file the user picked, on disk.
 * Experimental.
 */
export class Blob {
	readonly type: string;
	/** @internal The bytes, for a blob in memory. */
	_data: Uint8Array | null = null;
	/** @internal The file, for a picked one; its bytes are read when asked for. */
	_path = '';
	/** @internal */
	_size = 0;

	constructor(parts: BlobPart[] = [], options: { type?: string } = {}) {
		this.type = String(options.type ?? '').toLowerCase();
		const list: Uint8Array[] = [];
		for (const p of parts) {
			if (typeof p === 'string') list.push(utf8(p));
			else if (p instanceof Blob) list.push(p._bytes());
			else if (p instanceof ArrayBuffer) list.push(new Uint8Array(p.slice(0)));
			else if (ArrayBuffer.isView(p)) list.push(new Uint8Array(p.buffer.slice(p.byteOffset, p.byteOffset + p.byteLength) as ArrayBuffer));
			else list.push(utf8(String(p)));
		}
		this._data = list.length ? concat(list) : new Uint8Array(0);
		this._size = this._data.length;
	}

	get size(): number {
		return this._size;
	}

	/** @internal The bytes, read from the file of a picked one. */
	_bytes(): Uint8Array {
		if (this._data) return this._data;
		return fromBase64(String(host('file', 'read', this._path)));
	}

	async arrayBuffer(): Promise<ArrayBuffer> {
		const b = this._bytes();
		return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength) as ArrayBuffer;
	}
	async bytes(): Promise<Uint8Array> {
		return new Uint8Array(await this.arrayBuffer());
	}
	async text(): Promise<string> {
		if (!this._data) return String(host('file', 'text', this._path));
		return new TextDecoder().decode(this._data);
	}
	slice(start = 0, end = this.size, type = ''): Blob {
		const n = this.size;
		const from = start < 0 ? Math.max(n + start, 0) : Math.min(start, n);
		const to = end < 0 ? Math.max(n + end, 0) : Math.min(end, n);
		const b = new Blob([], { type });
		b._data = this._bytes().slice(from, Math.max(from, to));
		b._size = b._data.length;
		return b;
	}
}

/** The web's File: a Blob with a name. Experimental. */
export class File extends Blob {
	readonly name: string;
	readonly lastModified: number;
	readonly webkitRelativePath = '';
	constructor(parts: BlobPart[], name: string, options: { type?: string; lastModified?: number } = {}) {
		super(parts, options);
		this.name = String(name);
		this.lastModified = options.lastModified ?? Date.now();
	}
}

/** A file the host picked: its path in the app's container. Experimental. */
export interface PickedFile {
	path: string;
	name: string;
	type: string;
	size: number;
	lastModified?: number;
}

/** A File for a file the user picked, read from disk when asked. Experimental. */
export function pickedFile(f: PickedFile): File {
	const file = new File([], f.name, { type: f.type, lastModified: f.lastModified });
	file._data = null;
	file._path = f.path;
	file._size = f.size;
	return file;
}

/** The web's FileList: an input's files. Experimental. */
export type FileList = File[] & { item(i: number): File | null };

/** Makes a FileList. Experimental. */
export function fileList(files: File[]): FileList {
	const list = files.slice() as FileList;
	list.item = (i: number) => list[i] ?? null;
	return list;
}

/** A blob's data: URL. Experimental. */
export function dataURL(b: Blob): string {
	return `data:${b.type || 'application/octet-stream'};base64,${toBase64(b._bytes())}`;
}

/**
 * URL.createObjectURL: a picked file's file: URL, which the host's image
 * view loads from disk; a blob in memory as a data: URL. Experimental.
 */
export function createObjectURL(b: Blob): string {
	if (!b._data && b._path) return 'file://' + encodeURI(b._path);
	return dataURL(b);
}

type ReaderHandler = ((this: FileReader, e: { type: string; target: FileReader }) => void) | null;

/** The web's FileReader. Experimental. */
export class FileReader {
	static readonly EMPTY = 0;
	static readonly LOADING = 1;
	static readonly DONE = 2;
	readyState = 0;
	result: string | ArrayBuffer | null = null;
	error: Error | null = null;
	onloadstart: ReaderHandler = null;
	onprogress: ReaderHandler = null;
	onload: ReaderHandler = null;
	onerror: ReaderHandler = null;
	onabort: ReaderHandler = null;
	onloadend: ReaderHandler = null;
	/** @internal */
	_listeners: Record<string, ((e: { type: string; target: FileReader }) => void)[]> = {};
	/** @internal */
	_run = 0;

	addEventListener(type: string, fn: (e: { type: string; target: FileReader }) => void): void {
		(this._listeners[type] ??= []).push(fn);
	}
	removeEventListener(type: string, fn: (e: { type: string; target: FileReader }) => void): void {
		const l = this._listeners[type];
		if (l) this._listeners[type] = l.filter((f) => f !== fn);
	}
	/** @internal */
	_fire(type: string): void {
		const e = { type, target: this };
		const on = (this as unknown as Record<string, ReaderHandler>)['on' + type];
		if (on) on.call(this, e);
		for (const f of this._listeners[type] ?? []) f.call(this, e);
	}
	/** @internal */
	_read(b: Blob, as: (b: Blob) => string | ArrayBuffer): void {
		if (this.readyState === 1) throw new Error('InvalidStateError: the reader is busy');
		this.readyState = 1;
		this.result = null;
		this.error = null;
		const run = ++this._run;
		this._fire('loadstart');
		void Promise.resolve().then(() => {
			if (run !== this._run) return;
			try {
				this.result = as(b);
				this.readyState = 2;
				this._fire('load');
			} catch (err) {
				this.error = err instanceof Error ? err : new Error(String(err));
				this.readyState = 2;
				this._fire('error');
			}
			this._fire('loadend');
		});
	}
	readAsArrayBuffer(b: Blob): void {
		this._read(b, (x) => {
			const d = x._bytes();
			return d.buffer.slice(d.byteOffset, d.byteOffset + d.byteLength) as ArrayBuffer;
		});
	}
	readAsText(b: Blob): void {
		this._read(b, (x) => (x._data ? new TextDecoder().decode(x._data) : String(host('file', 'text', x._path))));
	}
	readAsDataURL(b: Blob): void {
		this._read(b, dataURL);
	}
	abort(): void {
		if (this.readyState !== 1) return;
		this._run++;
		this.readyState = 2;
		this.result = null;
		this._fire('abort');
		this._fire('loadend');
	}
}
