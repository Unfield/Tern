// Experimental: part of Tern Native's build.
//
// Svelte rejects bind: on elements when a component is compiled for a
// custom renderer. nativeBind is a markup preprocessor for the native build
// only (the web build keeps real bindings) that rewrites the common form
// bindings into an attribute plus an event handler, which the native
// renderer supports:
//
//   bind:value={x}    value={x} oninput={(e) => { x = e.target.value }}
//                     (onchange on <select>; a number for type number/range)
//   bind:checked={x}  checked={x} onchange={(e) => { x = e.target.checked }}
//   bind:group={g}    checked={g === v} (radio) or checked={g.includes(v)}
//                     (checkbox), and an onchange that updates g
//   bind:files={f}    onchange={(e) => { f = e.target.files }} (a file
//                     input; the picker sets the files)
//
// on <input>, <textarea> and <select>. A handler the element already has
// (oninput, onchange) runs after the assignment. Other bindings, such as
// bind:this (which custom renderers support) or bind:clientWidth (which
// they don't), are left for Svelte to accept or reject.
import { parse, type AST } from 'svelte/compiler';
import type { PreprocessorGroup } from 'svelte/compiler';

// The event parameter of generated handlers, named so it can't shadow a
// variable the bound expression uses.
const E = '__tern_e';

const FORM_ELEMENTS = new Set(['input', 'textarea', 'select']);
const REWRITTEN = new Set(['value', 'checked', 'group', 'files']);

interface Edit {
	start: number;
	end: number;
	text: string;
}

/** An error in a binding the rewrite can't handle, with its position. Experimental. */
export class NativeBindError extends Error {
	constructor(
		message: string,
		readonly filename: string | undefined,
		readonly line: number,
		readonly column: number,
	) {
		super(`${filename ?? '(component)'}:${line}:${column}: ${message}`);
		this.name = 'NativeBindError';
	}
}

/**
 * The bind: rewrite on its own: returns the component's source with the
 * form bindings rewritten, or null when there is nothing to rewrite. Throws
 * a NativeBindError for a binding it can't rewrite (bind:group without a
 * static type or a value). Experimental.
 */
export function rewriteBinds(source: string, filename?: string): string | null {
	return rewrite(source, filename)?.code ?? null;
}

function rewrite(source: string, filename?: string): { code: string; edits: Edit[] } | null {
	if (!source.includes('bind:')) return null;
	const ast = parse(maskStyles(source), { modern: true });
	const edits: Edit[] = [];
	walk(ast.fragment, (el) => {
		edits.push(...rewriteElement(el, source, filename));
	});
	if (edits.length === 0) return null;
	edits.sort((a, b) => b.start - a.start);
	let out = source;
	for (const e of edits) out = out.slice(0, e.start) + e.text + out.slice(e.end);
	return { code: out, edits };
}

/**
 * A Svelte preprocessor that makes bind:value, bind:checked and bind:group
 * on <input>, <textarea> and <select> work when components are compiled
 * for a custom renderer. Use it only in the native build. Experimental.
 */
export function nativeBind(): PreprocessorGroup {
	return {
		name: 'tern-native-bind',
		markup({ content, filename }) {
			const r = rewrite(content, filename);
			// The map keeps the component's lines in the bundle's source map,
			// for errors in tern native dev.
			return r == null ? undefined : { code: r.code, map: editMap(content, r.edits, filename) };
		},
	};
}

const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';

function vlq(n: number): string {
	let v = n < 0 ? (-n << 1) | 1 : n << 1;
	let out = '';
	do {
		let d = v & 31;
		v >>>= 5;
		if (v > 0) d |= 32;
		out += B64[d];
	} while (v > 0);
	return out;
}

/**
 * editMap is the source map of applying edits (any order) to source: text
 * outside the edits maps to itself, and an edit's text to where it starts.
 */
