// Experimental: part of Tern Native.
//
// Svelte's transitions and animations, as native animations. The native
// build rewrites transition:fn={p}, in:, out: and animate: into
// attributes (compat.ts) that the renderer hands here: a transition is
// run once, now, against a neutral element (opacity 1, no transform, 100
// pixels square), and the CSS it writes at each frame is what goes to Go,
// which turns it into the channels a view animates (opacity, translation,
// scale, rotation, height) for the element's real size. The host then
// animates by itself: no JavaScript or Go runs during an animation.
//
// What a transition does in tick, rather than css, isn't seen. An
// animation (animate:) is taken as a FLIP: its delay, easing and duration
// (also a duration that depends on the distance) are kept, and the host
// moves the view from where it was to where it is.

/** A transition's or animation's function, as Svelte calls it. */
type MotionFn = (node: unknown, params: unknown, options?: unknown) => unknown;

interface Config {
	delay?: number;
	duration?: number | ((d: number) => number);
	easing?: (t: number) => number;
	css?: (t: number, u: number) => string;
}

/** What a neutral element's computed style says. */
const neutral: Record<string, string> = {
	opacity: '1',
	transform: 'none',
	transformOrigin: '50px 50px',
	filter: 'none',
	display: 'block',
	height: '100px',
	width: '100px',
	zoom: '1',
	paddingTop: '0px',
	paddingBottom: '0px',
	paddingLeft: '0px',
	paddingRight: '0px',
	marginTop: '0px',
	marginBottom: '0px',
	marginLeft: '0px',
	marginRight: '0px',
	borderTopWidth: '0px',
	borderBottomWidth: '0px',
	borderLeftWidth: '0px',
	borderRightWidth: '0px',
	strokeLinecap: 'butt',
	strokeWidth: '1'
};

/** The size the neutral element has, which height and width frames are fractions of. */
export const NEUTRAL_SIZE = 100;

// run calls fn on a stand-in of node whose style and size are neutral.
function run(node: object, fn: MotionFn, params: unknown, options: unknown): Config | null {
	const g = globalThis as { getComputedStyle?: unknown };
	const before = g.getComputedStyle;
	const style = new Proxy(neutral, { get: (t, k) => (typeof k === 'string' && k in t ? t[k] : '') });
	g.getComputedStyle = () => style;
	const stand = Object.create(node, {
		clientWidth: { value: NEUTRAL_SIZE },
		clientHeight: { value: NEUTRAL_SIZE },
		currentCSSZoom: { value: 1 },
		getTotalLength: { value: () => 0 },
		getBoundingClientRect: { value: () => ({ left: 0, top: 0, x: 0, y: 0, width: NEUTRAL_SIZE, height: NEUTRAL_SIZE, right: NEUTRAL_SIZE, bottom: NEUTRAL_SIZE }) }
	});
	try {
		let c = fn(stand, params ?? {}, options);
		// A deferred transition (crossfade) is a function of its options.
		if (typeof c === 'function') c = (c as (o: unknown) => unknown)(options);
		return c && typeof c === 'object' ? (c as Config) : null;
	} catch {
		return null;
	} finally {
		g.getComputedStyle = before;
	}
}

const linear = (t: number) => t;

// frames is how many steps Svelte samples a transition of d milliseconds in.
function frames(d: number): number {
	return Math.max(1, Math.min(60, Math.ceil(d / (1000 / 60))));
}

const round = (v: number) => Math.round(v * 1e4) / 1e4;

/**
 * The spec of an intro ('in') or outro ('out') of fn with params on node,
 * as Go reads it: JSON, {d: duration, l: delay (milliseconds), f: [the
 * CSS of each frame]}; null when it has nothing to animate.
 */
export function transitionSpec(node: object, fn: MotionFn, params: unknown, dir: 'in' | 'out'): string | null {
	if (typeof fn !== 'function') return null;
	const c = run(node, fn, params, { direction: dir });
	if (!c || typeof c.css !== 'function') return null;
	const d = typeof c.duration === 'function' ? c.duration(0) : (c.duration ?? 0);
	if (!(d > 0)) return null;
	const easing = c.easing ?? linear;
	const n = frames(d);
	const f: string[] = [];
	for (let i = 0; i <= n; i++) {
		const e = easing(i / n);
		const t = dir === 'in' ? e : 1 - e;
		f.push(String(c.css(t, 1 - t)).replace(/\s+/g, ' ').trim());
	}
	return JSON.stringify({ d: Math.round(d), l: Math.round(c.delay ?? 0), f });
}

/** The distances (pixels) at which an animation's duration is asked for. */
const DISTANCES = [0, 25, 50, 100, 200, 400, 800, 1600, 3200];

/**
 * The spec of an animation (animate:) of fn with params, as Go reads it:
 * JSON, {l: delay, e: [the easing at each frame], ds: [[distance,
 * duration], …]}; null when it has nothing to animate.
 */
export function flipSpec(node: object, fn: MotionFn, params: unknown): string | null {
	if (typeof fn !== 'function') return null;
	const ds: [number, number][] = [];
	let config: Config | null = null;
	for (const dist of DISTANCES) {
		const from = { left: 0, top: dist, x: 0, y: dist, width: NEUTRAL_SIZE, height: NEUTRAL_SIZE, right: NEUTRAL_SIZE, bottom: dist + NEUTRAL_SIZE };
		const to = { left: 0, top: 0, x: 0, y: 0, width: NEUTRAL_SIZE, height: NEUTRAL_SIZE, right: NEUTRAL_SIZE, bottom: NEUTRAL_SIZE };
		const c = run(node, fn, { from, to }, params);
		if (!c) return null;
		config ??= c;
		const d = typeof c.duration === 'function' ? c.duration(dist) : (c.duration ?? 0);
		ds.push([dist, Math.round(Number.isFinite(d) ? d : 0)]);
	}
	if (!config || ds.every(([, d]) => !(d > 0))) return null;
	const easing = config.easing ?? linear;
	const n = 60;
	const e: number[] = [];
	for (let i = 0; i <= n; i++) e.push(round(easing(i / n)));
	return JSON.stringify({ l: Math.round(config.delay ?? 0), e, ds });
}

// Specs already sent, by their text: a spec goes once, and then as #n,
// its number in the order sent (Go numbers them alike).
const sent = new Map<string, number>();

/** The spec as it goes in an operation: itself the first time, then #n. */
export function specRef(spec: string): string {
	const n = sent.get(spec);
	if (n != null) return '#' + n;
	sent.set(spec, sent.size);
	return spec;
}
