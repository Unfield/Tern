// Experimental: part of Tern Native.
//
// ResizeObserver and IntersectionObserver over Go's layout. Observing an
// element tells Go (the host function's "observe"); after each layout,
// and after each scroll for intersections, Go sends the elements that
// changed with the host's tick ({k: "resize"} or {k: "intersect"}, see
// package mobile's observe.go), and the observers' callbacks run.
import { host } from './timers.js';
import type { NativeNode } from './renderer.js';

type Callback<E, O> = (entries: E[], observer: O) => void;

interface Watch {
	observer: NativeResizeObserver | NativeIntersectionObserver;
	target: NativeNode;
}

const watches = new Map<number, Watch>();
let nextKey = 1;

function hostObserve(key: number, target: NativeNode, kind: string, options = ''): boolean {
	try {
		// Go looks the element up after the operations of this call.
		host('observe', key, target.id, kind, options);
		return true;
	} catch {
		return false; // no host: a test
	}
}

interface Box {
	w: number;
	h: number;
	cw?: number;
	ch?: number;
	x?: number;
	y?: number;
	in?: boolean;
	ratio?: number;
	root?: [number, number, number, number];
}

const rect = (x: number, y: number, width: number, height: number) => ({ x, y, width, height, top: y, left: x, right: x + width, bottom: y + height });

class NativeResizeObserver {
	#cb: Callback<unknown, NativeResizeObserver>;
	#keys = new Map<NativeNode, number>();
	constructor(cb: Callback<unknown, NativeResizeObserver>) {
		this.#cb = cb;
	}
	observe(target: NativeNode): void {
		if (!target || this.#keys.has(target)) return;
		const key = nextKey++;
		this.#keys.set(target, key);
		watches.set(key, { observer: this, target });
		hostObserve(key, target, 'resize');
	}
	unobserve(target: NativeNode): void {
		const key = this.#keys.get(target);
		if (key === undefined) return;
		this.#keys.delete(target);
		watches.delete(key);
		hostObserve(key, target, '');
	}
	disconnect(): void {
		for (const t of [...this.#keys.keys()]) this.unobserve(t);
	}
	takeRecords(): unknown[] {
		return [];
	}
	/** @internal */
	_deliver(target: NativeNode, b: Box): void {
		const cw = b.cw ?? b.w,
			ch = b.ch ?? b.h;
		const entry = {
			target,
			contentRect: rect(0, 0, cw, ch),
			contentBoxSize: [{ inlineSize: cw, blockSize: ch }],
			borderBoxSize: [{ inlineSize: b.w, blockSize: b.h }],
			devicePixelContentBoxSize: [{ inlineSize: cw, blockSize: ch }],
		};
		this.#cb([entry], this);
	}
}

interface IntersectionOptions {
	root?: NativeNode | null;
	rootMargin?: string;
	threshold?: number | number[];
}

class NativeIntersectionObserver {
	#cb: Callback<unknown, NativeIntersectionObserver>;
	#keys = new Map<NativeNode, number>();
	#options: string;
	readonly root: NativeNode | null;
	readonly rootMargin: string;
	readonly thresholds: number[];
	constructor(cb: Callback<unknown, NativeIntersectionObserver>, o: IntersectionOptions = {}) {
		this.#cb = cb;
		this.root = o.root ?? null;
		this.rootMargin = o.rootMargin ?? '0px';
		const t = o.threshold ?? 0;
		this.thresholds = (Array.isArray(t) ? t : [t]).map(Number).sort((a, b) => a - b);
		const margin = this.rootMargin
			.trim()
			.split(/\s+/)
			.map((m) => parseFloat(m) || 0);
		this.#options = JSON.stringify({ root: this.root?.id ?? 0, margin, thresholds: this.thresholds });
	}
	observe(target: NativeNode): void {
		if (!target || this.#keys.has(target)) return;
		const key = nextKey++;
		this.#keys.set(target, key);
		watches.set(key, { observer: this, target });
		if (!hostObserve(key, target, 'intersect', this.#options)) {
			// No layout to ask (a test): visible, so that lazy content loads.
			void Promise.resolve().then(() => this._deliver(target, { w: 0, h: 0, in: true, ratio: 1 }));
		}
	}
	unobserve(target: NativeNode): void {
		const key = this.#keys.get(target);
		if (key === undefined) return;
		this.#keys.delete(target);
		watches.delete(key);
		hostObserve(key, target, '');
	}
	disconnect(): void {
		for (const t of [...this.#keys.keys()]) this.unobserve(t);
	}
	takeRecords(): unknown[] {
		return [];
	}
	/** @internal */
	_deliver(target: NativeNode, b: Box): void {
		const r = b.root ?? [0, 0, 0, 0];
		const box = rect(b.x ?? 0, b.y ?? 0, b.w, b.h);
		const root = rect(r[0], r[1], r[2], r[3]);
		const ix = Math.max(box.left, root.left),
			iy = Math.max(box.top, root.top);
		const inter = b.in ? rect(ix, iy, Math.max(0, Math.min(box.right, root.right) - ix), Math.max(0, Math.min(box.bottom, root.bottom) - iy)) : rect(0, 0, 0, 0);
		const entry = { target, isIntersecting: !!b.in, intersectionRatio: b.ratio ?? 0, boundingClientRect: box, rootBounds: root, intersectionRect: inter, time: Date.now() };
		this.#cb([entry], this);
	}
}

/** Delivers what Go observed ({k, id, body}, from the host's tick). Experimental. */
export function observed(key: number, body: string): void {
	const w = watches.get(key);
	if (!w) return;
	w.observer._deliver(w.target, JSON.parse(body) as Box);
}

const g = globalThis as Record<string, unknown>;
g.ResizeObserver = NativeResizeObserver;
g.IntersectionObserver = NativeIntersectionObserver;
