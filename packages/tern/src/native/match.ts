// Experimental: part of Tern Native.
//
// Route matching on the device. tern gen writes every route, in the
// server's matching order, to .tern/generated/native-routes.js: its
// regular expression (the same one the server's router uses), its
// parameters and whether it needs its server (a Load, actions, a layout
// load, an Access rule that keeps someone out, or no page). The native
// router renders the pages that don't need it on the device, with no
// request: offline, and without any server at all.

/** A route as tern gen writes it to native-routes.js. Experimental. */
export interface NativeRoute {
	/** The route's ID, as in the client manifest: "/notes/id.param". */
	id: string;
	/** The regular expression for a normalized path (see normalize). */
	re: string;
	/** The parameters in order: name, kind (param, optional, rest), matcher. */
	params: [string, string, string][];
	/** Whether the page renders only with its server. */
	server: boolean;
}

/** What a path matched. Experimental. */
export interface RouteMatch {
	id: string;
	params: Record<string, string>;
	server: boolean;
	/** A parameter has one of the app's own matchers, which only the server can run. */
	unsure?: boolean;
}

/** The matchers Tern has built in; an app's own run in Go only. */
const builtin: Record<string, (v: string) => boolean> = {
	integer(v) {
		const m = /^([+-]?)0*(\d{1,19})$/.exec(v);
		if (!m) return false;
		const digits = m[2]!;
		if (digits.length < 19) return true;
		// Go's strconv.ParseInt(v, 10, 64): the int64 range.
		return digits <= (m[1] === '-' ? '9223372036854775808' : '9223372036854775807');
	},
	uuid: (v) => /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/.test(v)
};

/**
 * normalize decodes each segment of an escaped path and escapes only "%"
 * and "/" again, as the server's router does (internal/routes), without
 * the trailing slash: "/" is "". Null if a segment doesn't decode.
 */
export function normalize(path: string): string | null {
	if (!path.startsWith('/')) return null;
	const p = path.replace(/\/$/, '');
	if (!p) return '';
	const out: string[] = [];
	for (const seg of p.slice(1).split('/')) {
		let d: string;
		try {
			d = decodeURIComponent(seg);
		} catch {
			return null;
		}
		out.push(d.replace(/%/g, '%25').replace(/\//g, '%2F'));
	}
	return '/' + out.join('/');
}

interface Compiled extends NativeRoute {
	regexp: RegExp;
}

const compiled = new WeakMap<NativeRoute[], Compiled[]>();

function compile(routes: NativeRoute[]): Compiled[] {
	let c = compiled.get(routes);
	if (!c) {
		c = routes.map((r) => ({ ...r, regexp: new RegExp(r.re) }));
		compiled.set(routes, c);
	}
	return c;
}

/**
 * Matches path, an escaped URL path without the app's base, against
 * routes, in their order. A route whose parameter has one of the app's
 * own matchers can't be decided here: it matches, marked unsure.
 * Null when no route matches. Experimental.
 */
export function matchRoute(routes: NativeRoute[], path: string): RouteMatch | null {
	const p = normalize(path);
	if (p === null) return null;
	for (const r of compile(routes)) {
		const m = r.regexp.exec(p);
		if (!m) continue;
		const params: Record<string, string> = {};
		let ok = true;
		let unsure = false;
		for (const [i, [name, kind, matcher]] of r.params.entries()) {
			const raw = m[i + 1] ?? '';
			if (raw === '' && kind === 'optional') continue;
			let v: string;
			try {
				v = decodeURIComponent(raw);
			} catch {
				ok = false;
				break;
			}
			if (matcher) {
				const fn = builtin[matcher];
				if (!fn) unsure = true;
				else if (!fn(v)) {
					ok = false;
					break;
				}
			}
			params[name] = v;
		}
		if (ok) return unsure ? { id: r.id, params, server: r.server, unsure } : { id: r.id, params, server: r.server };
	}
	return null;
}
