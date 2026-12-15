// Experimental: part of Tern Native.
//
// Long lists, progressively. A native build resolves Svelte's client
// runtime (svelte/internal/client) to this module, which is that runtime
// with one change: an {#each} block over a long array renders its first
// FIRST items in the update that creates the block, and the rest after it,
// BATCH at a time, one host timer apart. Opening a screen with a list of a
// thousand rows then costs what a screen of FIRST rows costs, and the rest
// follow over the next frames, as React Native's FlatList renders its
// first rows and then batches.
//
// Only the block's creation is spread out: once every item is rendered,
// the block is Svelte's own, and an array that grows later renders its new
// items at once. Keys, indices, bindings and {:else} are unchanged, since
// the block sees a prefix of the array. Animated blocks (animate:) and
// blocks inside a <select> render everything at once.
// Svelte's client runtime has no type declarations: it is what compiled
// components import, not an API.
// @ts-ignore
import { each as svelteEach, get, set, state } from 'svelte/internal/client';

// @ts-ignore
export * from 'svelte/internal/client';

/** Items an {#each} block renders when it is created. Experimental. */
export const FIRST = 20;
/** Items added per host timer after that. Experimental. */
export const BATCH = 40;

// Svelte's each flags (svelte/src/constants.js).
const EACH_IS_CONTROLLED = 1 << 2;
const EACH_IS_ANIMATED = 1 << 3;

/** A collection as an {#each} block reads it. */
type Collection = ArrayLike<unknown> | Iterable<unknown> | null | undefined;

/** The parts of a native node this module looks at. */
type Anchor = { tag?: string; parent?: Anchor | null } | null | undefined;

// Options take their items from their children, so a <select> gets all
// of them at once.
function inSelect(node: Anchor, controlled: boolean): boolean {
	const parent = controlled ? node : node?.parent;
	const tag = parent?.tag;
	return tag === 'select' || tag === 'optgroup' || tag === 'datalist';
}

/** Svelte's each, with a long array rendered progressively; see above. */
export function each(
	node: unknown,
	flags: number,
	getCollection: () => Collection,
	getKey: unknown,
	render: unknown,
	fallback?: unknown,
): void {
	const run = svelteEach as (...args: unknown[]) => void;
	if ((flags & EACH_IS_ANIMATED) !== 0 || inSelect(node as Anchor, (flags & EACH_IS_CONTROLLED) !== 0)) {
		run(node, flags, getCollection, getKey, render, fallback);
		return;
	}
	// shown is how many items the block renders while it grows. It is
	// state: raising it runs the block again, which renders the new items.
	const shown = state(FIRST);
	let whole = false;
	let armed = false;
	const grow = () => {
		armed = false;
		set(shown, get(shown) + BATCH);
	};
	const view = (): Collection => {
		const c = getCollection();
		if (whole) return c;
		if (!Array.isArray(c)) {
			whole = true;
			return c;
		}
		const n = get(shown);
		// A short array, or one grown to its end: the block is Svelte's from
		// now on (it no longer reads shown).
		if (c.length <= (n === FIRST ? 2 * FIRST : n)) {
			whole = true;
			return c;
		}
		if (!armed) {
			armed = true;
			setTimeout(grow, 0);
		}
		return c.slice(0, n);
	};
	run(node, flags, view, getKey, render, fallback);
}