function editMap(source: string, edits: Edit[], filename = 'input.svelte') {
	const sorted = [...edits].sort((a, b) => a.start - b.start);
	const lines: string[] = [];
	let seg: string[] = [];
	let genCol = 0;
	let prevGenCol = 0;
	let prevLine = 0;
	let prevCol = 0;
	let srcLine = 0;
	let srcCol = 0;
	const mark = (line: number, col: number) => {
		seg.push(vlq(genCol - prevGenCol) + 'A' + vlq(line - prevLine) + vlq(col - prevCol));
		prevGenCol = genCol;
		prevLine = line;
		prevCol = col;
	};
	const newline = () => {
		lines.push(seg.join(','));
		seg = [];
		genCol = 0;
		prevGenCol = 0;
	};
	// copy emits source[from, to), which is unchanged.
	const copy = (from: number, to: number) => {
		mark(srcLine, srcCol);
		for (let i = from; i < to; i++) {
			if (source[i] === '\n') {
				newline();
				srcLine++;
				srcCol = 0;
				if (i + 1 < to) mark(srcLine, 0);
			} else {
				genCol++;
				srcCol++;
			}
		}
	};
	let at = 0;
	for (const e of sorted) {
		copy(at, e.start);
		const line = srcLine;
		const col = srcCol;
		mark(line, col);
		for (let i = 0; i < e.text.length; i++) {
			if (e.text[i] === '\n') {
				newline();
				mark(line, col);
			} else genCol++;
		}
		for (let i = e.start; i < e.end; i++) {
			if (source[i] === '\n') {
				srcLine++;
				srcCol = 0;
			} else srcCol++;
		}
		at = e.end;
	}
	copy(at, source.length);
	lines.push(seg.join(','));
	return { version: 3, sources: [filename], sourcesContent: [source], names: [], mappings: lines.join(';') };
}

// The parser reads <style> as CSS, which fails on SCSS and the like; blank
// it out, keeping offsets.
function maskStyles(source: string): string {
	return source.replace(/(<style\b[^>]*>)([\s\S]*?)(<\/style>)/g, (_m, open: string, body: string, close: string) => open + body.replace(/[^\n]/g, ' ') + close);
}

function walk(value: unknown, visit: (el: AST.RegularElement) => void): void {
	if (Array.isArray(value)) {
		for (const v of value) walk(v, visit);
		return;
	}
	if (!value || typeof value !== 'object') return;
	const node = value as { type?: unknown };
	if (node.type === 'RegularElement') {
		const el = node as AST.RegularElement;
		if (FORM_ELEMENTS.has(el.name)) visit(el);
	}
	for (const [k, v] of Object.entries(node)) {
		if (k === 'metadata' || k === 'expression' || k === 'attributes') continue;
		if (v && typeof v === 'object') walk(v, visit);
	}
}

