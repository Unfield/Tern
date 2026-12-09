// Helpers for JsonViewer: the kind of a JSON value and the path to it.

export type JsonKind = 'object' | 'array' | 'string' | 'number' | 'boolean' | 'null';

/** One step of a path: a key of an object or an index of an array. */
export type JsonSegment = string | number;

/** What kind of JSON value v is. Anything that isn't JSON counts as null. */
export function jsonKind(v: unknown): JsonKind {
	if (Array.isArray(v)) return 'array';
	if (v === null || v === undefined) return 'null';
	switch (typeof v) {
		case 'object':
			return 'object';
		case 'string':
			return 'string';
		case 'number':
		case 'bigint':
			return 'number';
		case 'boolean':
			return 'boolean';
		default:
			return 'null';
	}
}

const ident = /^[A-Za-z_$][A-Za-z0-9_$]*$/;

/** The path to a value, as in JSONPath: $.items[0].id, or $["a b"] for keys that aren't names. */
export function jsonPath(segments: readonly JsonSegment[]): string {
	let out = '$';
	for (const s of segments) {
		if (typeof s === 'number') out += `[${s}]`;
		else if (ident.test(s)) out += `.${s}`;
		else out += `[${JSON.stringify(s)}]`;
	}
	return out;
}

/** A key as a row shows it: bare if it is a name, else quoted. */
export function jsonKey(k: JsonSegment): string {
	return typeof k === 'number' || ident.test(k) ? String(k) : JSON.stringify(k);
}

/** The text a copy button copies: strings as they are, everything else as JSON. */
export function jsonCopyText(v: unknown): string {
	if (typeof v === 'string') return v;
	if (v === undefined) return 'null';
	return JSON.stringify(v, (_k, x: unknown) => (typeof x === 'bigint' ? x.toString() : x), 2) ?? 'null';
}

/** A value as it is shown in a row: strings quoted, numbers and literals as JSON writes them. */
export function jsonText(v: unknown): string {
	switch (jsonKind(v)) {
		case 'string':
			return JSON.stringify(v);
		case 'number':
			return typeof v === 'number' && !Number.isFinite(v) ? 'null' : String(v);
		case 'boolean':
			return String(v);
		case 'null':
			return 'null';
		default:
			return '';
	}
}
