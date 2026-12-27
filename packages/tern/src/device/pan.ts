import { fromAction, type Attachment } from 'svelte/attachments';

/** A step of a drag (see pan). Lengths are CSS pixels, velocities pixels per second. */
export interface PanEvent {
	/** start when the drag begins, move while it moves, end or cancel when it stops. */
	phase: 'start' | 'move' | 'end' | 'cancel';
	/** Where the pointer is, in the viewport (clientX, clientY). */
	x: number;
	y: number;
	/** How far it moved since the start: the translation. */
	dx: number;
	dy: number;
	/** How fast it moves now; at the end, how fast it was let go. */
	vx: number;
	vy: number;
}

/** What pan calls for each step of a drag. */
export type PanHandler = (event: PanEvent) => void;

/** The DOM's pointer events, as far as pan reads them. */
interface Pointer {
	pointerId?: number;
	button?: number;
	clientX: number;
	clientY: number;
	timeStamp: number;
}

/** What pan needs of an element: the DOM's, or a Tern Native node. */
interface PanTarget {
	addEventListener(type: string, fn: (event: any) => void): void;
	removeEventListener(type: string, fn: (event: any) => void): void;
	setPointerCapture?(id: number): void;
	style?: unknown;
}

/**
 * A Svelte attachment that reports drags of an element, with their
 * translation and velocity, from Pointer Events: in a browser and, as
 * the same events from the platform's pan recognizer, in Tern Native.
 * The element takes the drag: in a browser it gets `touch-action: none`.
 *
 * ```svelte
 * <div {@attach pan((e) => (offset = e.phase === 'end' ? 0 : e.dx))}>…</div>
 * ```
 *
 * It is also a Svelte action: `use:pan={handler}`.
 */
export function pan(handler: PanHandler): Attachment<HTMLElement>;
export function pan(node: PanTarget, handler: PanHandler): Pan;
export function pan(first: PanTarget | PanHandler, handler?: PanHandler): Attachment<HTMLElement> | Pan {
	return typeof first === 'function' ? fromAction<HTMLElement, PanHandler>(watch, () => first) : watch(first, handler!);
}

interface Pan {
	update(handler: PanHandler): void;
	destroy(): void;
}

function watch(node: PanTarget, handler: PanHandler): Pan {
	let fn = handler;
	let id: number | undefined;
	let x0 = 0;
	let y0 = 0;
	// The last samples, for the velocity: time, x, y.
	let samples: [number, number, number][] = [];

	const style = node.style as { touchAction?: string } | undefined;
	if (style) style.touchAction = 'none';

	function velocity(): [number, number] {
		const last = samples[samples.length - 1];
		if (!last) return [0, 0];
		// Over the last 100 ms, as platforms measure a fling.
		let first = last;
		for (let i = samples.length - 1; i >= 0 && last[0] - samples[i]![0] <= 100; i--) first = samples[i]!;
		const dt = (last[0] - first[0]) / 1000;
		return dt > 0 ? [(last[1] - first[1]) / dt, (last[2] - first[2]) / dt] : [0, 0];
	}

	function emit(phase: PanEvent['phase'], e: Pointer) {
		samples.push([e.timeStamp, e.clientX, e.clientY]);
		if (samples.length > 8) samples = samples.slice(-8);
		const [vx, vy] = phase === 'start' ? [0, 0] : velocity();
		fn({ phase, x: e.clientX, y: e.clientY, dx: e.clientX - x0, dy: e.clientY - y0, vx, vy });
	}

	const down = (e: Pointer) => {
		if (id !== undefined || (e.button !== undefined && e.button !== 0)) return;
		id = e.pointerId ?? 1;
		x0 = e.clientX;
		y0 = e.clientY;
		samples = [];
		node.setPointerCapture?.(id);
		emit('start', e);
	};
	const move = (e: Pointer) => {
		if (id === undefined || (e.pointerId ?? 1) !== id) return;
		emit('move', e);
	};
	const up = (e: Pointer) => {
		if (id === undefined || (e.pointerId ?? 1) !== id) return;
		id = undefined;
		emit('end', e);
	};
	const cancel = (e: Pointer) => {
		if (id === undefined || (e.pointerId ?? 1) !== id) return;
		id = undefined;
		emit('cancel', e);
	};
	node.addEventListener('pointerdown', down);
	node.addEventListener('pointermove', move);
	node.addEventListener('pointerup', up);
	node.addEventListener('pointercancel', cancel);
	return {
		update(h: PanHandler) {
			fn = h;
		},
		destroy() {
			node.removeEventListener('pointerdown', down);
			node.removeEventListener('pointermove', move);
			node.removeEventListener('pointerup', up);
			node.removeEventListener('pointercancel', cancel);
		},
	};
}