function rewriteElement(el: AST.RegularElement, source: string, filename: string | undefined): Edit[] {
	const binds = el.attributes.filter((a): a is AST.BindDirective => a.type === 'BindDirective' && REWRITTEN.has(a.name));
	if (binds.length === 0) return [];
	const fail = (at: number, message: string): never => {
		const before = source.slice(0, at).split('\n');
		throw new NativeBindError(message, filename, before.length, (before.at(-1)?.length ?? 0) + 1);
	};
	const attr = (name: string) => el.attributes.find((a): a is AST.Attribute => a.type === 'Attribute' && a.name === name);
	const type = staticValue(attr('type'));

	const edits: Edit[] = [];
	// Statements per event, in binding order.
	const handlers = new Map<string, string[]>();
	const on = (event: string, stmt: string) => {
		const list = handlers.get(event) ?? [];
		list.push(stmt);
		handlers.set(event, list);
	};

	for (const b of binds) {
		const expr = bindExpression(b, source);
		const get = expr.get;
		const set = expr.set;
		let replacement: string;
		if (b.name === 'value') {
			const numeric = el.name === 'input' && (type === 'number' || type === 'range');
			let read = numeric ? `${E}.target.value === '' ? null : +${E}.target.value` : `${E}.target.value`;
			// <select multiple>: an array of the selected options' values.
			if (el.name === 'select' && attr('multiple')) read = `Array.from(${E}.target.selectedOptions, (__tern_o) => __tern_o.value)`;
			replacement = `value={${get}}`;
			on(el.name === 'select' ? 'change' : 'input', set(read));
		} else if (b.name === 'checked') {
			replacement = `checked={${get}}`;
			on('change', set(`${E}.target.checked`));
		} else if (b.name === 'files') {
			// The files come from the picker; the app can't set them.
			replacement = '';
			on('change', set(`${E}.target.files`));
		} else {
			if (el.name !== 'input' || (type !== 'radio' && type !== 'checkbox')) {
				fail(b.start, 'bind:group needs <input type="radio"> or <input type="checkbox"> with a static type in the native build');
			}
			const v = valueExpression(attr('value'), source);
			if (v == null) fail(b.start, 'bind:group needs a value attribute (static text or a single {expression}) in the native build');
			if (type === 'radio') {
				replacement = `checked={${get} === ${v}}`;
				on('change', `if (${E}.target.checked) ${set(String(v))}`);
			} else {
				replacement = `checked={${get}.includes(${v})}`;
				on('change', set(`${E}.target.checked ? [...${get}, ${v}] : ${get}.filter((__tern_v) => __tern_v !== ${v})`));
			}
		}
		edits.push({ start: b.start, end: b.end, text: replacement });
	}

	const last = binds[binds.length - 1]!.end;
	for (const [event, stmts] of handlers) {
		const name = `on${event}`;
		const existing = attr(name);
		let call = '';
		if (existing) {
			const h = existing.value;
			const tag = Array.isArray(h) ? (h.length === 1 && h[0]!.type === 'ExpressionTag' ? h[0] : null) : h === true ? null : h;
			if (!tag) fail(existing.start, `${name} must be a {handler} to combine with bind: in the native build`);
			call = ` (${slice(source, tag!.expression)})?.(${E});`;
		}
		const text = `${name}={(${E}) => { ${stmts.join('; ')};${call} }}`;
		if (existing) edits.push({ start: existing.start, end: existing.end, text });
		else edits.push({ start: last, end: last, text: ' ' + text });
	}
	return edits;
}

interface BoundExpression {
	/** Reads the bound value. */
	get: string;
	/** Returns a statement that assigns the given expression. */
	set: (value: string) => string;
}

function bindExpression(b: AST.BindDirective, source: string): BoundExpression {
	const ex = b.expression;
	if (ex.type === 'SequenceExpression' && ex.expressions.length === 2) {
		// Function bindings: bind:value={get, set}.
		const [g, s] = ex.expressions;
		const get = `(${slice(source, g!)})()`;
		const setter = slice(source, s!);
		return { get, set: (v) => `(${setter})(${v})` };
	}
	const text = source.slice(b.start, b.end);
	const open = text.indexOf('{');
	// bind:value is short for bind:value={value}.
	const target = open < 0 ? b.name : text.slice(open + 1, text.lastIndexOf('}')).trim();
	return { get: target, set: (v) => `${target} = ${v}` };
}

function staticValue(a: AST.Attribute | undefined): string | undefined {
	if (!a || !Array.isArray(a.value) || a.value.length !== 1) return undefined;
	const v = a.value[0]!;
	return v.type === 'Text' ? v.data : undefined;
}

// The value attribute as an expression: a string literal for static text,
// the expression of value={x}; null otherwise.
function valueExpression(a: AST.Attribute | undefined, source: string): string | null {
	if (!a || a.value === true) return null;
	const s = staticValue(a);
	if (s !== undefined) return JSON.stringify(s);
	const tag = Array.isArray(a.value) ? (a.value.length === 1 ? a.value[0]! : null) : a.value;
	if (!tag || tag.type !== 'ExpressionTag') return null;
	return `(${slice(source, tag.expression)})`;
}

// The source of a node; the parser adds offsets to estree nodes.
function slice(source: string, node: object): string {
	const n = node as { start: number; end: number };
	return source.slice(n.start, n.end);
}
