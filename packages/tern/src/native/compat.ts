// Experimental: part of Tern Native's build.
//
// Svelte rejects some markup when a component is compiled for a custom
// renderer: <svelte:head>, <svelte:window>, <svelte:document>,
// <svelte:body>, transitions and animations, {@html}, on: directives, and
// bind: on elements. nativeCompat is a markup preprocessor for the native
// build only (the web build is untouched) that rewrites these so that the
// same components compile for both:
//
//   <svelte:head>…</svelte:head>   <tern-head>…</tern-head>: an element the
//                                  host doesn't show, whose <title> is the
//                                  screen's title
//   <svelte:window …/>, <svelte:document …/>, <svelte:body …/>
//                                  removed: there is no window
//   transition:fn={p}, in:, out:   tern-transition={[fn, p]}, tern-in,
//   animate:fn={p}                 tern-out, tern-animate: the renderer
//                                  runs them as native animations
//                                  (motion.ts); |local and |global are
//                                  dropped
//   {@html x}                      x's text, without tags
//   on:click={f}                   onclick={f} (modifiers are dropped)
//   bind:x={v} on an element       x={v}, one way
//   bind:clientWidth={w}, …        tern-measure={{ clientWidth: (v) => { w = v }, … }}:
//                                  the renderer measures the element
//                                  with Go's layout (the sizes, and
//                                  contentRect and the box sizes);
//                                  other bindings that read the page or
//                                  media (scrollX, online, currentTime,
//                                  …) are removed
//
// It runs after nativeBind, which rewrites bind:value, bind:checked and
// bind:group into handlers.
import { parse, type PreprocessorGroup } from 'svelte/compiler';

interface Edit {
	start: number;
	end: number;
	text: string;
}

// Bindings of an element's size, which the renderer measures
// (tern-measure).
const SIZES = new Set([
	'clientWidth',
	'clientHeight',
	'offsetWidth',
	'offsetHeight',
	'contentRect',
	'contentBoxSize',
	'borderBoxSize',
	'devicePixelContentBoxSize',
]);

// Bindings that read the page, the window or media: they have no one-way
// attribute to fall back to, and are removed.
const MEASURES = new Set([
	'scrollX',
	'scrollY',
	'innerWidth',
	'innerHeight',
	'outerWidth',
	'outerHeight',
	'online',
	'focused',
	'buffered',
	'played',
	'seekable',
	'duration',
	'currentTime',
	'paused',
	'volume',
	'naturalWidth',
	'naturalHeight'
]);

type Node = { type?: string; start: number; end: number; name?: string; [k: string]: unknown };

/** Rewrites what a custom renderer rejects; null when there is nothing to rewrite. Experimental. */
export function rewriteCompat(source: string): string | null {
	if (!/svelte:(head|window|document|body)|transition:|\bin:|\bout:|animate:|@html|\bon:|bind:/.test(source)) return null;
	const masked = source.replace(/(<style\b[^>]*>)([\s\S]*?)(<\/style>)/g, (_m, open: string, body: string, close: string) => open + body.replace(/[^\n]/g, ' ') + close);
	let ast: { fragment: unknown };
	try {
		ast = parse(masked, { modern: true }) as unknown as { fragment: unknown };
	} catch {
		return null; // Svelte reports the error itself
	}
	const edits: Edit[] = [];
	const visit = (value: unknown): void => {
		if (Array.isArray(value)) {
			for (const v of value) visit(v);
			return;
		}
		if (!value || typeof value !== 'object') return;
		const n = value as Node;
		switch (n.type) {
			case 'SvelteHead': {
				edits.push({ start: n.start, end: n.start + '<svelte:head'.length, text: '<tern-head' });
				const close = source.lastIndexOf('</svelte:head>', n.end);
				if (close >= n.start) edits.push({ start: close, end: close + '</svelte:head>'.length, text: '</tern-head>' });
				break;
			}
			case 'SvelteWindow':
			case 'SvelteDocument':
			case 'SvelteBody':
				edits.push({ start: n.start, end: n.end, text: '' });
				return;
			case 'TransitionDirective':
			case 'AnimateDirective': {
				const expr = n.expression as Node | null;
				const attr =
					n.type === 'AnimateDirective' ? 'tern-animate' : n.intro && n.outro ? 'tern-transition' : n.intro ? 'tern-in' : 'tern-out';
				const args = expr ? `${n.name}, ${source.slice(expr.start, expr.end)}` : n.name;
				edits.push({ start: n.start, end: n.end, text: `${attr}={[${args}]}` });
				return;
			}
			case 'HtmlTag': {
				const expr = n.expression as Node;
				const code = source.slice(expr.start, expr.end);
				edits.push({ start: n.start, end: n.end, text: `{String(${code} ?? '').replace(/<[^>]*>/g, '')}` });
				return;
			}
			case 'RegularElement':
			case 'SvelteElement': {
				const sizes: string[] = [];
				let first: Node | null = null;
				for (const a of (n.attributes as Node[]) ?? []) {
					if (a.type === 'BindDirective' && SIZES.has(a.name!)) {
						const expr = a.expression as Node;
						sizes.push(`${a.name}: (__tern_v) => { ${source.slice(expr.start, expr.end)} = __tern_v; }`);
						if (!first) first = a;
						else edits.push({ start: a.start, end: a.end, text: '' });
						continue;
					}
					if (a.type === 'OnDirective') {
						const expr = a.expression as Node | null;
						edits.push({ start: a.start, end: a.end, text: expr ? `on${a.name}={${source.slice(expr.start, expr.end)}}` : '' });
					} else if (a.type === 'BindDirective' && a.name !== 'this') {
						const expr = a.expression as Node;
						if (MEASURES.has(a.name!)) edits.push({ start: a.start, end: a.end, text: '' });
						else edits.push({ start: a.start, end: a.end, text: `${a.name}={${source.slice(expr.start, expr.end)}}` });
					}
				}
				if (first) edits.push({ start: first.start, end: first.end, text: `tern-measure={{ ${sizes.join(', ')} }}` });
				break;
			}
		}
		for (const [k, v] of Object.entries(n)) {
			if (k === 'metadata' || k === 'expression') continue;
			if (v && typeof v === 'object') visit(v);
		}
	};
	visit(ast.fragment);
	if (edits.length === 0) return null;
	edits.sort((a, b) => b.start - a.start);
	let out = source;
	let last = Infinity;
	for (const e of edits) {
		if (e.end > last) continue; // inside one already rewritten
		out = out.slice(0, e.start) + e.text + out.slice(e.end);
		last = e.start;
	}
	return out;
}

/**
 * A Svelte preprocessor that rewrites the markup a custom renderer rejects
 * (see the top of this module). Use it only in the native build, after
 * nativeBind. Experimental.
 */
export function nativeCompat(): PreprocessorGroup {
	return {
		name: 'tern-native-compat',
		markup({ content }) {
			const code = rewriteCompat(content);
			return code == null ? undefined : { code };
		}
	};
}
