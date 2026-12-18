// \0rolldown/runtime.js
var __defProp = Object.defineProperty;
var __esmMin = (fn, res, err) => () => {
	if (err) throw err[0];
	try {
		return fn && (res = fn(fn = 0)), res;
	} catch (e) {
		throw err = [e], e;
	}
};
var __exportAll = (all, flags) => {
	let target = Object.setPrototypeOf({}, null);
	for (var name in all) __defProp(target, name, {
		get: all[name],
		enumerable: true
	});
	if (!(flags & 1)) __defProp(target, Symbol.toStringTag, { value: "Module" });
	return flags & 2 ? target : Object.preventExtensions(target);
};
// ../../packages/tern/dist/native/timers.js
/** Calls the host; throws when there is none (a test without a host). */
function host(kind, ...args) {
	const h = globalThis.__tern_host;
	if (typeof h !== "function") throw new Error("Tern Native: no host (__tern_host) to call");
	return h(kind, ...args);
}
function arm(id, ms) {
	host("timer", id, Math.max(0, Number(ms) || 0));
}
function setTimeout_(fn, ms, ...args) {
	const id = next$1++;
	if (typeof fn !== "function") return id;
	timers.set(id, {
		fn,
		args
	});
	arm(id, ms ?? 0);
	return id;
}
function setInterval_(fn, ms, ...args) {
	const id = next$1++;
	if (typeof fn !== "function") return id;
	const every = Math.max(1, Number(ms) || 0);
	timers.set(id, {
		fn,
		args,
		every
	});
	arm(id, every);
	return id;
}
function clear(id) {
	if (typeof id !== "number" || !timers.delete(id)) return;
	try {
		host("clear", id);
	} catch {}
}
/**
* Runs timer id, which the host says is due. An interval is armed again
* first, so that it keeps its period even if its callback throws.
* Experimental.
*/
function fireTimer(id) {
	const t = timers.get(id);
	if (!t) return;
	if (t.every !== void 0) arm(id, t.every);
	else timers.delete(id);
	t.fn(...t.args);
}
var timers, next$1, g$5;
var init_timers = __esmMin((() => {
	timers = /* @__PURE__ */ new Map();
	next$1 = 1;
	g$5 = globalThis;
	g$5.setTimeout = setTimeout_;
	g$5.setInterval = setInterval_;
	g$5.clearTimeout = clear;
	g$5.clearInterval = clear;
	g$5.setImmediate = (fn, ...args) => setTimeout_(fn, 0, ...args);
	g$5.clearImmediate = clear;
	g$5.requestAnimationFrame = (fn) => setTimeout_(() => fn(Date.now()), 16);
	g$5.cancelAnimationFrame = clear;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/flags/index.js
function enable_legacy_mode_flag() {
	legacy_mode_flag = true;
}
function enable_custom_renderers_flag() {
	custom_renderers_flag = true;
}
var legacy_mode_flag, custom_renderers_flag;
var init_flags = __esmMin((() => {
	legacy_mode_flag = false;
	custom_renderers_flag = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/flags/custom-renderer.js
var init_custom_renderer$1 = __esmMin((() => {
	init_flags();
	enable_custom_renderers_flag();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/custom-renderer/index.js
/** @import { Renderer, RendererNodes } from "./types.js" */
/**
* Creates a custom renderer.
*
* The types of the renderer's nodes are inferred from the return types of `createFragment`,
* `createElement`, `createTextNode` and `createComment`, as long as those methods come before
* the others. Alternatively, pass them as the type argument:
*
* ```ts
* const renderer = createRenderer<{ fragment: MyFragment; element: MyElement; text: MyText; comment: MyComment }>({
* 	// ...
* });
* ```
*
* Only the first type parameter is meant to be passed; the others exist so that the node types can be
* inferred from the methods (TypeScript can't infer the record itself from them).
* @template {RendererNodes} [N=RendererNodes]
* @template {object} [TFragment=N['fragment']]
* @template {object} [TElement=N['element']]
* @template {object} [TText=N['text']]
* @template {object} [TComment=N['comment']]
* @param {Renderer<{ fragment: TFragment; element: TElement; text: TText; comment: TComment }>} renderer
* @returns {Renderer<{ fragment: TFragment; element: TElement; text: TText; comment: TComment }>}
*/
function createRenderer(renderer) {
	return renderer;
}
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/renderer/index.js
var init_renderer$1 = __esmMin((() => {
	init_custom_renderer$1();
}));
// ../../packages/tern/dist/native/motion.js
function run$1(node, fn, params, options) {
	const g = globalThis;
	const before = g.getComputedStyle;
	const style = new Proxy(neutral, { get: (t, k) => typeof k === "string" && k in t ? t[k] : "" });
	g.getComputedStyle = () => style;
	const stand = Object.create(node, {
		clientWidth: { value: 100 },
		clientHeight: { value: 100 },
		currentCSSZoom: { value: 1 },
		getTotalLength: { value: () => 0 },
		getBoundingClientRect: { value: () => ({
			left: 0,
			top: 0,
			x: 0,
			y: 0,
			width: 100,
			height: 100,
			right: 100,
			bottom: 100
		}) }
	});
	try {
		let c = fn(stand, params ?? {}, options);
		if (typeof c === "function") c = c(options);
		return c && typeof c === "object" ? c : null;
	} catch {
		return null;
	} finally {
		g.getComputedStyle = before;
	}
}
function frames(d) {
	return Math.max(1, Math.min(60, Math.ceil(d / (1e3 / 60))));
}
/**
* The spec of an intro ('in') or outro ('out') of fn with params on node,
* as Go reads it: JSON, {d: duration, l: delay (milliseconds), f: [the
* CSS of each frame]}; null when it has nothing to animate.
*/
function transitionSpec(node, fn, params, dir) {
	if (typeof fn !== "function") return null;
	const c = run$1(node, fn, params, { direction: dir });
	if (!c || typeof c.css !== "function") return null;
	const d = typeof c.duration === "function" ? c.duration(0) : c.duration ?? 0;
	if (!(d > 0)) return null;
	const easing = c.easing ?? linear;
	const n = frames(d);
	const f = [];
	for (let i = 0; i <= n; i++) {
		const e = easing(i / n);
		const t = dir === "in" ? e : 1 - e;
		f.push(String(c.css(t, 1 - t)).replace(/\s+/g, " ").trim());
	}
	return JSON.stringify({
		d: Math.round(d),
		l: Math.round(c.delay ?? 0),
		f
	});
}
/**
* The spec of an animation (animate:) of fn with params, as Go reads it:
* JSON, {l: delay, e: [the easing at each frame], ds: [[distance,
* duration], …]}; null when it has nothing to animate.
*/
function flipSpec(node, fn, params) {
	if (typeof fn !== "function") return null;
	const ds = [];
	let config = null;
	for (const dist of DISTANCES) {
		const c = run$1(node, fn, {
			from: {
				left: 0,
				top: dist,
				x: 0,
				y: dist,
				width: 100,
				height: 100,
				right: 100,
				bottom: dist + 100
			},
			to: {
				left: 0,
				top: 0,
				x: 0,
				y: 0,
				width: 100,
				height: 100,
				right: 100,
				bottom: 100
			}
		}, params);
		if (!c) return null;
		config ??= c;
		const d = typeof c.duration === "function" ? c.duration(dist) : c.duration ?? 0;
		ds.push([dist, Math.round(Number.isFinite(d) ? d : 0)]);
	}
	if (!config || ds.every(([, d]) => !(d > 0))) return null;
	const easing = config.easing ?? linear;
	const n = 60;
	const e = [];
	for (let i = 0; i <= n; i++) e.push(round(easing(i / n)));
	return JSON.stringify({
		l: Math.round(config.delay ?? 0),
		e,
		ds
	});
}
/** The spec as it goes in an operation: itself the first time, then #n. */
function specRef(spec) {
	const n = sent.get(spec);
	if (n != null) return "#" + n;
	sent.set(spec, sent.size);
	return spec;
}
var neutral, linear, round, DISTANCES, sent;
var init_motion = __esmMin((() => {
	neutral = {
		opacity: "1",
		transform: "none",
		transformOrigin: "50px 50px",
		filter: "none",
		display: "block",
		height: "100px",
		width: "100px",
		zoom: "1",
		paddingTop: "0px",
		paddingBottom: "0px",
		paddingLeft: "0px",
		paddingRight: "0px",
		marginTop: "0px",
		marginBottom: "0px",
		marginLeft: "0px",
		marginRight: "0px",
		borderTopWidth: "0px",
		borderBottomWidth: "0px",
		borderLeftWidth: "0px",
		borderRightWidth: "0px",
		strokeLinecap: "butt",
		strokeWidth: "1"
	};
	linear = (t) => t;
	round = (v) => Math.round(v * 1e4) / 1e4;
	DISTANCES = [
		0,
		25,
		50,
		100,
		200,
		400,
		800,
		1600,
		3200
	];
	sent = /* @__PURE__ */ new Map();
}));
// ../../packages/tern/dist/native/renderer.js
/** Returns the operations recorded since the last call, flat, and forgets them. */
function drain() {
	for (const f of fresh) f.defaultValue ??= f.value ?? "";
	fresh.length = 0;
	const out = ops;
	ops = [];
	return out;
}
/** Records an operation that isn't Svelte's, such as opening a screen. Experimental. */
function record(op) {
	for (const v of op) ops.push(v);
}
function truthy(v) {
	return v != null && v !== false && v !== "false";
}
function classList(e) {
	const get = () => String(e.attrs.class ?? "").split(/\s+/).filter(Boolean);
	const put = (list) => setAttr(e, "class", list.join(" "));
	return {
		get length() {
			return get().length;
		},
		add(...tokens) {
			const list = get();
			const more = tokens.filter((t) => !list.includes(t));
			if (more.length) put([...list, ...more]);
		},
		remove(...tokens) {
			const list = get();
			if (tokens.some((t) => list.includes(t))) put(list.filter((t) => !tokens.includes(t)));
		},
		toggle(token, force) {
			const has = get().includes(token);
			const on = force ?? !has;
			if (on && !has) this.add(token);
			else if (!on && has) this.remove(token);
			return on;
		},
		contains: (token) => get().includes(token),
		replace(token, by) {
			const list = get();
			const i = list.indexOf(token);
			if (i < 0) return false;
			list[i] = by;
			put(list);
			return true;
		},
		toString: () => String(e.attrs.class ?? "")
	};
}
function dataset(e) {
	return new Proxy({}, {
		get: (_t, k) => typeof k === "string" ? e.getAttribute(kebab(k)) ?? void 0 : void 0,
		set: (_t, k, v) => {
			if (typeof k === "string") setAttr(e, kebab(k), String(v));
			return true;
		},
		deleteProperty: (_t, k) => {
			if (typeof k === "string" && kebab(k) in e.attrs) removeAttr(e, kebab(k));
			return true;
		},
		has: (_t, k) => typeof k === "string" && e.hasAttribute(kebab(k)),
		ownKeys: () => Object.keys(e.attrs).filter((a) => a.startsWith("data-")).map((a) => a.slice(5).replace(/-([a-z])/g, (_m, c) => c.toUpperCase())),
		getOwnPropertyDescriptor: (_t, k) => typeof k === "string" && e.hasAttribute(kebab(k)) ? {
			value: e.getAttribute(kebab(k)),
			enumerable: true,
			configurable: true
		} : void 0
	});
}
function listening(n, type) {
	return !!n.listeners?.[type] || (n.extra?.[type]?.length ?? 0) > 0;
}
/** Marks root as a screen's root (Experimental; the router calls it). */
function screenRoot(root, open) {
	if (open) screens.add(root);
	else screens.delete(root);
}
/** An option's value: its value attribute, else its text. */
function optionValue(o) {
	return "value" in o.attrs && o.attrs.value != null ? String(o.attrs.value) : o.textContent.replace(/\s+/g, " ").trim();
}
/** A multiple select's values from its value attribute: an array, or JSON of one (the host's change); null when it has none. */
function multiValues(v) {
	if (Array.isArray(v)) return v.map(String);
	if (typeof v === "string" && v.trimStart().startsWith("[")) try {
		const a = JSON.parse(v);
		if (Array.isArray(a)) return a.map(String);
	} catch {}
	return null;
}
function setAttr(e, k, v) {
	if (k === "value" && e.tag === "select" && Array.isArray(v)) {
		const vals = v.map(String);
		e.attrs[k] = vals;
		e.value = vals[0] ?? "";
		ops.push(7, e.id, k, JSON.stringify(vals));
		return;
	}
	e.attrs[k] = v;
	if (k === "value") e.value = v == null ? "" : String(v);
	else if (k === "checked") e.checked = truthy(v);
	ops.push(7, e.id, k, v == null ? "" : String(v));
}
function setMotion(e, kinds, v) {
	const [fn, params] = Array.isArray(v) ? v : [];
	for (const kind of kinds) {
		let spec = null;
		if (typeof fn === "function") spec = kind === "flip" ? flipSpec(e, fn, params) : transitionSpec(e, fn, params, kind);
		const ref = spec == null ? "" : specRef(spec);
		const m = e.motion ??= {};
		if (m[kind] === ref) continue;
		m[kind] = ref;
		ops.push(24, e.id, kind, ref);
	}
}
function setMeasure(e, v) {
	e.measure = v && typeof v === "object" ? v : null;
	if (!e.measure) {
		e.measuring?.disconnect();
		e.measuring = null;
		return;
	}
	if (e.measuring) return;
	const RO = globalThis.ResizeObserver;
	if (typeof RO !== "function") return;
	const ro = new RO((entries) => {
		const m = e.measure;
		if (!m) return;
		for (const entry of entries) for (const [name, set] of Object.entries(m)) {
			if (typeof set !== "function") continue;
			set(name in entry ? entry[name] : e[name]);
		}
	});
	e.measuring = ro;
	ro.observe(e);
}
function setProp(e, k, v) {
	if (k === "tern-measure") {
		setMeasure(e, v);
		return;
	}
	const motion = motionAttrs[k];
	if (motion) {
		setMotion(e, motion, v);
		return;
	}
	if (typeof v === "boolean" && booleanAttrs.has(k.toLowerCase())) {
		if (v) setAttr(e, k, "");
		else if (k in e.attrs) removeAttr(e, k);
		return;
	}
	setAttr(e, k, v);
}
function removeAttr(e, k) {
	delete e.attrs[k];
	if (k === "value") e.value = "";
	else if (k === "checked") e.checked = false;
	ops.push(8, e.id, k);
}
function matches(n, selector) {
	return selector.split(",").some((s) => {
		const parts = s.trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return false;
		if (!compound(n, parts[parts.length - 1])) return false;
		let at = n.parent;
		for (let i = parts.length - 2; i >= 0; i--) {
			while (at && !(at.kind === "element" && compound(at, parts[i]))) at = at.parent;
			if (!at) return false;
			at = at.parent;
		}
		return true;
	});
}
function pseudoMatches(n, name) {
	switch (name) {
		case "popover-open": return n.attrs["tern-popover-open"] != null;
		case "modal": return n.attrs["tern-modal"] != null;
		case "open": return n.open;
		case "checked": return n.checked;
		case "disabled": return n.disabled;
		case "enabled": return !n.disabled;
		case "focus":
		case "focus-visible": return focused === n;
		case "focus-within": return !!focused && n.contains(focused);
		case "first-child": return n.prev == null || !n.parent?.children.length || n.parent.children[0] === n;
		case "last-child": return n.parent?.children.at(-1) === n;
	}
	return false;
}
function compound(n, sel) {
	let m;
	TOKEN.lastIndex = 0;
	let rest = sel;
	const tokens = [];
	while (m = TOKEN.exec(sel)) tokens.push(m[0]);
	rest = tokens.join("");
	if (rest.length !== sel.length) return false;
	for (const t of tokens) if (t.startsWith(":not(")) {
		if (compound(n, t.slice(5, -1))) return false;
	} else if (t[0] === ":") {
		if (!pseudoMatches(n, t.slice(1))) return false;
	} else if (t[0] === "#") {
		if (n.attrs.id !== t.slice(1)) return false;
	} else if (t[0] === ".") {
		if (!String(n.attrs.class ?? "").split(/\s+/).includes(t.slice(1))) return false;
	} else if (t[0] === "[") {
		const am = /^\[\s*([\w:-]+)\s*(?:([~^$*|]?=)\s*(?:"([^"]*)"|'([^']*)'|([^\]\s]*)))?\s*\]$/.exec(t);
		if (!am) return false;
		const have = n.getAttribute(am[1]);
		if (have === null) return false;
		const want = am[3] ?? am[4] ?? am[5];
		if (want === void 0) continue;
		switch (am[2]) {
			case "=":
				if (have !== want) return false;
				break;
			case "^=":
				if (!have.startsWith(want)) return false;
				break;
			case "$=":
				if (!have.endsWith(want)) return false;
				break;
			case "*=":
				if (!have.includes(want)) return false;
				break;
			case "~=":
				if (!have.split(/\s+/).includes(want)) return false;
				break;
			case "|=": if (have !== want && !have.startsWith(want + "-")) return false;
		}
	} else if (t !== "*" && t.toLowerCase() !== n.tag) return false;
	return true;
}
function node(type, name) {
	const n = new NativeNode(type, name);
	if (type === "element") nodes.set(n.id, n);
	return n;
}
function detach(n) {
	const p = n.parent;
	if (!p) return;
	if (n.prev) n.prev.next = n.next;
	else p.first = n.next;
	if (n.next) n.next.prev = n.prev;
	else p.last = n.prev;
	n.parent = n.prev = n.next = null;
}
function forget(n) {
	n.gone = true;
	drop(n);
}
function drop(n) {
	if (n.kind === "element") nodes.delete(n.id);
	if (focused === n) focused = null;
	for (let c = n.first; c; c = c.next) drop(c);
}
function isGone(n) {
	for (let p = n; p; p = p.parent) if (p.gone) return true;
	return false;
}
function revive$1(n) {
	if (n.gone) n.gone = false;
	switch (n.kind) {
		case "element":
			nodes.set(n.id, n);
			ops.push(0, n.id, n.tag ?? "");
			for (const k in n.attrs) ops.push(7, n.id, k, n.attrs[k] == null ? "" : String(n.attrs[k]));
			for (const type in n.listeners ?? {}) ops.push(9, n.id, type);
			for (const kind in n.motion ?? {}) if (n.motion[kind]) ops.push(24, n.id, kind, n.motion[kind]);
			break;
		case "text":
			ops.push(1, n.id, n.text);
			break;
		case "comment":
			ops.push(2, n.id);
			break;
		default: ops.push(3, n.id);
	}
	for (let c = n.first; c; c = c.next) {
		revive$1(c);
		ops.push(4, n.id, c.id, 0);
	}
}
function insertBefore(parent, n, anchor) {
	n.parent = parent;
	n.next = anchor;
	n.prev = anchor ? anchor.prev : parent.last;
	if (n.prev) n.prev.next = n;
	else parent.first = n;
	if (anchor) anchor.prev = n;
	else parent.last = n;
}
function insertNode(parent, n, anchor) {
	if (isGone(n)) revive$1(n);
	if (n.kind === "fragment") for (let c = n.first; c;) {
		const next = c.next;
		detach(c);
		insertBefore(parent, c, anchor);
		c = next;
	}
	else {
		detach(n);
		insertBefore(parent, n, anchor);
	}
	ops.push(4, parent.id, n.id, anchor ? anchor.id : 0);
}
function removeNode(n) {
	detach(n);
	forget(n);
	ops.push(5, n.id);
}
function textNode(data) {
	const n = node("text");
	n.text = data;
	ops.push(1, n.id, data);
	return n;
}
/** Makes an element, as document.createElement does. Experimental. */
function createElement(tag) {
	const n = node("element", tag.toLowerCase());
	ops.push(0, n.id, n.tag);
	return n;
}
function scrollSpec(k, x, y) {
	if (typeof x === "object" && x) {
		const n = (v) => v === void 0 || !Number.isFinite(Number(v)) ? void 0 : Number(v);
		return {
			k,
			x: n(x.left),
			y: n(x.top),
			smooth: x.behavior === "smooth"
		};
	}
	return {
		k,
		x: Number(x) || 0,
		y: Number(y) || 0,
		smooth: false
	};
}
function scrollOp(id, spec) {
	ops.push(22, id, JSON.stringify(spec));
}
/**
* Measures n (id 0, or the document's element: the page) in Go's
* layout. The operations recorded so far go to Go first, so that it lays
* out what the app has made; null without a host, or when n isn't laid
* out. Experimental.
*/
function measure(n) {
	const h = globalThis.__tern_host;
	if (typeof h !== "function" || n && n.kind !== "element") return null;
	const pending = drain();
	try {
		const out = h("measure", n && n.tag !== "html" ? n.id : 0, JSON.stringify(pending));
		return out ? JSON.parse(String(out)) : null;
	} catch (err) {
		ops = pending.concat(ops);
		console.error(err);
		return null;
	}
}
/** A scroll view the host scrolled: its own scroll listeners hear it (scroll doesn't bubble). Experimental. */
function scrolled(id) {
	const n = nodes.get(id);
	if (!n) return;
	const event = {
		type: "scroll",
		target: n,
		currentTarget: n,
		defaultPrevented: false,
		preventDefault() {},
		stopPropagation() {},
		waitUntil() {}
	};
	n.listeners?.scroll?.call(n, event);
	for (const f of [...n.extra?.scroll ?? []]) f.call(n, event);
}
/** Sets what a click on a file input does: open the picker (webapis.ts). Experimental. */
function setFilePicker(fn) {
	picker = fn;
}
function isFileInput(n) {
	return !!n && n.tag === "input" && n.attrs.type === "file" && !n.disabled;
}
function labeled(label) {
	const f = label.attrs.for ?? label.attrs.htmlFor;
	return f != null && f !== "" ? byId(String(f)) : label.querySelector("input");
}
/** Sets the default actions (the router does). Experimental. */
function setDefaultActions(d) {
	defaults = d;
}
function fire(target, type, detail, waits) {
	let stopped = false;
	const wait = (r) => {
		if (r == null || typeof r.then !== "function") return;
		Promise.resolve(r).then(void 0, (err) => console.error(`Uncaught (in promise) in a ${type} handler:`, err));
		if (waits) waits.push(r);
	};
	const event = {
		...detail,
		type,
		target,
		currentTarget: target,
		defaultPrevented: false,
		preventDefault() {
			this.defaultPrevented = true;
		},
		stopPropagation() {
			stopped = true;
		},
		waitUntil: wait
	};
	documentPhase(event, type, true);
	for (let n = target; n && !stopped; n = n.parent) {
		const h = n.listeners?.[type];
		const more = n.extra?.[type];
		if (!h && !more) continue;
		event.currentTarget = n;
		if (h) wait(h.call(n, event));
		if (more) for (const f of [...more]) wait(f.call(n, event));
	}
	if (!stopped) documentPhase(event, type, false);
	return event;
}
function documentPhase(event, type, capture) {
	const list = documentListeners.get(type);
	if (!list?.length) return;
	const current = event.currentTarget;
	for (const l of [...list]) {
		if (l.capture !== capture) continue;
		event.currentTarget = documentNode();
		l.fn(event);
	}
	event.currentTarget = current;
}
/**
* The document's element, <html>: its attributes (data-theme, lang,
* class) apply to every screen's root, which Go keeps (an element made
* with the tag html). Experimental.
*/
function documentNode() {
	if (!docNode) {
		docNode = node("element", "html");
		ops.push(0, docNode.id, "html");
	}
	return docNode;
}
function refresh(target, detail) {
	const waits = [];
	fire(target, "refresh", detail, waits);
	const done = () => {
		ops.push(20, target.id);
	};
	if (waits.length === 0) return done();
	Promise.all(waits.map((p) => Promise.resolve(p).catch((err) => console.error(err)))).then(done);
}
/** Submits a form as a browser would: a submit event, then the default action. Experimental. */
function submit(form, submitter) {
	if (!fire(form, "submit", { submitter }).defaultPrevented) defaults.submit?.(form, submitter);
}
function submitsForm(n) {
	if (n.tag === "button") return (String(n.attrs.type ?? "submit") || "submit") === "submit";
	return n.tag === "input" && (n.attrs.type === "submit" || n.attrs.type === "image");
}
/**
* Sends an event to a node and lets it bubble to its ancestors, as the DOM
* does. Experimental.
*
* detail is copied onto the event (key for keydown). Its value is also set
* on the target (input), and so is checked when it is a boolean (change on
* a checkbox or radio), before any handler runs. A click on a link or a
* submit button, and the return key in a form's field, then do what they
* do in a browser unless a handler called preventDefault. Returns false
* when no node has the id.
*/
function dispatch(id, type, detail) {
	const target = nodes.get(id);
	if (!target) return false;
	if (detail && "value" in detail) {
		const v = detail.value;
		const vals = target.tag === "select" && truthy(target.attrs.multiple) ? multiValues(v) : null;
		if (vals) {
			target.value = vals[0] ?? "";
			target.attrs.value = vals;
		} else {
			target.value = v == null ? "" : String(v);
			target.attrs.value = v;
		}
	}
	if (detail && typeof detail.checked === "boolean") {
		target.checked = detail.checked;
		target.attrs.checked = detail.checked;
	}
	if (type === "focus") focused = target;
	if (type === "refresh") {
		refresh(target, detail);
		return true;
	}
	if (type === "tern:press") {
		const a = target.closest("a");
		if (a && a.attrs.href != null && a.attrs.href !== false) defaults.press?.(a);
		return true;
	}
	if (type === "click" && documentListeners.get("pointerdown")?.length) {
		const down = {
			...detail,
			type: "pointerdown",
			target,
			currentTarget: target,
			defaultPrevented: false,
			pointerType: "touch",
			preventDefault() {},
			stopPropagation() {},
			waitUntil() {}
		};
		documentPhase(down, "pointerdown", true);
		documentPhase(down, "pointerdown", false);
	}
	if (type === "dismiss") {
		dismiss(target);
		return true;
	}
	if (fire(target, type, detail).defaultPrevented) return true;
	if (type === "click") for (let n = target; n; n = n.parent) {
		if (n.kind !== "element") continue;
		if (n.tag === "a" && n.attrs.href != null && n.attrs.href !== false) {
			defaults.link?.(n);
			break;
		}
		if (isFileInput(n)) {
			picker?.(n);
			break;
		}
		if (n.tag === "label") {
			const c = labeled(n);
			if (c && isFileInput(c) && !c.contains(target)) {
				picker?.(c);
				break;
			}
			if (c && isToggle(c) && !c.contains(target) && !c.disabled) {
				toggle(c);
				break;
			}
		}
		if ((n.tag === "button" || n.tag === "input") && !n.disabled) {
			if (submitsForm(n)) {
				const form = n.closest("form");
				if (form) submit(form, n);
			}
			break;
		}
	}
	else if (type === "keydown" && detail?.key === "Enter" && target.tag === "input") {
		const form = target.closest("form");
		if (form) submit(form, form.querySelectorAll("button, input").find((b) => submitsForm(b) && !b.disabled) ?? null);
	}
	return true;
}
function isToggle(n) {
	const t = String(n.attrs.type ?? "").toLowerCase();
	return n.tag === "input" && (t === "checkbox" || t === "radio");
}
function toggle(c) {
	if (String(c.attrs.type).toLowerCase() === "radio" && c.checked) {
		fire(c, "click");
		return;
	}
	if (c.checked) removeAttr(c, "checked");
	else setAttr(c, "checked", true);
	if (c.attrs.indeterminate != null && c.attrs.indeterminate !== false) removeAttr(c, "indeterminate");
	fire(c, "click");
	fire(c, "input");
	fire(c, "change");
}
/** The element with the given id attribute, on any screen, or null. Experimental. */
function byId(id) {
	for (const n of nodes.values()) if (n.attrs.id === id && n.isConnected) return n;
	return null;
}
/** The element that has the keyboard, or null. Experimental. */
function activeElement() {
	return focused;
}
function dismiss(target) {
	if (target.attrs["tern-modal"] != null || target.tag === "dialog" && target.open) {
		target.requestClose();
		return;
	}
	const outside = documentNode();
	const down = {
		type: "pointerdown",
		target: outside,
		currentTarget: outside,
		defaultPrevented: false,
		pointerType: "touch",
		preventDefault() {},
		stopPropagation() {},
		waitUntil() {}
	};
	documentPhase(down, "pointerdown", true);
	documentPhase(down, "pointerdown", false);
	fire(target, "keydown", {
		key: "Escape",
		code: "Escape"
	});
	target.hidePopover();
}
var ops, fresh, nodes, ids, noAttrs, styleProto, NativeNode, kebab, focused, screens, booleanAttrs, motionAttrs, TOKEN, renderer, defaults, picker, documentListeners, docNode;
var init_renderer = __esmMin((() => {
	init_renderer$1();
	init_motion();
	ops = [];
	fresh = [];
	nodes = /* @__PURE__ */ new Map();
	ids = 0;
	noAttrs = Object.freeze({});
	styleProto = {
		setProperty(k, v) {
			this[k] = v;
		},
		removeProperty(k) {
			delete this[k];
		}
	};
	NativeNode = class NativeNode {
		/** The tag of an element, lower case; undefined for other nodes. */
		tag;
		id;
		parent = null;
		first = null;
		last = null;
		prev = null;
		next = null;
		/** The attributes of an element; other nodes share an empty, frozen object. */
		attrs;
		/** What CSS would set: kept, not applied (native views follow the stylesheet). */
		get style() {
			return this._style ??= Object.create(styleProto);
		}
		/** What kind of node this is. */
		kind;
		constructor(kind, tag) {
			this.kind = kind;
			this.tag = tag;
			this.id = ++ids;
			this.attrs = kind === "element" ? {} : noAttrs;
		}
		get tagName() {
			return (this.tag ?? "").toUpperCase();
		}
		get nodeName() {
			return this.kind === "element" ? this.tagName : this.kind === "text" ? "#text" : "#" + this.kind;
		}
		get nodeType() {
			return this.kind === "element" ? 1 : this.kind === "text" ? 3 : this.kind === "comment" ? 8 : 11;
		}
		get parentNode() {
			return this.parent;
		}
		get parentElement() {
			return this.parent?.kind === "element" ? this.parent : null;
		}
		get firstChild() {
			return this.first;
		}
		get nextSibling() {
			return this.next;
		}
		get children() {
			const out = [];
			for (let c = this.first; c; c = c.next) if (c.kind === "element") out.push(c);
			return out;
		}
		get textContent() {
			if (this.kind === "text") return this.text;
			let s = "";
			for (let c = this.first; c; c = c.next) if (c.kind !== "comment") s += c.textContent;
			return s;
		}
		/** The name attribute, as on a form control. */
		get name() {
			return String(this.attrs.name ?? "");
		}
		/** The type attribute of a control, with the DOM's defaults. */
		get type() {
			return String(this.attrs.type ?? (this.tag === "button" ? "submit" : this.tag === "input" ? "text" : ""));
		}
		get disabled() {
			return truthy(this.attrs.disabled);
		}
		/** The form an input belongs to. */
		get form() {
			return this.closest("form");
		}
		get isConnected() {
			let n = this;
			while (n.parent) n = n.parent;
			return screens.has(n);
		}
		getAttribute(k) {
			return k in this.attrs && this.attrs[k] !== false && this.attrs[k] != null ? String(this.attrs[k]) : null;
		}
		hasAttribute(k) {
			return this.getAttribute(k) !== null;
		}
		setAttribute(k, v) {
			setAttr(this, k, v);
		}
		removeAttribute(k) {
			removeAttr(this, k);
		}
		toggleAttribute(k, force) {
			const on = force ?? !this.hasAttribute(k);
			if (on) setAttr(this, k, "");
			else removeAttr(this, k);
			return on;
		}
		matches(selector) {
			return this.kind === "element" && matches(this, selector);
		}
		closest(selector) {
			for (let n = this; n; n = n.parent) if (n.kind === "element" && matches(n, selector)) return n;
			return null;
		}
		querySelectorAll(selector) {
			const out = [];
			const walk = (n) => {
				for (let c = n.first; c; c = c.next) {
					if (c.kind === "element" && matches(c, selector)) out.push(c);
					walk(c);
				}
			};
			walk(this);
			return out;
		}
		querySelector(selector) {
			return this.querySelectorAll(selector)[0] ?? null;
		}
		contains(other) {
			for (let n = other; n; n = n.parent) if (n === this) return true;
			return false;
		}
		/** Shows the keyboard for a text field, and moves VoiceOver's or TalkBack's focus to the element. */
		focus() {
			if (this.kind === "element") {
				focused = this;
				ops.push(14, this.id);
			}
		}
		blur() {
			if (focused === this) focused = null;
		}
		click() {
			dispatch(this.id, "click");
		}
		/** Scrolls the element's scroll views and the page so that it shows. */
		scrollIntoView(options) {
			const o = typeof options === "object" && options ? options : {};
			const block = o.block ?? (options === false ? "end" : "start");
			scrollOp(this.id, {
				k: "into",
				block,
				inline: o.inline ?? "nearest",
				smooth: o.behavior === "smooth"
			});
		}
		scrollTo(x, y) {
			scrollOp(this.kind === "element" && this.tag !== "html" ? this.id : 0, scrollSpec("to", x, y));
		}
		scrollBy(x, y) {
			scrollOp(this.kind === "element" && this.tag !== "html" ? this.id : 0, scrollSpec("by", x, y));
		}
		get scrollTop() {
			return measure(this)?.st ?? 0;
		}
		set scrollTop(v) {
			this.scrollTo({ top: Number(v) || 0 });
		}
		get scrollLeft() {
			return measure(this)?.sl ?? 0;
		}
		set scrollLeft(v) {
			this.scrollTo({ left: Number(v) || 0 });
		}
		get scrollHeight() {
			return measure(this)?.sh ?? 0;
		}
		get scrollWidth() {
			return measure(this)?.sw ?? 0;
		}
		get clientHeight() {
			return measure(this)?.ch ?? 0;
		}
		get clientWidth() {
			return measure(this)?.cw ?? 0;
		}
		get offsetHeight() {
			return measure(this)?.h ?? 0;
		}
		get offsetWidth() {
			return measure(this)?.w ?? 0;
		}
		/** From the top of the scroll view (or the page) the element is in. */
		get offsetTop() {
			return measure(this)?.ot ?? 0;
		}
		get offsetLeft() {
			return measure(this)?.ol ?? 0;
		}
		/** The element's scroll view or the page, as far as offsetTop goes; null when it isn't laid out. */
		get offsetParent() {
			return measure(this) ? this.parent ?? null : null;
		}
		getBoundingClientRect() {
			const m = measure(this);
			const x = m?.x ?? 0, y = m?.y ?? 0, width = m?.w ?? 0, height = m?.h ?? 0;
			return {
				x,
				y,
				top: y,
				left: x,
				right: x + width,
				bottom: y + height,
				width,
				height,
				toJSON: () => ({
					x,
					y,
					width,
					height
				})
			};
		}
		/** Selects the field's text from start to end (the host shows it while the field has focus). */
		setSelectionRange(start, end) {
			const s = Math.max(0, Math.trunc(Number(start) || 0));
			const e = end == null ? s : Math.max(s, Math.trunc(Number(end) || 0));
			this.selection = [s, e];
			record([
				23,
				this.id,
				s,
				e
			]);
		}
		/** Focuses the field and selects all its text. */
		select() {
			this.focus();
			this.selection = [0, String(this.value ?? "").length];
			record([
				23,
				this.id,
				0,
				-1
			]);
		}
		get selectionStart() {
			return this.userSelection()?.[0] ?? this.selection?.[0] ?? String(this.value ?? "").length;
		}
		get selectionEnd() {
			return this.userSelection()?.[1] ?? this.selection?.[1] ?? String(this.value ?? "").length;
		}
		/** The selection script set last. */
		selection;
		/** The field's selection as Go knows it (the user's, or script's), clamped to the value; null when it knows none. */
		userSelection() {
			const h = globalThis.__tern_host;
			if (typeof h !== "function" || this.kind !== "element") return null;
			let s;
			try {
				s = h("selection", this.id);
			} catch {
				return null;
			}
			const m = /^(\d+) (\d+)$/.exec(String(s ?? ""));
			if (!m) return null;
			const n = String(this.value ?? "").length;
			return [Math.min(Number(m[1]), n), Math.min(Number(m[2]), n)];
		}
		/** A select's options, in order (through optgroups). */
		get options() {
			return this.tag === "select" ? this.querySelectorAll("option") : [];
		}
		/** A select's selected options; each option's value is set from its text when it has no value attribute. */
		get selectedOptions() {
			const opts = this.options;
			for (const o of opts) o.value = optionValue(o);
			if (this.tag !== "select") return [];
			if (truthy(this.attrs.multiple)) {
				const vals = multiValues(this.attrs.value);
				if (vals) return opts.filter((o) => vals.includes(o.value));
				return opts.filter((o) => truthy(o.attrs.selected));
			}
			const i = this.selectedIndex;
			return i >= 0 ? [opts[i]] : [];
		}
		/** The first selected option's index, -1 for none. */
		get selectedIndex() {
			const opts = this.options;
			if (opts.length === 0) return -1;
			if (truthy(this.attrs.multiple)) {
				const vals = multiValues(this.attrs.value);
				return vals ? opts.findIndex((o) => vals.includes(optionValue(o))) : opts.findIndex((o) => truthy(o.attrs.selected));
			}
			if ("value" in this.attrs) {
				const i = opts.findIndex((o) => optionValue(o) === String(this.attrs.value ?? ""));
				if (i >= 0) return i;
			}
			let last = -1;
			opts.forEach((o, i) => {
				if (truthy(o.attrs.selected)) last = i;
			});
			return last < 0 ? 0 : last;
		}
		set selectedIndex(i) {
			const o = this.options[i];
			setAttr(this, "value", truthy(this.attrs.multiple) ? o ? [optionValue(o)] : [] : o ? optionValue(o) : "");
		}
		setCustomValidity(message) {
			this.customError = String(message ?? "");
		}
		get validationMessage() {
			return this.validity.valid ? "" : this.customError || "Please fill out this field.";
		}
		get validity() {
			const custom = !!this.customError;
			const missing = (this.tag === "input" || this.tag === "textarea" || this.tag === "select") && !this.disabled && truthy(this.attrs.required) && (this.type === "checkbox" || this.type === "radio" ? !this.checked : this.value === "");
			return {
				valid: !custom && !missing,
				customError: custom,
				valueMissing: missing
			};
		}
		get willValidate() {
			return (this.tag === "input" || this.tag === "textarea" || this.tag === "select") && !this.disabled;
		}
		checkValidity() {
			if (this.tag === "form") {
				let ok = true;
				for (const f of this.querySelectorAll("input, textarea, select")) if (!f.checkValidity()) ok = false;
				return ok;
			}
			if (!this.willValidate || this.validity.valid) return true;
			fire(this, "invalid");
			return false;
		}
		reportValidity() {
			return this.checkValidity();
		}
		/** A form's reset: its fields get their first values back. */
		/** A form's requestSubmit: the submit event, then the default action. */
		requestSubmit(submitter) {
			submit(this, submitter ?? null);
		}
		reset() {
			for (const f of this.querySelectorAll("input, textarea, select")) {
				const t = f.type;
				if (t === "checkbox" || t === "radio") continue;
				if (t === "hidden" || t === "submit" || t === "button") continue;
				setAttr(f, "value", f.defaultValue ?? "");
			}
		}
		addEventListener(type, fn) {
			const was = listening(this, type);
			this.extra ??= {};
			(this.extra[type] ??= []).push(fn);
			if (!was && this.kind === "element") ops.push(9, this.id, type);
		}
		removeEventListener(type, fn) {
			const list = this.extra?.[type];
			if (!list) return;
			const i = list.indexOf(fn);
			if (i >= 0) list.splice(i, 1);
			if (i >= 0 && !listening(this, type) && this.kind === "element") ops.push(10, this.id, type);
		}
		showPopover() {
			if (this.kind !== "element" || this.attrs["tern-popover-open"] != null) return;
			setAttr(this, "tern-popover-open", "");
			fire(this, "toggle", {
				oldState: "closed",
				newState: "open"
			});
		}
		hidePopover() {
			if (this.attrs["tern-popover-open"] == null) return;
			removeAttr(this, "tern-popover-open");
			fire(this, "toggle", {
				oldState: "open",
				newState: "closed"
			});
		}
		togglePopover(force) {
			const open = force ?? this.attrs["tern-popover-open"] == null;
			if (open) this.showPopover();
			else this.hidePopover();
			return open;
		}
		get open() {
			return this.attrs.open != null && this.attrs.open !== false;
		}
		set open(v) {
			if (v) setAttr(this, "open", "");
			else if ("open" in this.attrs) removeAttr(this, "open");
		}
		show() {
			if (!this.open) setAttr(this, "open", "");
		}
		showModal() {
			if (!this.open) setAttr(this, "open", "");
			if (this.attrs["tern-modal"] == null) setAttr(this, "tern-modal", "");
			this.querySelector("[autofocus]")?.focus();
		}
		close(returnValue) {
			if (!this.open) return;
			if (returnValue !== void 0) this.returnValue = String(returnValue);
			removeAttr(this, "open");
			if (this.attrs["tern-modal"] != null) removeAttr(this, "tern-modal");
			fire(this, "close");
		}
		/** Asks the dialog to close, as Escape does: cancel, which may be prevented, then close. */
		requestClose(returnValue) {
			if (!this.open) return;
			if (!fire(this, "cancel").defaultPrevented) this.close(returnValue);
		}
		/**
		* Floats the element next to anchor, an element or a point on the
		* screen, as @ternkit/tern/ui's float() does in a browser: Go places
		* it in the top layer (tern-anchor). null stops. Experimental.
		*/
		anchorTo(anchor, o = {}) {
			if (!anchor) {
				if (this.attrs["tern-anchor"] != null) removeAttr(this, "tern-anchor");
				return;
			}
			const v = `${anchor instanceof NativeNode ? String(anchor.id) : `@${Math.round(anchor.x)},${Math.round(anchor.y)}`} ${o.side ?? "bottom"} ${o.align ?? "start"} ${o.offset ?? 6} ${o.matchWidth ? 1 : 0}`;
			if (this.attrs["tern-anchor"] !== v) setAttr(this, "tern-anchor", v);
		}
		/** The class attribute as a token list. */
		get classList() {
			return classList(this);
		}
		get className() {
			return String(this.attrs.class ?? "");
		}
		set className(v) {
			setAttr(this, "class", v);
		}
		/** The data-* attributes, by their camel-case names. */
		get dataset() {
			return dataset(this);
		}
		get hidden() {
			return this.hasAttribute("hidden");
		}
		set hidden(v) {
			setProp(this, "hidden", !!v);
		}
		get inert() {
			return this.hasAttribute("inert");
		}
		set inert(v) {
			setProp(this, "inert", !!v);
		}
		get lang() {
			return String(this.attrs.lang ?? "");
		}
		set lang(v) {
			setAttr(this, "lang", v);
		}
		/** The dir attribute: rtl lays the element out right to left (document.documentElement.dir: every screen). */
		get dir() {
			const v = String(this.attrs.dir ?? "").toLowerCase();
			return v === "rtl" || v === "ltr" || v === "auto" ? v : "";
		}
		set dir(v) {
			setAttr(this, "dir", v);
		}
		append(...kids) {
			for (const k of kids) insertNode(this, typeof k === "string" ? textNode(k) : k, null);
		}
		appendChild(k) {
			insertNode(this, k, null);
			return k;
		}
		remove() {
			if (this.parent) removeNode(this);
		}
		/** Pointer capture is the host's: a drag's events go to the element it started on. */
		setPointerCapture(_id) {}
		releasePointerCapture(_id) {}
		hasPointerCapture(_id) {
			return false;
		}
		dispatchEvent(event) {
			return !fire(this, event.type, event).defaultPrevented;
		}
	};
	kebab = (k) => "data-" + k.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
	Object.assign(NativeNode.prototype, {
		listeners: null,
		extra: null,
		text: "",
		value: "",
		checked: false,
		customError: "",
		defaultValue: void 0,
		returnValue: "",
		files: null,
		_style: null,
		gone: false,
		motion: null,
		measure: null,
		measuring: null
	});
	focused = null;
	screens = /* @__PURE__ */ new Set();
	booleanAttrs = /* @__PURE__ */ new Set([
		"disabled",
		"hidden",
		"readonly",
		"required",
		"multiple",
		"open",
		"autofocus",
		"novalidate",
		"inert"
	]);
	motionAttrs = {
		"tern-transition": ["in", "out"],
		"tern-in": ["in"],
		"tern-out": ["out"],
		"tern-animate": ["flip"]
	};
	TOKEN = /(:not\((?:[^()]|\([^()]*\))*\))|(:[\w-]+)|(#[\w-]+)|(\.[\w-]+)|(\[[^\]]+\])|(\*)|([\w-]+)/g;
	renderer = createRenderer({
		createFragment() {
			const n = node("fragment");
			ops.push(3, n.id);
			return n;
		},
		createElement(name) {
			const n = node("element", name);
			if (name === "input" || name === "textarea" || name === "select") fresh.push(n);
			ops.push(0, n.id, name);
			return n;
		},
		createText: textNode,
		createComment(data) {
			const n = node("comment");
			n.text = data;
			ops.push(2, n.id);
			return n;
		},
		getNodeType: (n) => n.kind,
		getText: (n) => n.text,
		setText(n, text) {
			n.text = text;
			ops.push(6, n.id, text);
		},
		getAttribute: (e, k) => k in e.attrs ? String(e.attrs[k]) : null,
		setAttribute: setProp,
		removeAttribute: removeAttr,
		hasAttribute: (e, k) => k in e.attrs,
		getFirstChild: (e) => e.first,
		getLastChild: (e) => e.last,
		getNextSibling: (n) => n.next,
		getParent: (n) => n.parent,
		insert: insertNode,
		remove: removeNode,
		addEventListener(target, type, handler) {
			(target.listeners ??= {})[type] = handler;
			ops.push(9, target.id, type);
		},
		removeEventListener(target, type, handler) {
			if (target.listeners?.[type] !== handler) return;
			delete target.listeners[type];
			if (!listening(target, type)) ops.push(10, target.id, type);
		}
	});
	defaults = {};
	picker = null;
	documentListeners = /* @__PURE__ */ new Map();
	docNode = null;
}));
// ../../packages/tern/dist/native/blob.js
/** Encodes bytes as base64. Experimental. */
function toBase64(b) {
	let out = "";
	const n = b.length;
	let i = 0;
	for (; i + 2 < n; i += 3) {
		const v = b[i] << 16 | b[i + 1] << 8 | b[i + 2];
		out += B64[v >> 18] + B64[v >> 12 & 63] + B64[v >> 6 & 63] + B64[v & 63];
	}
	if (i < n) {
		const v = b[i] << 16 | (i + 1 < n ? b[i + 1] : 0) << 8;
		out += B64[v >> 18] + B64[v >> 12 & 63] + (i + 1 < n ? B64[v >> 6 & 63] : "=") + "=";
	}
	return out;
}
/** Decodes base64 into bytes. Experimental. */
function fromBase64(s) {
	let len = s.length;
	while (len > 0 && s.charCodeAt(len - 1) === 61) len--;
	const out = new Uint8Array(Math.floor(len * 3 / 4));
	let o = 0;
	let i = 0;
	for (; i + 3 < len; i += 4) {
		const v = B64_INDEX[s.charCodeAt(i)] << 18 | B64_INDEX[s.charCodeAt(i + 1)] << 12 | B64_INDEX[s.charCodeAt(i + 2)] << 6 | B64_INDEX[s.charCodeAt(i + 3)];
		out[o++] = v >> 16;
		out[o++] = v >> 8 & 255;
		out[o++] = v & 255;
	}
	if (len - i >= 2) {
		const v = B64_INDEX[s.charCodeAt(i)] << 18 | B64_INDEX[s.charCodeAt(i + 1)] << 12 | (len - i > 2 ? B64_INDEX[s.charCodeAt(i + 2)] << 6 : 0);
		out[o++] = v >> 16;
		if (len - i > 2) out[o++] = v >> 8 & 255;
	}
	return out;
}
function utf8$1(s) {
	return new TextEncoder().encode(s);
}
function concat(list) {
	if (list.length === 1) return list[0];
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
/** A File for a file the user picked, read from disk when asked. Experimental. */
function pickedFile(f) {
	const file = new File([], f.name, {
		type: f.type,
		lastModified: f.lastModified
	});
	file._data = null;
	file._path = f.path;
	file._size = f.size;
	return file;
}
/** Makes a FileList. Experimental. */
function fileList(files) {
	const list = files.slice();
	list.item = (i) => list[i] ?? null;
	return list;
}
/** A blob's data: URL. Experimental. */
function dataURL$1(b) {
	return `data:${b.type || "application/octet-stream"};base64,${toBase64(b._bytes())}`;
}
/**
* URL.createObjectURL: a picked file's file: URL, which the host's image
* view loads from disk; a blob in memory as a data: URL. Experimental.
*/
function createObjectURL(b) {
	if (!b._data && b._path) return "file://" + encodeURI(b._path);
	return dataURL$1(b);
}
var B64, B64_INDEX, Blob, File, FileReader;
var init_blob = __esmMin((() => {
	init_timers();
	B64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
	B64_INDEX = /* @__PURE__ */ new Uint8Array(128);
	for (let i = 0; i < 64; i++) B64_INDEX[B64.charCodeAt(i)] = i;
	Blob = class Blob {
		type;
		/** @internal The bytes, for a blob in memory. */
		_data = null;
		/** @internal The file, for a picked one; its bytes are read when asked for. */
		_path = "";
		/** @internal */
		_size = 0;
		constructor(parts = [], options = {}) {
			this.type = String(options.type ?? "").toLowerCase();
			const list = [];
			for (const p of parts) if (typeof p === "string") list.push(utf8$1(p));
			else if (p instanceof Blob) list.push(p._bytes());
			else if (p instanceof ArrayBuffer) list.push(new Uint8Array(p.slice(0)));
			else if (ArrayBuffer.isView(p)) list.push(new Uint8Array(p.buffer.slice(p.byteOffset, p.byteOffset + p.byteLength)));
			else list.push(utf8$1(String(p)));
			this._data = list.length ? concat(list) : /* @__PURE__ */ new Uint8Array(0);
			this._size = this._data.length;
		}
		get size() {
			return this._size;
		}
		/** @internal The bytes, read from the file of a picked one. */
		_bytes() {
			if (this._data) return this._data;
			return fromBase64(String(host("file", "read", this._path)));
		}
		async arrayBuffer() {
			const b = this._bytes();
			return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength);
		}
		async bytes() {
			return new Uint8Array(await this.arrayBuffer());
		}
		async text() {
			if (!this._data) return String(host("file", "text", this._path));
			return new TextDecoder().decode(this._data);
		}
		slice(start = 0, end = this.size, type = "") {
			const n = this.size;
			const from = start < 0 ? Math.max(n + start, 0) : Math.min(start, n);
			const to = end < 0 ? Math.max(n + end, 0) : Math.min(end, n);
			const b = new Blob([], { type });
			b._data = this._bytes().slice(from, Math.max(from, to));
			b._size = b._data.length;
			return b;
		}
	};
	File = class extends Blob {
		name;
		lastModified;
		webkitRelativePath = "";
		constructor(parts, name, options = {}) {
			super(parts, options);
			this.name = String(name);
			this.lastModified = options.lastModified ?? Date.now();
		}
	};
	FileReader = class {
		static EMPTY = 0;
		static LOADING = 1;
		static DONE = 2;
		readyState = 0;
		result = null;
		error = null;
		onloadstart = null;
		onprogress = null;
		onload = null;
		onerror = null;
		onabort = null;
		onloadend = null;
		/** @internal */
		_listeners = {};
		/** @internal */
		_run = 0;
		addEventListener(type, fn) {
			(this._listeners[type] ??= []).push(fn);
		}
		removeEventListener(type, fn) {
			const l = this._listeners[type];
			if (l) this._listeners[type] = l.filter((f) => f !== fn);
		}
		/** @internal */
		_fire(type) {
			const e = {
				type,
				target: this
			};
			const on = this["on" + type];
			if (on) on.call(this, e);
			for (const f of this._listeners[type] ?? []) f.call(this, e);
		}
		/** @internal */
		_read(b, as) {
			if (this.readyState === 1) throw new Error("InvalidStateError: the reader is busy");
			this.readyState = 1;
			this.result = null;
			this.error = null;
			const run = ++this._run;
			this._fire("loadstart");
			Promise.resolve().then(() => {
				if (run !== this._run) return;
				try {
					this.result = as(b);
					this.readyState = 2;
					this._fire("load");
				} catch (err) {
					this.error = err instanceof Error ? err : new Error(String(err));
					this.readyState = 2;
					this._fire("error");
				}
				this._fire("loadend");
			});
		}
		readAsArrayBuffer(b) {
			this._read(b, (x) => {
				const d = x._bytes();
				return d.buffer.slice(d.byteOffset, d.byteOffset + d.byteLength);
			});
		}
		readAsText(b) {
			this._read(b, (x) => x._data ? new TextDecoder().decode(x._data) : String(host("file", "text", x._path)));
		}
		readAsDataURL(b) {
			this._read(b, dataURL$1);
		}
		abort() {
			if (this.readyState !== 1) return;
			this._run++;
			this.readyState = 2;
			this.result = null;
			this._fire("abort");
			this._fire("loadend");
		}
	};
})), HYDRATION_ERROR, UNINITIALIZED, NAMESPACE_SVG, NAMESPACE_MATHML;
var init_constants$1 = __esmMin((() => {
	HYDRATION_ERROR = {};
	UNINITIALIZED = Symbol("uninitialized");
	NAMESPACE_SVG = "http://www.w3.org/2000/svg";
	NAMESPACE_MATHML = "http://www.w3.org/1998/Math/MathML";
}));
// ../../node_modules/.pnpm/esm-env@1.2.2/node_modules/esm-env/false.js
var init_false = __esmMin((() => {}));
// ../../node_modules/.pnpm/esm-env@1.2.2/node_modules/esm-env/index.js
var init_esm_env = __esmMin((() => {
	init_false();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/shared/utils.js
/** @param {Function} fn */
function run(fn) {
	return fn();
}
/** @param {Array<() => void>} arr */
function run_all(arr) {
	for (var i = 0; i < arr.length; i++) arr[i]();
}
/**
* TODO replace with Promise.withResolvers once supported widely enough
* @template [T=void]
*/
function deferred() {
	/** @type {(value: T) => void} */
	var resolve;
	/** @type {(reason: any) => void} */
	var reject;
	return {
		promise: new Promise((res, rej) => {
			resolve = res;
			reject = rej;
		}),
		resolve,
		reject
	};
}
var is_array, index_of, includes, array_from, define_property, get_descriptor, get_descriptors, object_prototype, array_prototype, get_prototype_of, has_own_property, noop, init_utils$2 = __esmMin((() => {
	is_array = Array.isArray;
	index_of = Array.prototype.indexOf;
	includes = Array.prototype.includes;
	array_from = Array.from;
	define_property = Object.defineProperty;
	get_descriptor = Object.getOwnPropertyDescriptor;
	get_descriptors = Object.getOwnPropertyDescriptors;
	object_prototype = Object.prototype;
	array_prototype = Array.prototype;
	get_prototype_of = Object.getPrototypeOf;
	has_own_property = Object.prototype.hasOwnProperty;
	noop = () => {};
})), CLEAN, DIRTY, MAYBE_DIRTY, INERT, DESTROYED, REACTION_RAN, DESTROYING, EFFECT_TRANSPARENT, EFFECT_PRESERVED, USER_EFFECT, EFFECT_OFFSCREEN, REACTION_IS_UPDATING, ASYNC, ERROR_VALUE, HAS_ABORT_CONTROLLER, ASSIGNED, STATE_SYMBOL, COMPONENT_SYMBOL, LEGACY_PROPS, ATTRIBUTES_CACHE, CLASS_CACHE, STYLE_CACHE, TEXT_CACHE, FORM_RESET_HANDLER, STALE_REACTION, IS_XHTML, CUSTOM_RENDERER_NODE_TYPE_MAP;
var init_constants = __esmMin((() => {
	CLEAN = 1024;
	DIRTY = 2048;
	MAYBE_DIRTY = 4096;
	INERT = 8192;
	DESTROYED = 16384;
	REACTION_RAN = 32768;
	DESTROYING = 1 << 25;
	EFFECT_TRANSPARENT = 65536;
	EFFECT_PRESERVED = 1 << 19;
	USER_EFFECT = 1 << 20;
	EFFECT_OFFSCREEN = 1 << 25;
	REACTION_IS_UPDATING = 1 << 21;
	ASYNC = 1 << 22;
	ERROR_VALUE = 1 << 23;
	HAS_ABORT_CONTROLLER = 1 << 27;
	ASSIGNED = 1 << 26;
	STATE_SYMBOL = Symbol("$state");
	COMPONENT_SYMBOL = Symbol("component");
	LEGACY_PROPS = Symbol("legacy props");
	ATTRIBUTES_CACHE = Symbol("attributes");
	CLASS_CACHE = Symbol("class");
	STYLE_CACHE = Symbol("style");
	TEXT_CACHE = Symbol("text");
	FORM_RESET_HANDLER = Symbol("form reset");
	STALE_REACTION = new class StaleReactionError extends Error {
		name = "StaleReactionError";
		message = "The reaction that called `getAbortSignal()` was re-run or destroyed";
	}();
	IS_XHTML = !!globalThis.document?.contentType && /* @__PURE__ */ globalThis.document.contentType.includes("xml");
	CUSTOM_RENDERER_NODE_TYPE_MAP = {
		fragment: 11,
		element: 1,
		text: 3,
		comment: 8
	};
}));
/**
* Reading a derived belonging to a now-destroyed effect may result in stale values
*/
function derived_inert() {
	console.warn(`https://svelte.dev/e/derived_inert`);
}
/**
* Hydration failed because the initial UI does not match what was rendered on the server. The error occurred near %location%
* @param {string | undefined | null} [location]
*/
function hydration_mismatch(location) {
	console.warn(`https://svelte.dev/e/hydration_mismatch`);
}
/**
* A `<svelte:boundary>` `reset` function only resets the boundary the first time it is called
*/
function svelte_boundary_reset_noop() {
	console.warn(`https://svelte.dev/e/svelte_boundary_reset_noop`);
}
var init_warnings = __esmMin((() => {
	init_esm_env();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/hydration.js
/** @param {boolean} value */
function set_hydrating(value) {
	hydrating = value;
}
/** @param {TemplateNode | null} node */
function set_hydrate_node(node) {
	if (node === null) {
		hydration_mismatch();
		throw HYDRATION_ERROR;
	}
	return hydrate_node = node;
}
function hydrate_next() {
	return set_hydrate_node(/* @__PURE__ */ get_next_sibling(hydrate_node));
}
/** @param {TemplateNode} node */
function reset(node) {
	if (!hydrating) return;
	if (/* @__PURE__ */ get_next_sibling(hydrate_node) !== null) {
		hydration_mismatch();
		throw HYDRATION_ERROR;
	}
	hydrate_node = node;
}
function next(count = 1) {
	if (hydrating) {
		var i = count;
		var node = hydrate_node;
		while (i--) node = /* @__PURE__ */ get_next_sibling(node);
		hydrate_node = node;
	}
}
/**
* Skips or removes (depending on {@link remove}) all nodes starting at `hydrate_node` up until the next hydration end comment
* @param {boolean} remove
*/
function skip_nodes(remove = true) {
	var depth = 0;
	var node = hydrate_node;
	while (true) {
		if (node_type(node) === 8) {
			var data = get_node_value(node) ?? "";
			if (data === "]") {
				if (depth === 0) return node;
				depth -= 1;
			} else if (data === "[" || data === "[!" || data.startsWith("[?") || data[0] === "[" && !isNaN(Number(data.slice(1)))) depth += 1;
		}
		var next = /* @__PURE__ */ get_next_sibling(node);
		if (remove) remove_node(node);
		node = next;
	}
}
/**
*
* @param {TemplateNode} node
*/
function read_hydration_instruction(node) {
	if (!node || node_type(node) !== 8) {
		hydration_mismatch();
		throw HYDRATION_ERROR;
	}
	return get_node_value(node) ?? "";
}
var hydrating, hydrate_node;
var init_hydration = __esmMin((() => {
	init_constants();
	init_constants$1();
	init_warnings();
	init_operations();
	hydrating = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/equality.js
/** @import { Equals } from '#client' */
/** @type {Equals} */
function equals(value) {
	return value === this.v;
}
/**
* @param {unknown} a
* @param {unknown} b
* @returns {boolean}
*/
function safe_not_equal(a, b) {
	return a != a ? b == b : a !== b || a !== null && typeof a === "object" || typeof a === "function";
}
/** @type {Equals} */
function safe_equals(value) {
	return !safe_not_equal(value, this.v);
}
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/shared/errors.js
var init_errors$1 = __esmMin((() => {}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/errors.js
/**
* `%operation%` is not supported when rendering with a custom renderer
* @param {string} operation
* @returns {never}
*/
function custom_renderer_unsupported_operation(operation) {
	throw new Error(`https://svelte.dev/e/custom_renderer_unsupported_operation`);
}
/**
* Keyed each block has duplicate key `%value%` at indexes %a% and %b%
* @param {string} a
* @param {string} b
* @param {string | undefined | null} [value]
* @returns {never}
*/
function each_key_duplicate(a, b, value) {
	throw new Error(`https://svelte.dev/e/each_key_duplicate`);
}
/**
* `%rune%` cannot be used inside an effect cleanup function
* @param {string} rune
* @returns {never}
*/
function effect_in_teardown(rune) {
	throw new Error(`https://svelte.dev/e/effect_in_teardown`);
}
/**
* Effect cannot be created inside a `$derived` value that was not itself created inside an effect
* @returns {never}
*/
function effect_in_unowned_derived() {
	throw new Error(`https://svelte.dev/e/effect_in_unowned_derived`);
}
/**
* `%rune%` can only be used inside an effect (e.g. during component initialisation)
* @param {string} rune
* @returns {never}
*/
function effect_orphan(rune) {
	throw new Error(`https://svelte.dev/e/effect_orphan`);
}
/**
* Maximum update depth exceeded. This typically indicates that an effect reads and writes the same piece of state
* @returns {never}
*/
function effect_update_depth_exceeded() {
	throw new Error(`https://svelte.dev/e/effect_update_depth_exceeded`);
}
/**
* Svelte's DOM operations have not been initialized. This can happen if a bundler incorrectly removes side-effect-only imports. Check the `sideEffects` setting in your package.json
* @returns {never}
*/
function invalid_bundler_config() {
	throw new Error(`https://svelte.dev/e/invalid_bundler_config`);
}
/**
* Cannot do `bind:%key%={undefined}` when `%key%` has a fallback value
* @param {string} key
* @returns {never}
*/
function props_invalid_value(key) {
	throw new Error(`https://svelte.dev/e/props_invalid_value`);
}
/**
* Cannot render content belonging to %guest% inside %host%. A custom renderer must define `embed` or `host` to be combined with another renderer
* @param {string} guest
* @param {string} host
* @returns {never}
*/
function renderer_cannot_cross(guest, host) {
	throw new Error(`https://svelte.dev/e/renderer_cannot_cross`);
}
/**
* A snippet created in a component that was compiled without `experimental.customRenderer` cannot be rendered by a custom renderer
* @returns {never}
*/
function snippet_renderer_mismatch() {
	throw new Error(`https://svelte.dev/e/snippet_renderer_mismatch`);
}
/**
* Property descriptors defined on `$state` objects must contain `value` and always be `enumerable`, `configurable` and `writable`.
* @returns {never}
*/
function state_descriptors_fixed() {
	throw new Error(`https://svelte.dev/e/state_descriptors_fixed`);
}
/**
* Cannot set prototype of `$state` object
* @returns {never}
*/
function state_prototype_fixed() {
	throw new Error(`https://svelte.dev/e/state_prototype_fixed`);
}
/**
* Updating state inside `$derived(...)`, `$inspect(...)` or a template expression is forbidden. If the value should not be reactive, declare it without `$state`
* @returns {never}
*/
function state_unsafe_mutation() {
	throw new Error(`https://svelte.dev/e/state_unsafe_mutation`);
}
/**
* A `<svelte:boundary>` `reset` function cannot be called while an error is still being handled
* @returns {never}
*/
function svelte_boundary_reset_onerror() {
	throw new Error(`https://svelte.dev/e/svelte_boundary_reset_onerror`);
}
var init_errors = __esmMin((() => {
	init_esm_env();
	init_errors$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/shared/clone.js
var init_clone = __esmMin((() => {
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/task.js
function run_micro_tasks() {
	var tasks = micro_tasks;
	micro_tasks = [];
	run_all(tasks);
}
/**
* @param {() => void} fn
*/
function queue_micro_task(fn) {
	if (micro_tasks.length === 0 && !is_flushing_sync) {
		var tasks = micro_tasks;
		queueMicrotask(() => {
			if (tasks === micro_tasks) run_micro_tasks();
		});
	}
	micro_tasks.push(fn);
}
/**
* Synchronously run any queued tasks.
*/
function flush_tasks() {
	while (micro_tasks.length > 0) run_micro_tasks();
}
var micro_tasks;
var init_task = __esmMin((() => {
	init_utils$2();
	init_batch();
	micro_tasks = [];
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/status.js
/**
* @param {Signal} signal
* @param {number} status
*/
function set_signal_status(signal, status) {
	signal.f = signal.f & STATUS_MASK | status;
}
/**
* Set a derived's status to CLEAN or MAYBE_DIRTY based on its connection state.
* @param {Derived} derived
*/
function update_derived_status(derived) {
	if ((derived.f & 512) !== 0 || derived.edges === null) set_signal_status(derived, CLEAN);
	else set_signal_status(derived, MAYBE_DIRTY);
}
var STATUS_MASK;
var init_status = __esmMin((() => {
	init_constants();
	STATUS_MASK = ~(DIRTY | MAYBE_DIRTY | CLEAN);
}));
var init_dev = __esmMin((() => {
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/context.js
/** @param {ComponentContext | null} context */
function set_component_context(context) {
	component_context = context;
}
/**
* @param {Record<string, unknown>} props
* @param {any} runes
* @param {Function} [fn]
* @returns {void}
*/
function push(props, runes = false, fn) {
	component_context = {
		p: component_context,
		i: false,
		c: null,
		e: null,
		s: props,
		x: null,
		r: active_effect,
		l: legacy_mode_flag && !runes ? {
			s: null,
			u: null,
			$: []
		} : null
	};
}
/**
* @template {Record<string, any>} T
* @param {T} [component]
* @returns {T}
*/
function pop(component) {
	var context = component_context;
	var effects = context.e;
	if (effects !== null) {
		context.e = null;
		for (var fn of effects) create_user_effect(fn);
	}
	if (component !== void 0) context.x = component;
	context.i = true;
	component_context = context.p;
	return mark_as_component(component);
}
/**
* Add a symbol to the object (or create one if undefined) to mark it as a component so it isn't proxified.
* @param {any} component
*/
function mark_as_component(component = {}) {
	define_property(component, COMPONENT_SYMBOL, { value: true });
	return component;
}
/** @returns {boolean} */
function is_runes() {
	return !legacy_mode_flag || component_context !== null && component_context.l === null;
}
var component_context;
var init_context = __esmMin((() => {
	init_esm_env();
	init_errors();
	init_runtime();
	init_effects();
	init_flags();
	init_constants();
	init_utils$2();
	component_context = null;
}));
/**
* Makes `value` the current renderer (`null` for the DOM), returning the previous one.
* Every call must be matched by a call to `pop_renderer` with the returned value
* (in a `finally` block, if anything in between can throw).
*
* Custom renderers never hydrate, so hydration is suspended while one is active.
* This doesn't allocate, since it runs for every effect when custom renderers are used.
* @param {Renderer<any> | null} value
* @returns {Renderer<any> | null}
*/
function push_renderer(value) {
	var previous = current_renderer;
	current_renderer = value;
	depth += 1;
	if (hydrating && value !== null) {
		set_hydrating(false);
		suspended_hydration_at.push(depth);
	}
	return previous;
}
/**
* Restores the renderer that was current before the matching `push_renderer` call
* @param {Renderer<any> | null} previous The value returned by `push_renderer`
*/
function pop_renderer(previous) {
	if (suspended_hydration_at[suspended_hydration_at.length - 1] === depth) {
		suspended_hydration_at.pop();
		set_hydrating(true);
	}
	depth -= 1;
	current_renderer = previous;
}
var current_renderer, depth, suspended_hydration_at;
var init_state = __esmMin((() => {
	init_hydration();
	current_renderer = null;
	depth = 0;
	suspended_hydration_at = [];
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/async.js
/**
* @param {Blocker[]} blockers
* @param {Array<() => any>} sync
* @param {Array<() => Promise<any>>} async
* @param {(values: Value[]) => any} fn
*/
function flatten$1(blockers, sync, async, fn) {
	fn(sync.map(is_runes() ? derived : derived_safe_equal));
}
/**
* The batch that `batch` was merged into, if any (transitively), else `batch` itself
* @param {Batch} batch
*/
function merge_target(batch) {
	while (batch.merged !== null) batch = batch.merged;
	return batch;
}
var init_async$1 = __esmMin((() => {
	init_constants();
	init_esm_env();
	init_context();
	init_state();
	init_flags();
	init_error_handling();
	init_runtime();
	init_batch();
	init_deriveds();
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/debug.js
var init_debug = __esmMin((() => {
	init_constants();
	init_clone();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/deriveds.js
/**
* @template V
* @param {() => V} fn
* @returns {Derived<V>}
*/
/*#__NO_SIDE_EFFECTS__*/
function derived(fn) {
	var flags = 2 | DIRTY;
	if (active_effect !== null) active_effect.f |= EFFECT_PRESERVED;
	return {
		ctx: component_context,
		deps: null,
		dv: null,
		edges: null,
		effects: null,
		equals,
		f: flags,
		fn,
		reactions: null,
		rv: 0,
		v: UNINITIALIZED,
		wv: 0,
		parent: active_effect,
		ac: null
	};
}
/**
* @template V
* @param {() => V} fn
* @returns {Derived<V>}
*/
/*#__NO_SIDE_EFFECTS__*/
function user_derived(fn) {
	const d = /* @__PURE__ */ derived(fn);
	push_reaction_value(d);
	return d;
}
/**
* @template V
* @param {() => V} fn
* @returns {Derived<V>}
*/
/*#__NO_SIDE_EFFECTS__*/
function derived_safe_equal(fn) {
	const signal = /* @__PURE__ */ derived(fn);
	signal.equals = safe_equals;
	return signal;
}
/**
* @param {Derived} derived
* @returns {void}
*/
function destroy_derived_effects(derived) {
	var effects = derived.effects;
	if (effects !== null) {
		derived.effects = null;
		for (var i = 0; i < effects.length; i += 1) destroy_effect(effects[i]);
	}
}
/**
* @template T
* @param {Derived} derived
* @returns {T}
*/
function execute_derived(derived) {
	var prev_active_effect = active_effect;
	var parent = derived.parent;
	if (!is_destroying_effect && parent !== null && derived.v !== UNINITIALIZED && (parent.f & 24576) !== 0) {
		derived_inert();
		update_derived_status(derived);
		return derived.v;
	}
	set_active_effect(parent);
	try {
		destroy_derived_effects(derived);
		return update_reaction(derived);
	} finally {
		set_active_effect(prev_active_effect);
	}
}
/**
* Update the global state of a derived, adopting the active batch's run if its view has
* become the real world (e.g. because a fork was committed), or re-evaluating it otherwise.
* `signal` can be a source, too, which is cheaper than checking first (this is called for every dependency that
* is checked): only reactions ever get a dirty status, so `is_dirty` returns `false` for a source right away
* @param {Value} signal
* @returns {void}
*/
function update_derived(signal) {
	var derived = signal;
	if (!is_dirty(derived)) return;
	var records = view_batch?.records;
	var record = records?.get(derived);
	if (record !== void 0 && is_current(record.deps, record.dv)) {
		/** @type {Map<Reaction, BatchRecord>} */ records.delete(derived);
		promote_record(derived, record);
	} else execute_derived(derived);
}
/**
* The value of `derived` as the view of the world of the active batch sees it, with its version: an
* assigned value that holds, or a run of it whose versions are what the view holds — a record in the
* batch, or the derived itself (i.e. its global state) — or else a new run. Results are cached for the
* lifetime of the view (see `view_cache`), unless the derived is disconnected, in which case nothing
* would remove them from the cache when they become stale — they are only reused within one derived read,
* until the next explicit write (see `get_view_check`).
* @param {Derived} derived
* @returns {Derived | DerivedRecord | BatchValue}
*/
function get_view(derived) {
	var cache = view_cache;
	var entry = cache.get(derived);
	if (entry !== void 0) return entry;
	if (derived_checks !== null && (derived.f & 512) === 0) {
		entry = get_view_check(derived);
		if (entry !== void 0) return entry;
	}
	var checks_version = derived_checks_version;
	var batch = view_batch;
	var written = batch_values.get(derived);
	var held = written ?? derived;
	var assigned = written === void 0 ? (derived.f & ASSIGNED) !== 0 : written.assigned;
	var record = batch.get_record(derived);
	if (assigned && !changed_since((record ?? derived).deps, held.wv)) entry = held;
	else if (record !== void 0 && is_current(record.deps, record.dv)) entry = record;
	else if (written === void 0 && !assigned && derived.dv !== null && is_current(derived.deps, derived.dv)) entry = derived;
	else {
		execute_derived(derived);
		entry = batch.records?.get(derived) ?? derived;
	}
	if ((derived.f & 512) !== 0) cache.set(derived, entry);
	else if (derived_checks !== null) set_view_check(derived, entry, checks_version);
	return entry;
}
/**
* @param {Derived} derived
*/
function freeze_derived_effects(derived) {
	if (derived.effects === null) return;
	for (const e of derived.effects) if (e.teardown || (e.f & 0x8000000) !== 0) {
		e.teardown?.();
		abort_all(e);
		if (e.fn !== null) e.teardown = noop;
		remove_reactions(e);
		destroy_effect_children(e);
	}
}
/**
* @param {Derived} derived
*/
function unfreeze_derived_effects(derived) {
	if (derived.effects === null) return;
	for (const e of derived.effects) if (e.teardown && e.fn !== null) update_effect(e);
}
var OBSOLETE;
var init_deriveds = __esmMin((() => {
	init_esm_env();
	init_constants();
	init_runtime();
	init_errors();
	init_warnings();
	init_effects();
	init_sources();
	init_dev();
	init_flags();
	init_context();
	init_constants$1();
	init_batch();
	init_async$1();
	init_utils$2();
	init_status();
	init_debug();
	OBSOLETE = Symbol("obsolete");
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/batch.js
/** @param {TeardownContext | null} context */
function set_teardown_context(context) {
	teardown_context = context;
}
/** @param {Map<Value, BatchValue>} [values] */
function push_teardown_context(values) {
	var context = teardown_context = {
		reverted_values: new Map(teardown_context?.reverted_values),
		derived_cache: /* @__PURE__ */ new Map(),
		parent: teardown_context
	};
	for (const [source, value] of values ?? []) context.reverted_values.set(source, value);
	return context;
}
/**
* A write in a teardown remains visible after returning to an enclosing teardown view,
* and the deriveds that teardowns evaluated may depend on it
* @param {Value} source
*/
function teardown_write(source) {
	for (var context = teardown_context; context !== null; context = context.parent) {
		context.reverted_values.delete(source);
		context.derived_cache.clear();
	}
}
/**
* @param {(() => void) | null} fn
*/
function set_before_effects(fn) {
	before_effects = fn;
}
/**
* Synchronously flush any pending updates.
* Returns void if no callback is provided, otherwise returns the result of calling the callback.
* @template [T=void]
* @param {(() => T) | undefined} [fn]
* @returns {T}
*/
function flushSync(fn) {
	var was_flushing_sync = is_flushing_sync;
	var previous_view_batch = view_batch !== current_batch ? view_batch : null;
	is_flushing_sync = true;
	try {
		var result;
		if (fn) {
			flushSync();
			result = fn();
		}
		while (true) {
			flush_tasks();
			if (current_batch === null) return result;
			current_batch.flush();
		}
	} finally {
		is_flushing_sync = was_flushing_sync;
		view_batch = previous_view_batch;
	}
}
function infinite_loop_guard() {
	try {
		effect_update_depth_exceeded();
	} catch (error) {
		invoke_error_boundary(error, last_scheduled_effect);
	}
}
/**
* An effect (as opposed to a render effect, which keeps the offscreen content up to date) inside a boundary
* that is still pending doesn't run when the batch commits. The boundary keeps it until it is revealed,
* and hands it to the batch that reveals it (see `Boundary#reveal`)
* TODO I feel like there's probably a less roundabout way to achieve this
* @param {Effect} effect
* @returns {boolean} whether the effect was deferred
*/
function defer_if_pending(effect) {
	if ((effect.f & 32772) !== 4) return false;
	for (var boundary = effect.b; boundary !== null; boundary = boundary.parent) if (boundary.is_pending) {
		boundary.defer_effect(effect);
		return true;
	}
	return false;
}
/**
* `earlier_writes` includes writes from the pre-effect phase. Eager block teardowns
* revert the running effect's writes, but not these earlier writes.
* @param {Array<Effect>} effects
* @param {Map<Value, BatchValue> | null} [earlier_writes]
* @returns {Map<Value, BatchValue> | null}
*/
function flush_queued_effects(effects, earlier_writes = null) {
	var length = effects.length;
	if (length === 0) return earlier_writes;
	var i = 0;
	while (i < length) {
		var effect = effects[i++];
		if ((effect.f & 24576) === 0 && !current_batch?.is_skipped(effect) && !defer_if_pending(effect) && is_dirty(effect)) {
			eager_block_effects = /* @__PURE__ */ new Set();
			var version = write_version;
			update_effect(effect);
			if (effect.edges === null && effect.first === null && effect.nodes === null && effect.teardown === null && effect.ac === null) unlink_effect(effect);
			if (eager_block_effects?.size > 0) {
				var previous_teardown_context = teardown_context;
				if (earlier_writes !== null) push_teardown_context(earlier_writes);
				var previous_eager_block_writes = eager_block_writes;
				eager_block_writes = new Map(earlier_writes);
				try {
					for (const e of eager_block_effects) {
						if ((e.f & 24576) !== 0 || current_batch?.is_skipped(e)) continue;
						/** @type {Effect[]} */
						const ordered_effects = [e];
						let ancestor = e.parent;
						while (ancestor !== null) {
							if (eager_block_effects.has(ancestor)) {
								eager_block_effects.delete(ancestor);
								ordered_effects.push(ancestor);
							}
							ancestor = ancestor.parent;
						}
						for (let j = ordered_effects.length - 1; j >= 0; j--) {
							const e = ordered_effects[j];
							if ((e.f & 24576) !== 0 || current_batch?.is_skipped(e)) continue;
							update_effect(e);
						}
					}
				} finally {
					eager_block_writes = previous_eager_block_writes;
					eager_block_effects?.clear();
					teardown_context = previous_teardown_context;
				}
			}
			if (write_version !== version && current_batch !== null && captured_writes !== null) for (const value of captured_writes) {
				var write = current_batch.current.get(value);
				if (write !== void 0 && write.wv > version) (earlier_writes ??= /* @__PURE__ */ new Map()).set(value, write);
			}
		}
		captured_writes?.clear();
	}
	eager_block_effects = null;
	return earlier_writes;
}
/**
* The next batch after `batch` that wrote `source`, if any. Its write comes after one of `batch` in order, so
* that one isn't the real-world value. Forks are skipped: their writes only exist in their own view of the world
* @param {Batch} batch
* @param {Value} source
*/
function later_writer(batch, source) {
	var later = batch.next;
	while (later !== null && (later.is_fork || !later.current.has(source))) later = later.next;
	return later;
}
/**
* Make a write the real-world value of `source`. A write to a derived is an assignment, whose
* value holds until one of the derived's dependencies is written after it (see `changed_since`)
* @param {Value} source
* @param {BatchValue} entry
*/
function apply(source, entry) {
	invalidate_derived_checks();
	source.v = entry.v;
	source.wv = entry.wv;
	source.f = entry.e ? source.f | ERROR_VALUE : source.f & ~ERROR_VALUE;
	if ((source.f & 2) !== 0) {
		source.f |= ASSIGNED;
		update_derived_status(source);
	}
}
/**
* Run `fn` with the real world (i.e. the latest values) as the active view, regardless of which batch is active
* @param {() => void} fn
*/
function in_real_world(fn) {
	var previous_batch_values = batch_values;
	var previous_view_cache = view_cache;
	var previous_view_batch = view_batch;
	batch_values = view_cache = view_batch = null;
	try {
		fn();
	} finally {
		batch_values = previous_batch_values;
		view_cache = previous_view_cache;
		view_batch = previous_view_batch;
	}
}
/**
* Mark all the effects inside a skipped branch CLEAN, so that they can be correctly
* rescheduled later (if the branch survives, its effects are re-validated, see `unskip_effect`)
* @param {Effect} effect
* @param {boolean} force reset even clean branches following an error
*/
function reset_branch(effect, force = false) {
	if (!force && (effect.f & 32) !== 0 && (effect.f & 1024) !== 0) return;
	set_signal_status(effect, CLEAN);
	var e = effect.first;
	while (e !== null) {
		reset_branch(e, force);
		e = e.next;
	}
}
var first_batch, last_batch, current_batch, processing_batch, teardown_context, batch_values, view_cache, view_batch, last_scheduled_effect, rebases, is_flushing_sync, collected_effects, legacy_updates, flush_count, seen, count_deps, uid, last_processed, Batch, before_effects, is_flushing_effects, captured_writes, eager_block_effects, eager_block_writes;
var init_batch = __esmMin((() => {
	init_constants();
	init_flags();
	init_utils$2();
	init_runtime();
	init_errors();
	init_task();
	init_esm_env();
	init_error_handling();
	init_sources();
	init_effects();
	init_constants$1();
	init_status();
	init_dev();
	init_deriveds();
	init_context();
	init_async$1();
	first_batch = null;
	last_batch = null;
	current_batch = null;
	processing_batch = null;
	teardown_context = null;
	batch_values = null;
	view_cache = null;
	view_batch = null;
	last_scheduled_effect = null;
	rebases = /* @__PURE__ */ new Set();
	is_flushing_sync = false;
	collected_effects = null;
	legacy_updates = null;
	flush_count = 0;
	seen = null;
	count_deps = 0;
	uid = 1;
	last_processed = null;
	Batch = class Batch {
		id = uid++;
		/** True as soon as `#process` was called */
		started = false;
		linked = true;
		/** @type {Batch | null} */
		prev = null;
		/** @type {Batch | null} */
		next = null;
		/** @type {Map<Effect, ReturnType<typeof deferred<any>>>} */
		async_deriveds = /* @__PURE__ */ new Map();
		/**
		* The current values (and their versions) of any sources that are updated in this batch,
		* including deriveds that were overridden via assignment — until it commits them (see `#commit`).
		* Its keys are those of `this.previous`, plus the sources this batch gave their first value. `e` says whether
		* the value is an error
		* @type {Map<Value, BatchValue>}
		*/
		current = /* @__PURE__ */ new Map();
		/**
		* The values (and their versions) of any sources that are updated in this batch _before_ those updates took place.
		* For a derived, `assigned` says whether its value before was assigned, too (otherwise it was computed).
		* A source that this batch gave its first value (e.g. an async expression that resolved for the first time) has
		* no entry: there's no value from before it, so other views can't undo the write, and teardowns don't revert it.
		* @type {Map<Value, BatchValue>}
		*/
		previous = /* @__PURE__ */ new Map();
		/**
		* Results of reactions that belong to this batch rather than to the real world:
		* deriveds evaluated in this batch's view of the world with values that are not the
		* latest ones, and block/async effects that ran while this batch was processed.
		* Effect records become global state when the batch commits (see `promote_record`)
		* @type {Map<Reaction, BatchRecord> | null}
		*/
		records = null;
		/**
		* Earlier batches whose changes are part of this batch's view of the world, because
		* they intersect with it (this batch will be merged into them, see `#merge`)
		* @type {Batch[]}
		*/
		folded = [];
		/**
		* When the batch is committed (and the DOM is updated), we need to remove old branches
		* and append new ones by calling the functions added inside (if/each/key/etc) blocks.
		* Each callback maps to the writes that apply in the teardowns it causes, if it was added
		* while block effects re-ran eagerly (see `eager_block_writes`)
		* @type {Map<(batch: Batch) => void, Map<Value, BatchValue> | null>}
		*/
		#commit_callbacks = /* @__PURE__ */ new Map();
		/**
		* If a fork is discarded, we need to destroy any effects that are no longer needed
		* (see `#commit_callbacks`)
		* @type {Map<(batch: Batch) => void, Map<Value, BatchValue> | null>}
		*/
		#discard_callbacks = /* @__PURE__ */ new Map();
		/**
		* Async effects that are currently in flight
		* @type {Map<Effect, number>}
		*/
		#pending = /* @__PURE__ */ new Map();
		/**
		* Effects whose async work settled, waiting to be removed from `#pending`
		* when this batch starts processing (so another batch flushing first doesn't
		* treat this batch's boundary work as rendered before it flushes)
		* @type {Effect[]}
		*/
		#decremented = [];
		/**
		* A deferred that resolves when the batch is committed, used with `settled()`
		* TODO replace with Promise.withResolvers once supported widely enough
		* @type {{ promise: Promise<void>, resolve: (value?: any) => void, reject: (reason: unknown) => void } | null}
		*/
		#deferred = null;
		/**
		* Effects to (re-)validate when this batch is processed next, and their status (DIRTY or MAYBE_DIRTY):
		* those that were scheduled while it wasn't being processed (see {@link schedule}), and those whose run
		* was deferred because it has pending work (see `#defer_effects`)
		* @type {Map<Effect, number>}
		*/
		#unprocessed = /* @__PURE__ */ new Map();
		/**
		* Effects that were scheduled in this batch but not yet 'resolved' into the
		* root effects that need to be flushed. Resolving — the upwards traversal that
		* marks the path to each effect on the shared effect tree (see #resolve) — is
		* deferred until the batch is processed, so that the markers are created and
		* consumed within a single traversal. Scheduling into other batches (which can
		* happen concurrently, e.g. while a batch is committed) can therefore never
		* observe (and be confused by) this batch's markers.
		* May contain duplicates — deduplication happens during resolving
		* @type {Effect[]}
		*/
		#scheduled = [];
		/**
		* Branches that still exist, but will be destroyed when this batch
		* is committed — we skip over these during `#process`
		* @type {Set<Effect>}
		*/
		#skipped_branches = /* @__PURE__ */ new Set();
		/**
		* Branches that this batch selected (see `unskip_effect`). A branch that is offscreen until
		* it is committed (see `EFFECT_OFFSCREEN`) only exists in the views of the batches that selected it
		* @type {Set<Effect>}
		*/
		#unskipped_branches = /* @__PURE__ */ new Set();
		is_fork = false;
		/**
		* The batch that this one was merged into, if any (see `#merge`). Its async work that is still in flight
		* continues as part of that one
		* @type {Batch | null}
		*/
		merged = null;
		/**
		* Batches whose runs this batch aborted. Merge into them before waiting for pending work.
		* Requests belong to this batch because a synchronous derived can abort outside traversal,
		* before an unrelated batch is processed (e.g. a fork being committed).
		* @type {Set<Batch>}
		*/
		merge_requests = /* @__PURE__ */ new Set();
		#committed = false;
		#decrement_queued = false;
		constructor() {
			if (last_batch === null) first_batch = last_batch = this;
			else {
				last_batch.next = this;
				this.prev = last_batch;
			}
			last_batch = this;
		}
		#is_deferred() {
			return false;
		}
		/**
		* Whether `effect` is a branch that this batch skips, or that only exists offscreen for other batches
		* @param {Effect} effect
		*/
		#skips(effect) {
			return this.#skipped_branches.has(effect) || (effect.f & 33554432) !== 0 && !this.#unskipped_branches.has(effect);
		}
		/**
		* Whether `effect` is inside a branch that this batch skips, i.e. doesn't exist in its view of the world
		* @param {Effect} effect
		*/
		is_skipped(effect) {
			for (var e = effect; e !== null; e = e.parent) if (this.#skips(e)) return true;
			return false;
		}
		/**
		* Whether async work in `effect` holds up this batch — or, with `root`, the boundary whose content `root` is.
		* It doesn't if the effect is inside a branch that this batch skips (the branch is going to be destroyed),
		* or inside a boundary that is pending (which shows its pending snippet in the meantime).
		* Unlike a skipped branch, the content of a pending boundary does exist in the view of the batch: its
		* effects are still re-validated (see `#revalidate`), they just don't keep the batch from committing
		* @param {Effect} effect
		* @param {Effect | null} [root]
		*/
		is_blocked_by(effect, root = null) {
			return false;
		}
		/**
		* Whether `root` (a boundary's `#main_effect`) exists and has no blocking pending async work in this batch's view
		* @param {Effect} root
		*/
		is_boundary_ready(root) {
			return true;
		}
		/**
		* @param {Effect} effect
		*/
		skip_effect(effect) {
			this.#skipped_branches.add(effect);
			this.#unskipped_branches.delete(effect);
		}
		/**
		* @param {Effect} effect
		*/
		unskip_effect(effect) {
			if (this.#skipped_branches.delete(effect) || !this.#unskipped_branches.has(effect) && ((effect.f & 33554432) !== 0 || this.folded.some((batch) => batch.#skipped_branches.has(effect)))) this.revalidate_branch(effect);
			this.#unskipped_branches.add(effect);
		}
		/**
		* Like `unskip_effect`, for a branch that was just created offscreen while this batch is processed.
		* Its effects ran in this batch's view of the world when they were created, so there's nothing to re-validate
		* TODO can we skip revalidation in `unskip_effect` in more cases, by detecting whether things changed
		* inside a branch while it was skipped?
		* @param {Effect} effect
		*/
		unskip_new_effect(effect) {
			this.#unskipped_branches.add(effect);
		}
		/**
		* @param {Effect} effect
		*/
		revalidate_branch(effect) {
			for (var e = effect.first; e !== null; e = e.next) {
				var flags = e.f;
				if ((flags & 24576) === 0 && !this.#skips(e)) {
					if ((flags & 131168) === 0 && e.fn !== null) this.schedule(e, MAYBE_DIRTY);
					this.revalidate_branch(e);
				}
			}
		}
		/**
		* Convert the effects that were scheduled in this batch into the root effects
		* that need to be traversed, marking the path to each effect (by clearing the
		* `CLEAN` flag on ancestor branches) so that the traversal can find them.
		* This happens right before traversal rather than at scheduling time, so that
		* the markers left on the (shared) effect tree are created and consumed within
		* a single traversal — scheduling into other batches can never observe them
		* @returns {Effect[]}
		*/
		#resolve() {
			/** @type {Effect[]} */
			var roots = [];
			for (const effect of this.#scheduled) {
				if ((effect.f & 16384) !== 0 || (effect.f & 6144) === 0) continue;
				var e = effect;
				var covered = false;
				while (e.parent !== null) {
					e = e.parent;
					var flags = e.f;
					if ((flags & 96) !== 0) {
						if ((flags & 1024) === 0) {
							covered = true;
							break;
						}
						e.f ^= CLEAN;
					}
				}
				if (!covered) roots.push(e);
			}
			this.#scheduled = [];
			return roots;
		}
		#process() {
			/** @type {Batch | null} */
			var batch = this;
			while (batch !== null) batch = batch.#process_step();
		}
		/**
		* Processes this batch and returns the batch that needs to be processed next, if any
		* @returns {Batch | null}
		*/
		#process_step() {
			current_batch = processing_batch = this;
			if (this.#decremented.length > 0) {
				for (const effect of this.#decremented) {
					var count = this.#pending.get(effect) ?? 0;
					if (count <= 1) this.#pending.delete(effect);
					else this.#pending.set(effect, count - 1);
				}
				this.#decremented.length = 0;
			}
			teardown_context?.derived_cache.clear();
			this.started = true;
			last_processed = this.id;
			if (this.#unprocessed.size > 0) {
				for (const [e, status] of this.#unprocessed) this.#add(e, status);
				this.#unprocessed.clear();
			}
			this.activate();
			/** @type {Effect[]} */
			var effects = collected_effects = [];
			/** @type {Effect[]} */
			var render_effects = [];
			/**
			* @type {Effect[]}
			* @deprecated when we get rid of legacy mode and stores, we can get rid of this
			*/
			var updates = legacy_updates = [];
			while (this.#scheduled.length > 0) {
				if (flush_count++ > 1e3) {
					this.#unlink();
					infinite_loop_guard();
				}
				for (const root of this.#resolve()) try {
					this.#traverse(root, effects, render_effects);
				} catch (e) {
					reset_branch(root, true);
					if (!this.#is_deferred()) this.discard();
					throw e;
				}
				if (this.#scheduled.length > 0) {
					for (const effect of render_effects) this.#scheduled.push(effect);
					for (const effect of effects) this.#scheduled.push(effect);
					render_effects.length = 0;
					effects.length = 0;
				}
			}
			current_batch = null;
			if (updates.length > 0) {
				var batch = Batch.ensure();
				for (const e of updates) if ((e.f & 1024) === 0) batch.schedule(e, MAYBE_DIRTY);
			}
			collected_effects = null;
			legacy_updates = null;
			if (this.merge_requests.size > 0) {
				const sorted = Array.from(this.merge_requests, merge_target).filter((batch) => batch !== this && batch.linked && !batch.is_fork).sort((a, b) => a.id - b.id);
				this.merge_requests.clear();
				if (sorted.length > 0) {
					this.#defer_effects(render_effects);
					this.#defer_effects(effects);
					/** @type {Batch} */
					var target = this;
					var i = sorted.length;
					while (i--) {
						var earlier = sorted[i];
						if (earlier === target) continue;
						earlier.#merge(target);
						target = earlier;
					}
					return target;
				}
			}
			if (this.#is_deferred()) {
				this.#defer_effects(render_effects);
				this.#defer_effects(effects);
				for (const e of this.#skipped_branches) reset_branch(e);
				if (updates.length > 0) return current_batch;
				return null;
			}
			const earlier_batch = this.#find_earlier_batch();
			if (earlier_batch) {
				this.#defer_effects(render_effects);
				this.#defer_effects(effects);
				earlier_batch.#merge(this);
				return earlier_batch;
			}
			this.#release_records(true);
			this.#run_callbacks(this.#commit_callbacks);
			var was_flushing_effects = is_flushing_effects;
			var previous_captured_writes = captured_writes;
			try {
				is_flushing_effects = true;
				var earlier_writes = flush_queued_effects(render_effects);
				if (custom_renderers_flag && before_effects !== null) before_effects();
				flush_queued_effects(effects, earlier_writes);
			} finally {
				is_flushing_effects = was_flushing_effects;
				captured_writes = previous_captured_writes;
			}
			this.#deferred?.resolve();
			var next_batch = current_batch;
			if (this.#pending.size === 0 && (this.#scheduled.length === 0 || next_batch !== null)) this.#unlink();
			if (next_batch !== null) {
				if (teardown_context !== null) {
					for (const [source, snapshot] of teardown_context.reverted_values) if (next_batch.previous.get(source)?.wv !== snapshot.wv) teardown_context.reverted_values.delete(source);
				}
			}
			return next_batch;
		}
		/**
		* Schedule the reactions that (transitively) depend on `sources` for re-validation in this batch.
		* They are marked MAYBE_DIRTY, which means that they are only re-run if the exact versions
		* of their dependencies differ from the ones they last saw (in this batch's view of the world)
		* @param {Iterable<Source>} sources
		*/
		#revalidate(sources) {}
		/**
		* Traverse the effect tree, executing effects or stashing
		* them for later execution as appropriate
		* @param {Effect} root
		* @param {Effect[]} effects
		* @param {Effect[]} render_effects
		*/
		#traverse(root, effects, render_effects) {
			root.f ^= CLEAN;
			var effect = root.first;
			while (effect !== null) {
				var flags = effect.f;
				var is_branch = (flags & 96) !== 0;
				if (!(is_branch && (flags & 1024) !== 0 || (flags & 139264) !== 0 || this.#skips(effect)) && effect.fn !== null) {
					if (is_branch) effect.f ^= CLEAN;
					else if ((flags & 4) !== 0) effects.push(effect);
					else if (is_dirty(effect)) update_effect(effect);
					var child = effect.first;
					if (child !== null) {
						effect = child;
						continue;
					}
				}
				while (effect !== null) {
					var next = effect.next;
					if (next !== null) {
						effect = next;
						break;
					}
					effect = effect.parent;
				}
			}
		}
		#find_earlier_batch() {
			for (var batch = this.prev; batch !== null; batch = batch.prev) if (!batch.is_fork && this.#intersects(batch)) return batch;
			return null;
		}
		/** @param {Batch} batch */
		#intersects(batch) {
			for (const source of this.current.keys()) if (batch.current.has(source)) return true;
			return false;
		}
		/**
		* Take over the writes of a later batch that depends on this one, because it finished first
		* or aborted one of this batch's runs.
		* Values it produced (async results, deriveds) remain valid; block effects select their
		* branches again for this batch, if needed (their selections are keyed by batch)
		* @param {Batch} batch
		*/
		#merge(batch) {
			for (const target of batch.merge_requests) this.merge_requests.add(target);
			batch.merge_requests.clear();
			for (const [source, entry] of batch.current) {
				if (!this.previous.has(source)) {
					const previous = batch.previous.get(source);
					if (previous) this.previous.set(source, previous);
				}
				this.current.set(source, entry);
			}
			for (const [effect, deferred] of batch.async_deriveds) {
				const d = this.async_deriveds.get(effect);
				if (d && d !== deferred) deferred.promise.then(d.resolve, d.reject);
				this.async_deriveds.set(effect, deferred);
			}
			for (const [reaction, record] of batch.records ?? []) if ((reaction.f & 16) === 0) {
				var replaced = this.records?.get(reaction);
				(this.records ??= /* @__PURE__ */ new Map()).set(reaction, record);
				batch.records?.delete(reaction);
				abort_record(reaction, replaced);
			}
			batch.async_deriveds.clear();
			if (batch.#pending.size > 0) {
				for (const [effect, count] of batch.#pending) this.#pending.set(effect, (this.#pending.get(effect) ?? 0) + count);
				batch.#pending.clear();
			}
			if (batch.#decremented.length > 0) {
				for (const effect of batch.#decremented) this.#decremented.push(effect);
				batch.#decremented.length = 0;
			}
			if (batch.#unprocessed.size > 0) {
				for (const [effect, status] of batch.#unprocessed) this.#add_dirty_effect(effect, status);
				batch.#unprocessed.clear();
			}
			const discard = () => batch.discard();
			this.oncommit(discard);
			this.ondiscard(discard);
			batch.merged = this;
			batch.#unlink();
		}
		/**
		* Note that `effect` needs to be (re-)validated, without downgrading a DIRTY effect to MAYBE_DIRTY
		* @param {Effect} effect
		* @param {number} status DIRTY or MAYBE_DIRTY
		*/
		#add_dirty_effect(effect, status) {
			if (status === 2048 || this.#unprocessed.get(effect) !== 2048) this.#unprocessed.set(effect, status);
		}
		/**
		* @param {Effect[]} effects
		*/
		#defer_effects(effects) {
			for (var i = 0; i < effects.length; i += 1) {
				var effect = effects[i];
				var status = effect.f & (DIRTY | MAYBE_DIRTY);
				if (status !== 0) {
					this.#add_dirty_effect(effect, effect.dv === null ? MAYBE_DIRTY : status);
					set_signal_status(effect, CLEAN);
				}
			}
		}
		/**
		* Associate a change to a given source with the current
		* batch, noting its previous and current values (and versions).
		* The source itself is only updated if this is its latest value, i.e. unless this
		* is a fork (whose writes only exist in its own view of the world) or a later batch
		* already wrote to it (e.g. because an async expression resolved in an earlier batch).
		* @param {Value} source
		* @param {any} value
		* @param {boolean} same whether the value equals the real one (it can, if this batch sees another one, see
		* `internal_set`) — in which case the source isn't updated, and the value gets the same version
		* @param {boolean} [error] whether the value is an error (thrown when read, see `runtime.js#get`)
		* @param {Effect[] | null} [updated_during_traversal]
		*/
		capture(source, value, same, error = false, updated_during_traversal = null) {
			var previous = this.previous.get(source);
			var later = later_writer(this, source);
			if (previous === void 0) {
				previous = later?.previous.get(source);
				if (previous === void 0 && (source.v !== UNINITIALIZED || (source.f & 4194306) === 0)) previous = {
					v: source.v,
					wv: source.wv,
					e: (source.f & ERROR_VALUE) !== 0,
					assigned: (source.f & ASSIGNED) !== 0
				};
				if (previous !== void 0) this.previous.set(source, previous);
			}
			if (is_destroying_effect) teardown_write(source);
			else if (previous !== void 0) {
				teardown_context?.reverted_values.set(source, previous);
				teardown_context?.derived_cache.clear();
			}
			/** @type {BatchValue} */
			var entry = {
				v: value,
				wv: same ? source.wv : increment_write_version(),
				e: error,
				assigned: (source.f & 2) !== 0,
				async: (source.f & ASYNC) !== 0
			};
			this.current.set(source, entry);
			if (is_flushing_effects) (captured_writes ??= /* @__PURE__ */ new Set()).add(source);
			batch_values?.set(source, entry);
			if (same) invalidate_derived_checks();
			view_cache?.delete(source);
			if (!this.is_fork && later !== null) later.previous.set(source, entry);
			if (!this.is_fork && !same && later === null) apply(source, entry);
			if (!same) {
				seen = null;
				count_deps = 0;
				this.mark(source, DIRTY, updated_during_traversal);
				seen = null;
				if (eager_effects_used && eager_effects.size > 0 && eager_effects_deferred === 0) flush_eager_effects();
			}
		}
		deactivate() {
			current_batch = processing_batch = batch_values = view_cache = view_batch = null;
		}
		flush() {
			var context = push_teardown_context(this.previous);
			try {
				this.#process();
				if (rebases.size > 0) for (const batch of rebases) {
					rebases.delete(batch);
					if (batch.linked && !batch.#decrement_queued) batch.#process();
				}
			} finally {
				flush_count = 0;
				last_scheduled_effect = null;
				collected_effects = null;
				legacy_updates = null;
				teardown_context = context.parent;
				this.deactivate();
			}
		}
		discard() {
			this.#run_callbacks(this.#discard_callbacks);
			for (const deferred of this.async_deriveds.values()) deferred.reject(OBSOLETE);
			this.#unlink();
			this.#deferred?.resolve();
		}
		#commit() {}
		/**
		* Make this batch's writes the real world, part of every other batch's view (see `#commit`).
		* If it has pending work it stays linked, coming first from now on (see `#move_to_front`)
		*/
		commit_writes() {}
		/**
		* @param {Effect} effect
		*/
		increment(effect) {}
		/**
		* @param {Effect} effect
		*/
		decrement(effect) {}
		/** @param {(batch: Batch) => void} fn */
		oncommit(fn) {
			this.#commit_callbacks.set(fn, eager_block_writes?.size ? eager_block_writes : null);
		}
		/** @param {(batch: Batch) => void} fn */
		ondiscard(fn) {
			this.#discard_callbacks.set(fn, eager_block_writes?.size ? eager_block_writes : null);
		}
		/**
		* Runs the commit/discard callbacks.
		* A callback that was added while block effects re-ran eagerly detaches the branches that such a run
		* deselected (see `flush_queued_effects`). The teardowns it causes see the writes that applied in the
		* run's view, like they would have during the run: of the values that the current teardown context
		* reverts, the writes of the effects that ran before the one whose writes caused the run are restored.
		* Callbacks run untracked, because a batch can commit while an effect runs (e.g. one that calls `flushSync`)
		* @param {Map<(batch: Batch) => void, Map<Value, BatchValue> | null>} callbacks
		*/
		#run_callbacks(callbacks) {
			untrack(() => {
				for (const [fn, writes] of callbacks) {
					if (writes === null) {
						fn(this);
						continue;
					}
					var context = push_teardown_context();
					for (const [source, write] of writes) if (context.reverted_values.has(source)) context.reverted_values.set(source, write);
					try {
						fn(this);
					} finally {
						teardown_context = context.parent;
					}
				}
			});
			callbacks.clear();
		}
		settled() {
			return (this.#deferred ??= deferred()).promise;
		}
		static ensure() {
			if (current_batch === null) {
				const batch = current_batch = new Batch();
				if (processing_batch === null && !is_flushing_sync) queue_micro_task(() => {
					if (!batch.started) batch.flush();
				});
			}
			return current_batch;
		}
		/**
		* Make this the current batch, and its view of the world the active one
		*/
		activate() {
			current_batch = this;
			view_batch = this;
			if (last_processed !== this.id) last_processed = null;
			batch_values = view_cache = null;
		}
		/**
		* The record of `reaction` in this batch's view of the world, i.e. that of this batch
		* or of the (earlier) batches whose changes it includes, if any
		* @param {Reaction} reaction
		* @returns {BatchRecord | undefined}
		*/
		get_record(reaction) {
			var record = this.records?.get(reaction);
			var i = this.folded.length;
			while (record === void 0 && i--) record = this.folded[i].records?.get(reaction);
			return record;
		}
		/**
		* @param {Value} signal
		* @param {number} status should be DIRTY or MAYBE_DIRTY
		* @param {Effect[] | null} [updated_during_traversal]
		* @returns {void}
		*/
		mark(signal, status, updated_during_traversal = null) {
			var reactions = signal.reactions;
			if (reactions === null) return;
			var runes = is_runes();
			var length = reactions.length;
			count_deps += length;
			if (count_deps > 1e5 && seen === null) seen = /* @__PURE__ */ new Set();
			if (seen !== null) {
				if (seen.has(signal)) return;
				seen.add(signal);
			}
			for (var i = 0; i < length; i++) {
				var reaction = reactions[i];
				var flags = reaction.f;
				if (!runes && reaction === active_effect) continue;
				var not_dirty = (flags & DIRTY) === 0;
				if (eager_effects_used && (flags & 131072) !== 0) {
					if (!this.is_fork) {
						if (not_dirty) set_signal_status(reaction, status);
						eager_effects.add(reaction);
					}
				} else if ((flags & 2) !== 0) {
					if (not_dirty) set_signal_status(reaction, status);
					var derived = reaction;
					view_cache?.delete(derived);
					this.mark(derived, MAYBE_DIRTY, updated_during_traversal);
				} else if (not_dirty) {
					var effect = reaction;
					if ((flags & 16) !== 0 && eager_block_effects !== null) {
						set_signal_status(effect, status);
						eager_block_effects.add(effect);
					}
					if (updated_during_traversal !== null) {
						set_signal_status(effect, status);
						updated_during_traversal.push(effect);
					} else this.schedule(effect, status);
				}
			}
		}
		/**
		* Schedule `effect` to be (re-)validated when this batch is processed. Its status only applies right
		* away if this is the batch that the current flush processes (next), or if a reaction is running (which
		* may have read what changed). Otherwise, whether an effect is dirty depends on this batch's view of the
		* world, so other batches (which may be processed first) mustn't see it: it is kept with this batch until
		* it is processed, and then checked against the exact versions of its dependencies (i.e. MAYBE_DIRTY)
		* @param {Effect} effect
		* @param {number} status DIRTY or MAYBE_DIRTY
		*/
		schedule(effect, status) {
			last_scheduled_effect = effect;
			if (view_batch !== null && view_batch !== this && effect !== active_reaction) {
				this.#add_dirty_effect(effect, (effect.f & 2097152) !== 0 ? status : MAYBE_DIRTY);
				return;
			}
			if (processing_batch !== this && active_reaction === null) {
				if (this.prev !== null || this.next !== null || this.is_fork) {
					this.#add_dirty_effect(effect, MAYBE_DIRTY);
					return;
				}
				status = MAYBE_DIRTY;
			}
			this.#add(effect, status);
		}
		/**
		* @param {Effect} effect
		* @param {number} status
		*/
		#add(effect, status) {
			if ((effect.f & 2048) === 0) set_signal_status(effect, status);
			this.#scheduled.push(effect);
		}
		/** @param {boolean} commit whether the effects' runs become global state */
		#release_records(commit = false) {
			var records = this.records;
			if (records === null) return;
			this.records = null;
			for (const [reaction, record] of records) {
				if ((reaction.f & 16386) === 0) {
					var replaced = (reaction.f & 4194304) !== 0 && is_outdated(record) && !is_outdated(reaction);
					if (commit && !replaced) {
						promote_record(reaction, record);
						if ((reaction.f & 4194304) !== 0) {
							for (let b = first_batch; b !== null; b = b.next) if (b !== this && !b.records?.has(reaction)) b.async_deriveds.get(reaction)?.reject(OBSOLETE);
						}
					}
					prune_edges(reaction);
				}
				abort_record(reaction, record);
			}
		}
		/**
		* A batch that committed while work inside a pending boundary was in flight stays linked, so that the results
		* arrive in it. Its writes are the real world now, part of every other batch's view, so it comes first from now
		* on: This ensures logic about who sees what values in intersects/merge/etc work correctly.
		*/
		#move_to_front() {}
		#unlink() {
			if (!this.linked) return;
			var prev = this.prev;
			var next = this.next;
			if (prev === null) first_batch = next;
			else prev.next = next;
			if (next === null) last_batch = prev;
			else next.prev = prev;
			this.linked = false;
			this.#release_records();
		}
	};
	before_effects = null;
	is_flushing_effects = false;
	captured_writes = null;
	eager_block_effects = null;
	eager_block_writes = null;
}));
var init_tracing = __esmMin((() => {
	init_clone();
	init_constants();
	init_effects();
	init_batch();
	init_deriveds();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/sources.js
/**
* @template V
* @param {V} v
* @param {Error | null} [stack]
* @returns {Source<V>}
*/
function source(v, stack) {
	return {
		f: 0,
		v,
		reactions: null,
		equals,
		rv: 0,
		wv: 0
	};
}
/**
* @template V
* @param {V} v
* @param {Error | null} [stack]
*/
/*#__NO_SIDE_EFFECTS__*/
function state$1(v, stack) {
	const s = source(v, stack);
	push_reaction_value(s);
	return s;
}
/**
* @template V
* @param {V} initial_value
* @param {boolean} [immutable]
* @returns {Source<V>}
*/
/*#__NO_SIDE_EFFECTS__*/
function mutable_source(initial_value, immutable = false, trackable = true) {
	const s = source(initial_value);
	if (!immutable) s.equals = safe_equals;
	if (legacy_mode_flag && trackable && component_context !== null && component_context.l !== null) (component_context.l.s ??= []).push(s);
	return s;
}
/**
* Throws if `source` cannot be written to in the current reaction. Called by `set`, and by
* objects like `SvelteMap` that must check before changing data of their own — those then
* write the rest of their sources with `unchecked_set`, so that they either change
* entirely or not at all
* @param {Value} source
*/
function check_mutation(source) {
	if (active_reaction !== null && (!untracking || (active_reaction.f & 131072) !== 0) && is_runes() && (active_reaction.f & 4325394) !== 0 && (current_sources === null || !current_sources.has(source))) state_unsafe_mutation();
}
/**
* @template V
* @param {Value<V>} source
* @param {V} value
* @param {boolean} [should_proxy]
* @returns {V}
*/
function set(source, value, should_proxy = false) {
	check_mutation(source);
	return unchecked_set(source, value, should_proxy);
}
/**
* Like `set`, but without `check_mutation`. Only use this after checking a source that
* belongs to the same object (such as its version)
* TOOD 6.0 many calls to `unchecked_set` could be `internal_set`, once we
* get rid of `legacy_updates`
* @template V
* @param {Value<V>} source
* @param {V} value
* @param {boolean} [should_proxy]
* @returns {V}
*/
function unchecked_set(source, value, should_proxy = false) {
	return internal_set(source, should_proxy ? proxy(value) : value, legacy_updates);
}
/**
* Equivalent to `set(source, value)` for a number/bigint (used by `update`, `update_pre` and `increment`).
* It exists so those functions don't reference `set` → `unchecked_set` → `proxy`, which would
* otherwise keep all of `proxy.js` in bundles that only increment/decrement state.
* Skipping `tag_proxy` is fine: it is a no-op for primitives
* @template {number | bigint} V
* @param {Value<V>} source
* @param {V} value
* @returns {V}
*/
function set_number(source, value) {
	check_mutation(source);
	return internal_set(source, value, legacy_updates);
}
/**
* @template V
* @param {Value<V>} source
* @param {V} value
* @param {Effect[] | null} [updated_during_traversal]
* @returns {V}
*/
function internal_set(source, value, updated_during_traversal = null) {
	var same = source.equals(value) && (source.f & 8388608) === 0;
	var entry = batch_values?.get(source);
	if (!same || entry !== void 0 && (entry.e || !source.equals.call(entry, value))) {
		var batch = Batch.ensure();
		if ((source.f & 67110914) === 2050) execute_derived(source);
		batch.capture(source, value, same, false, updated_during_traversal);
		if (is_runes() && active_effect !== null && (active_effect.f & 1024) !== 0 && (active_effect.f & 96) === 0) {
			if (untracked_writes === null) set_untracked_writes([source]);
			else untracked_writes.push(source);
		}
	} else if (is_destroying_effect) teardown_write(source);
	return value;
}
function flush_eager_effects() {
	in_real_world(run_eager_effects);
}
function run_eager_effects() {
	for (const effect of eager_effects) {
		if ((effect.f & 1024) !== 0) set_signal_status(effect, MAYBE_DIRTY);
		let dirty;
		try {
			dirty = is_dirty(effect);
		} catch {
			dirty = true;
		}
		if (dirty) update_effect(effect);
	}
	eager_effects.clear();
}
/**
* @template {number | bigint} T
* @param {Source<T>} source
* @param {1 | -1} [d]
* @returns {T}
*/
function update(source, d = 1) {
	var value = get(source);
	var result = d === 1 ? value++ : value--;
	set_number(source, value);
	return result;
}
/**
* Like `increment`, but without `check_mutation` — see `unchecked_set`
* @param {Source<number>} source
*/
function unchecked_increment(source) {
	unchecked_set(source, source.v + 1);
}
var eager_effects, eager_effects_deferred;
var init_sources = __esmMin((() => {
	init_esm_env();
	init_runtime();
	init_constants();
	init_errors();
	init_flags();
	init_tracing();
	init_dev();
	init_context();
	init_batch();
	init_proxy();
	init_deriveds();
	init_status();
	eager_effects = /* @__PURE__ */ new Set();
	eager_effects_deferred = 0;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/proxy.js
/**
* The value of a source in the active batch (which inside a fork differs from `source.v`)
* @template T
* @param {Source<T>} source
* @returns {T}
*/
function batch_value(source) {
	return (batch_values?.get(source) ?? source).v;
}
/**
* What `get(source)` returns, without tracking it: a teardown sees the value from before the flush
* @template T
* @param {Source<T>} source
* @returns {T}
*/
function observed_value(source) {
	return ((is_destroying_effect && source.wv <= teardown_version ? teardown_context?.reverted_values.get(source) : void 0) ?? batch_values?.get(source) ?? source).v;
}
/**
* @template T
* @param {T} value
* @returns {T}
*/
function proxy(value) {
	if (typeof value !== "object" || value === null || STATE_SYMBOL in value || COMPONENT_SYMBOL in value) return value;
	const prototype = get_prototype_of(value);
	if (prototype !== object_prototype && prototype !== array_prototype) return value;
	/** @type {Map<any, Source<any>>} */
	var sources = /* @__PURE__ */ new Map();
	var is_proxied_array = is_array(value);
	var version = /* @__PURE__ */ state$1(0);
	var stack = null;
	var parent_version = update_version;
	/**
	* Executes the proxy in the context of the reaction it was originally created in, if any
	* @template T
	* @param {() => T} fn
	*/
	var with_parent = (fn) => {
		if (update_version === parent_version) return fn();
		var reaction = active_reaction;
		var version = update_version;
		set_active_reaction(null);
		set_update_version(parent_version);
		var result = fn();
		set_active_reaction(reaction);
		set_update_version(version);
		return result;
	};
	if (is_proxied_array) sources.set("length", /* @__PURE__ */ state$1(
		/** @type {any[]} */
		value.length,
		stack
	));
	/**
	* Preserve an untouched property's value before mutating it, even if it cannot be proxied.
	* @param {string | symbol} prop
	* @param {PropertyDescriptor | undefined} descriptor
	*/
	var initial_source = (prop, descriptor) => with_parent(() => {
		var value = descriptor?.writable ? descriptor.value : UNINITIALIZED;
		var s = /* @__PURE__ */ state$1(value, stack);
		try {
			s.v = proxy(value);
		} catch {}
		return s;
	});
	return new Proxy(value, {
		defineProperty(_, prop, descriptor) {
			if (!("value" in descriptor) || descriptor.configurable === false || descriptor.enumerable === false || descriptor.writable === false) state_descriptors_fixed();
			check_mutation(version);
			var s = sources.get(prop);
			if (s === void 0) with_parent(() => {
				var s = /* @__PURE__ */ state$1(descriptor.value, stack);
				sources.set(prop, s);
				return s;
			});
			else unchecked_set(s, descriptor.value, true);
			return true;
		},
		deleteProperty(target, prop) {
			check_mutation(version);
			var s = sources.get(prop);
			if (s === void 0 && prop in target) {
				s = initial_source(prop, get_descriptor(target, prop));
				sources.set(prop, s);
			}
			if (s !== void 0) {
				unchecked_set(s, UNINITIALIZED);
				unchecked_increment(version);
			}
			return true;
		},
		get(target, prop, receiver) {
			if (prop === STATE_SYMBOL) return value;
			var s = sources.get(prop);
			var exists = prop in target;
			if (s === void 0 && (!exists || get_descriptor(target, prop)?.writable)) {
				s = with_parent(() => {
					return /* @__PURE__ */ state$1(proxy(exists ? target[prop] : UNINITIALIZED), stack);
				});
				sources.set(prop, s);
			}
			if (s !== void 0) {
				var v = get(s);
				return v === UNINITIALIZED ? void 0 : v;
			}
			return Reflect.get(target, prop, receiver);
		},
		getOwnPropertyDescriptor(target, prop) {
			this.has?.(target, prop);
			var descriptor = Reflect.getOwnPropertyDescriptor(target, prop);
			var s = sources.get(prop);
			if (s !== void 0) {
				var value = get(s);
				if (value === UNINITIALIZED) return;
				if (descriptor && "value" in descriptor) descriptor.value = value;
				else return {
					enumerable: true,
					configurable: true,
					value,
					writable: true
				};
			}
			return descriptor;
		},
		has(target, prop) {
			if (prop === STATE_SYMBOL) return true;
			var s = sources.get(prop);
			var has = s === void 0 && Reflect.has(target, prop);
			if (s !== void 0 || (active_effect !== null || active_reaction !== null) && (!has || get_descriptor(target, prop)?.writable)) {
				if (s === void 0) {
					s = with_parent(() => {
						return /* @__PURE__ */ state$1(has ? proxy(target[prop]) : UNINITIALIZED, stack);
					});
					sources.set(prop, s);
				}
				return get(s) !== UNINITIALIZED;
			}
			return has;
		},
		set(target, prop, value, receiver) {
			check_mutation(version);
			var s = sources.get(prop);
			var has = prop in target;
			if (is_proxied_array && prop === "length") for (var i = value; i < batch_value(s); i += 1) {
				var other_s = sources.get(i + "");
				if (other_s === void 0 && i in target) {
					other_s = initial_source(i + "", get_descriptor(target, i));
					sources.set(i + "", other_s);
				}
				if (other_s !== void 0) unchecked_set(other_s, UNINITIALIZED);
			}
			var descriptor = get_descriptor(target, prop);
			if (s === void 0) {
				if (!has || descriptor?.writable) {
					s = initial_source(prop, descriptor);
					unchecked_set(s, proxy(value));
					sources.set(prop, s);
				}
			} else {
				has = batch_value(s) !== UNINITIALIZED;
				var p = with_parent(() => proxy(value));
				unchecked_set(s, p);
			}
			if (descriptor?.set) descriptor.set.call(receiver, value);
			if (!has) {
				if (is_proxied_array && typeof prop === "string") {
					var ls = sources.get("length");
					var n = Number(prop);
					if (Number.isInteger(n) && n >= batch_value(ls)) unchecked_set(ls, n + 1);
				}
				unchecked_increment(version);
			}
			return true;
		},
		ownKeys(target) {
			get(version);
			var own_keys = Reflect.ownKeys(target).filter((key) => {
				var source = sources.get(key);
				return source === void 0 || observed_value(source) !== UNINITIALIZED;
			});
			for (var [key, source] of sources) if (observed_value(source) !== UNINITIALIZED && !(key in target)) own_keys.push(key);
			return own_keys;
		},
		setPrototypeOf() {
			state_prototype_fixed();
		}
	});
}
var init_proxy = __esmMin((() => {
	init_esm_env();
	init_runtime();
	init_utils$2();
	init_sources();
	init_constants();
	init_constants$1();
	init_errors();
	init_tracing();
	init_dev();
	init_batch();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/equality.js
var init_equality = __esmMin((() => {
	init_proxy();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/operations.js
/**
* Creates a text node with the given content. To mark a position, use `create_anchor` instead,
* and to create an empty text node while hydrating, use `create_hydration_text`
* @param {string} value
* @returns {Text}
*/
function create_text(value) {
	if (current_renderer) return current_renderer.createText(value);
	return document.createTextNode(value);
}
/**
* Creates the text node of an `{expression}` that was empty during SSR, so there was no text
* node to hydrate. Only use this while hydrating: elsewhere, an empty text node is an anchor,
* which should be created with `create_anchor`
* @returns {Text}
*/
function create_hydration_text() {
	if (current_renderer) return current_renderer.createText("");
	return document.createTextNode("");
}
/**
* Creates a node that only marks a position. In the DOM this is an empty text node; with a
* custom renderer it's an empty comment, so that renderers can treat every comment as
* plumbing and every text node as content
* @returns {Text}
*/
function create_anchor() {
	if (current_renderer) return current_renderer.createComment("");
	return document.createTextNode("");
}
/**
* @template {Node} N
* @param {N} node
*/
/*@__NO_SIDE_EFFECTS__*/
function get_first_child(node) {
	if (current_renderer) return current_renderer.getFirstChild(node);
	return first_child_getter.call(node);
}
/**
* @template {Node} N
* @param {N} node
*/
/*@__NO_SIDE_EFFECTS__*/
function get_next_sibling(node) {
	if (current_renderer) return current_renderer.getNextSibling(node);
	return next_sibling_getter.call(node);
}
/**
* Don't mark this as side-effect-free, hydration needs to walk all nodes
* @template {Node} N
* @param {N} node
* @param {boolean} is_text
* @returns {TemplateNode | null}
*/
function child(node, is_text) {
	if (!hydrating) return /* @__PURE__ */ get_first_child(node);
	var child = /* @__PURE__ */ get_first_child(hydrate_node);
	if (child === null) child = append_child(hydrate_node, create_hydration_text());
	else if (is_text && node_type(child) !== 3) {
		var text = create_hydration_text();
		insert_before(child, text);
		set_hydrate_node(text);
		return text;
	}
	if (is_text) merge_text_nodes(child);
	set_hydrate_node(child);
	return child;
}
/**
* Don't mark this as side-effect-free, hydration needs to walk all nodes
* @param {TemplateNode} node
* @param {boolean} [is_text]
* @returns {TemplateNode | null}
*/
function first_child(node, is_text = false) {
	if (!hydrating) {
		var first = /* @__PURE__ */ get_first_child(node);
		if (is_comment(first) && get_node_value(first) === "") return /* @__PURE__ */ get_next_sibling(first);
		return first;
	}
	if (is_text) {
		if (node_type(hydrate_node) !== 3) {
			var text = create_hydration_text();
			if (hydrate_node) insert_before(hydrate_node, text);
			set_hydrate_node(text);
			return text;
		}
		merge_text_nodes(hydrate_node);
	}
	return hydrate_node;
}
/**
* `child`, for the very common case of an element with exactly one child. Resetting the
* hydration cursor is part of the same step, so the compiler doesn't have to emit a
* separate `reset` call for every `<p>{text}</p>` in an app.
* Don't mark this as side-effect-free, hydration needs to walk all nodes
* @param {TemplateNode} node
* @param {boolean} [is_text]
* @returns {TemplateNode | null}
*/
function only_child(node, is_text = false) {
	if (!hydrating) return /* @__PURE__ */ get_first_child(node);
	var first = child(node, is_text);
	reset(node);
	return first;
}
/**
* Don't mark this as side-effect-free, hydration needs to walk all nodes
* @param {TemplateNode} node
* @param {number} count
* @param {boolean} is_text
* @returns {TemplateNode | null}
*/
function sibling(node, count = 1, is_text = false) {
	let next_sibling = hydrating ? hydrate_node : node;
	var last_sibling;
	while (count--) {
		last_sibling = next_sibling;
		next_sibling = /* @__PURE__ */ get_next_sibling(next_sibling);
	}
	if (!hydrating) return next_sibling;
	if (is_text) {
		if (node_type(next_sibling) !== 3) {
			var text = create_hydration_text();
			if (next_sibling === null) {
				if (last_sibling) insert_after(last_sibling, text);
			} else insert_before(next_sibling, text);
			set_hydrate_node(text);
			return text;
		}
		merge_text_nodes(next_sibling);
	}
	set_hydrate_node(next_sibling);
	return next_sibling;
}
/**
* @template {Node} N
* @param {N} node
* @returns {void}
*/
function clear_text_content(node) {
	if (current_renderer) {
		var child = current_renderer.getFirstChild(node);
		while (child !== null) {
			var next = current_renderer.getNextSibling(child);
			current_renderer.remove(child);
			child = next;
		}
		return;
	}
	node.textContent = "";
}
/**
* Returns `true` if we're updating the current block, for example `condition` in
* an `{#if condition}` block just changed. In this case, the branch should be
* appended (or removed) at the same time as other updates within the
* current `<svelte:boundary>`
*/
function should_defer_append() {
	if (eager_block_writes === null) return false;
	return (active_effect.f & REACTION_RAN) !== 0;
}
/**
* Branching here is intentional and load-bearing for perf. `createElement(tag)`
* hits a fast path in Blink that `createElementNS(NAMESPACE_HTML, tag)` doesn't,
* and passing an explicit `undefined` as the trailing options arg measurably
* slows both APIs. Funnelling every case through a single `createElementNS(ns,
* tag, options)` call would be smaller but slower on the HTML path.
*
* @template {keyof HTMLElementTagNameMap | string} T
* @param {T} tag
* @param {string} [namespace]
* @param {string} [is]
* @returns {T extends keyof HTMLElementTagNameMap ? HTMLElementTagNameMap[T] : Element}
*/
function create_element(tag, namespace, is) {
	if (current_renderer) return current_renderer.createElement(tag);
	if (namespace == null || namespace === "http://www.w3.org/1999/xhtml") return is ? document.createElement(tag, { is }) : document.createElement(tag);
	return is ? document.createElementNS(namespace, tag, { is }) : document.createElementNS(namespace, tag);
}
function create_fragment() {
	if (current_renderer) return current_renderer.createFragment();
	return document.createDocumentFragment();
}
/**
* @param {string} data
* @returns
*/
function create_comment(data = "") {
	if (current_renderer) return current_renderer.createComment(data);
	return document.createComment(data);
}
/**
* @param {Element} element
* @param {string} key
* @param {string} value
* @returns
*/
function set_attribute$1(element, key, value = "") {
	if (current_renderer) {
		current_renderer.setAttribute(element, key, value);
		return;
	}
	if (key.startsWith("xlink:")) {
		element.setAttributeNS("http://www.w3.org/1999/xlink", key, value);
		return;
	}
	return element.setAttribute(key, value);
}
/**
* Browsers split text nodes larger than 65536 bytes when parsing.
* For hydration to succeed, we need to stitch them back together
* @param {Text} text
*/
function merge_text_nodes(text) {
	if (current_renderer) return;
	if (text.nodeValue.length < 65536) return;
	let next = text.nextSibling;
	while (next !== null && node_type(next) === 3) {
		next.remove();
		/** @type {string} */ text.nodeValue += next.nodeValue;
		next = text.nextSibling;
	}
}
/**
* @param {TemplateNode | null} node
* @returns {node is Comment}
*/
function is_comment(node) {
	if (current_renderer) return !!node && node_type(node) === 8;
	return node instanceof Comment;
}
/**
* @param {Node | null | undefined} node
*/
function node_type(node) {
	if (node == null) return void 0;
	if (current_renderer) {
		const type = current_renderer.getNodeType(node);
		return CUSTOM_RENDERER_NODE_TYPE_MAP[type];
	}
	return node.nodeType;
}
/**
* @param {Node} node
* @returns {string}
*/
function node_name(node) {
	if (current_renderer) return "";
	return node.nodeName;
}
/**
* @param {Node} node
* @returns {TemplateNode | null}
*/
function get_last_child(node) {
	if (current_renderer) return current_renderer.getLastChild(node);
	return node.lastChild;
}
/**
* @param {Node} node
* @returns {TemplateNode | null}
*/
function get_parent_node(node) {
	if (current_renderer) return current_renderer.getParent(node);
	return node.parentNode;
}
/**
* @param {Node} parent
* @param {Node} child
* @returns {Node}
*/
function append_child(parent, child) {
	if (current_renderer) {
		current_renderer.insert(parent, child, null);
		return child;
	}
	return parent.appendChild(child);
}
/**
* Insert `new_node` before `ref_node` (equivalent to `ref_node.before(new_node)`)
* @param {ChildNode} ref_node
* @param {Node} new_node
*/
function insert_before(ref_node, new_node) {
	if (current_renderer) {
		var parent = current_renderer.getParent(ref_node);
		current_renderer.insert(parent, new_node, ref_node);
		return;
	}
	ref_node.before(new_node);
}
/**
* Insert `new_node` after `ref_node` (equivalent to `ref_node.after(new_node)`)
* @param {ChildNode} ref_node
* @param {Node} new_node
*/
function insert_after(ref_node, new_node) {
	if (current_renderer) {
		var parent = current_renderer.getParent(ref_node);
		var next = current_renderer.getNextSibling(ref_node);
		current_renderer.insert(parent, new_node, next);
		return;
	}
	ref_node.after(new_node);
}
/**
* @param {ChildNode} node
*/
function remove_node(node) {
	if (current_renderer) {
		current_renderer.remove(node);
		return;
	}
	node.remove();
}
/**
* @param {Node} parent
* @param {ChildNode} child
* @returns {ChildNode}
*/
function remove_child(parent, child) {
	if (current_renderer) {
		current_renderer.remove(child);
		return child;
	}
	return parent.removeChild(child);
}
/**
* @param {Node} node
* @param {string} value
*/
function set_node_value(node, value) {
	if (current_renderer) {
		current_renderer.setText(node, value);
		return;
	}
	node.nodeValue = value;
}
/**
* @param {Node} node
* @returns {string | null}
*/
function get_node_value(node) {
	if (current_renderer) return current_renderer.getText(node);
	return node.nodeValue;
}
/**
* Passes a value the DOM keeps as a property (`value`, `checked`, etc.) to a custom renderer as-is,
* or removes the attribute when it is `null` or `undefined`, like any other attribute
* @param {Renderer<any>} renderer
* @param {Element} element
* @param {string} name
* @param {any} value
*/
function set_renderer_property(renderer, element, name, value) {
	if (value == null) renderer.removeAttribute(element, name);
	else renderer.setAttribute(element, name, value);
}
/**
* Sets the `value` property on an element. For custom renderers, uses `setAttribute`.
* @param {Element} element
* @param {any} value
*/
function set_element_value(element, value) {
	if (current_renderer) {
		set_renderer_property(current_renderer, element, "value", value);
		return;
	}
	element.value = value ?? "";
}
/**
* Sets the `checked` property on an element. For custom renderers, uses `setAttribute`.
* @param {Element} element
* @param {boolean} checked
*/
function set_element_checked(element, checked) {
	if (current_renderer) {
		set_renderer_property(current_renderer, element, "checked", checked);
		return;
	}
	element.checked = checked;
}
/**
* @param {Element} element
* @param {string} name
* @returns {string | null}
*/
function get_attribute(element, name) {
	if (current_renderer) return current_renderer.getAttribute(element, name);
	return element.getAttribute(name);
}
/**
* @param {Element} element
* @param {string} name
*/
function remove_attribute(element, name) {
	if (current_renderer) {
		current_renderer.removeAttribute(element, name);
		return;
	}
	element.removeAttribute(name);
}
/**
* @param {Element} element
* @param {string} name
* @returns {boolean}
*/
function has_attribute(element, name) {
	if (current_renderer) return current_renderer.hasAttribute(element, name);
	return element.hasAttribute(name);
}
/**
* @param {Node} node
* @param {boolean} deep
* @returns {Node}
*/
function import_node(node, deep) {
	if (current_renderer) custom_renderer_unsupported_operation("importNode");
	return document.importNode(node, deep);
}
/**
* @param {EventTarget} target
* @param {string} type
* @param {EventListenerOrEventListenerObject} handler
* @param {boolean | AddEventListenerOptions} [options]
*/
function add_event_listener(target, type, handler, options) {
	if (current_renderer) {
		current_renderer.addEventListener(target, type, handler, options);
		return;
	}
	target.addEventListener(type, handler, options);
}
/**
* @param {EventTarget} target
* @param {string} type
* @param {EventListenerOrEventListenerObject} handler
* @param {boolean | EventListenerOptions} [options]
*/
function remove_event_listener(target, type, handler, options) {
	if (current_renderer) {
		current_renderer.removeEventListener(target, type, handler, options);
		return;
	}
	target.removeEventListener(type, handler, options);
}
/**
* @param {HTMLElement} element
* @param {string} property
* @param {string} value
* @param {string} [priority]
*/
function style_set_property(element, property, value, priority) {
	element.style.setProperty(property, value, priority);
}
/**
* @param {HTMLElement} element
* @param {string} property
*/
function style_remove_property(element, property) {
	element.style.removeProperty(property);
}
/**
* @param {HTMLElement} element
* @param {string} value
*/
function set_css_text(element, value) {
	if (current_renderer) {
		current_renderer.setAttribute(element, "style", value);
		return;
	}
	element.style.cssText = value;
}
/**
* @param {Element} element
* @param {string} name
* @param {boolean} force
*/
function class_list_toggle(element, name, force) {
	element.classList.toggle(name, force);
}
var first_child_getter, next_sibling_getter;
var init_operations = __esmMin((() => {
	init_hydration();
	init_equality();
	init_utils$2();
	init_runtime();
	init_flags();
	init_constants();
	init_batch();
	init_constants$1();
	init_state();
	init_errors();
	first_child_getter = invalid_bundler_config;
	next_sibling_getter = invalid_bundler_config;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/error-handling.js
/**
* @param {unknown} error
*/
function handle_error(error) {
	var effect = active_effect;
	if (effect === null) return error;
	if ((effect.f & 32768) === 0 && (effect.f & 4) === 0) throw error;
	invoke_error_boundary(error, effect);
}
/**
* @param {unknown} error
* @param {Effect | null} effect
*/
function invoke_error_boundary(error, effect) {
	if (error === HYDRATION_ERROR) throw error;
	if (effect !== null && (effect.f & 16384) !== 0) return;
	while (effect !== null) {
		if ((effect.f & 128) !== 0 && (effect.f & 33570816) === 0) {
			if ((effect.f & 32768) === 0) throw error;
			try {
				/** @type {Boundary} */ effect.b.error(error);
				return;
			} catch (e) {
				error = e;
			}
		}
		effect = effect.parent;
	}
	throw error;
}
var init_error_handling = __esmMin((() => {
	init_esm_env();
	init_constants$1();
	init_operations();
	init_constants();
	init_utils$2();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/effects.js
/**
* @param {'$effect' | '$effect.pre' | '$inspect'} rune
*/
function validate_effect(rune) {
	if (active_effect === null) {
		if (active_reaction === null) effect_orphan(rune);
		effect_in_unowned_derived();
	}
	if (is_destroying_effect) effect_in_teardown(rune);
}
/**
* @param {Effect} effect
* @param {Effect} parent_effect
*/
function push_effect(effect, parent_effect) {
	var parent_last = parent_effect.last;
	if (parent_last === null) parent_effect.last = parent_effect.first = effect;
	else {
		parent_last.next = effect;
		effect.prev = parent_last;
		parent_effect.last = effect;
	}
}
/**
* @param {number} type
* @param {null | (() => void | (() => void))} fn
* @returns {Effect}
*/
function create_effect(type, fn) {
	var parent = active_effect;
	if (parent !== null && (parent.f & 8192) !== 0) type |= INERT;
	/** @type {Effect} */
	var effect = {
		ctx: component_context,
		deps: null,
		dv: null,
		edges: null,
		nodes: null,
		f: type | DIRTY | 512,
		first: null,
		fn,
		last: null,
		next: null,
		parent,
		b: parent && parent.b,
		prev: null,
		teardown: null,
		wv: 0,
		ac: null,
		r: current_renderer
	};
	/** @type {Effect | null} */
	var e = effect;
	if ((type & 4) !== 0) {
		if (collected_effects !== null) collected_effects.push(effect);
		else Batch.ensure().schedule(effect, DIRTY);
	} else if (fn !== null) {
		try {
			update_effect(effect);
		} catch (e) {
			destroy_effect(effect);
			throw e;
		}
		if (e.edges === null && e.teardown === null && e.nodes === null && e.first === e.last && (e.f & 524288) === 0) {
			e = e.first;
			if ((type & 16) !== 0 && (type & 65536) !== 0 && e !== null) e.f |= EFFECT_TRANSPARENT;
		}
	}
	if (e !== null) {
		e.parent = parent;
		if (parent !== null) push_effect(e, parent);
		if (active_reaction !== null && (active_reaction.f & 2) !== 0 && (type & 64) === 0) {
			var derived = active_reaction;
			(derived.effects ??= []).push(e);
		}
	}
	return effect;
}
/**
* Internal representation of `$effect.tracking()`
* @returns {boolean}
*/
function effect_tracking() {
	return active_reaction !== null && !untracking;
}
/**
* @param {() => void} fn
*/
function teardown(fn) {
	const effect = create_effect(8, null);
	set_signal_status(effect, CLEAN);
	effect.teardown = fn;
	return effect;
}
/**
* Internal representation of `$effect(...)`
* @param {() => void | (() => void)} fn
*/
function user_effect(fn) {
	validate_effect("$effect");
	var flags = active_effect.f;
	if (!active_reaction && (flags & 32) !== 0 && component_context !== null && !component_context.i) {
		var context = component_context;
		(context.e ??= []).push(fn);
	} else return create_user_effect(fn);
}
/**
* @param {() => void | (() => void)} fn
*/
function create_user_effect(fn) {
	return create_effect(4 | USER_EFFECT, fn);
}
/**
* Internal representation of `$effect.pre(...)`
* @param {() => void | (() => void)} fn
* @returns {Effect}
*/
function user_pre_effect(fn) {
	validate_effect("$effect.pre");
	return create_effect(8 | USER_EFFECT, fn);
}
/**
* An effect root whose children can transition out
* @param {() => void} fn
* @returns {(options?: { outro?: boolean }) => Promise<void>}
*/
function component_root(fn) {
	Batch.ensure();
	const effect = create_effect(64 | EFFECT_PRESERVED, fn);
	return (options = {}) => {
		return new Promise((fulfil) => {
			if (options.outro) pause_effect(effect, () => {
				destroy_effect(effect);
				fulfil(void 0);
			});
			else {
				destroy_effect(effect);
				fulfil(void 0);
			}
		});
	};
}
/**
* @param {() => void | (() => void)} fn
* @returns {Effect}
*/
function effect(fn) {
	return create_effect(4, fn);
}
/**
* @param {() => void | (() => void)} fn
* @returns {Effect}
*/
function render_effect(fn, flags = 0) {
	return create_effect(8 | flags, fn);
}
/**
* @param {(...expressions: any) => void | (() => void)} fn
* @param {Array<() => any>} sync
* @param {Array<() => Promise<any>>} async
* @param {Blocker[]} blockers
*/
function template_effect(fn, sync = [], async = [], blockers = []) {
	flatten$1(blockers, sync, async, (values) => {
		create_effect(8, () => {
			fn(...values.map(get));
		});
	});
}
/**
* @param {() => void | (() => void)} fn
* @param {number} flags
*/
function block(fn, flags = 0) {
	return create_effect(16 | flags, fn);
}
/**
* @param {(() => void)} fn
*/
function branch(fn) {
	return create_effect(32 | EFFECT_PRESERVED, fn);
}
/**
* @param {Effect} effect
*/
function execute_effect_teardown(effect) {
	var teardown = effect.teardown;
	if (teardown !== null) {
		const previously_destroying_effect = is_destroying_effect;
		const previous_teardown_version = teardown_version;
		const previous_teardown_context = teardown_context;
		const previous_reaction = active_reaction;
		set_is_destroying_effect(true);
		set_active_reaction(null);
		try {
			teardown.call(null);
		} catch (error) {
			invoke_error_boundary(error, effect.parent);
		} finally {
			set_is_destroying_effect(previously_destroying_effect, previous_teardown_version);
			set_teardown_context(previous_teardown_context);
			set_active_reaction(previous_reaction);
		}
	}
}
/**
* @param {Effect} signal
* @param {boolean} remove_dom
* @returns {void}
*/
function destroy_effect_children(signal, remove_dom = false) {
	var effect = signal.first;
	signal.first = signal.last = null;
	while (effect !== null) {
		abort_all(effect);
		var next = effect.next;
		if ((effect.f & 64) !== 0) effect.parent = null;
		else destroy_effect(effect, remove_dom);
		effect = next;
	}
}
/**
* @param {Effect} signal
* @returns {void}
*/
function destroy_block_effect_children(signal) {
	var effect = signal.first;
	while (effect !== null) {
		var next = effect.next;
		if ((effect.f & 32) === 0) destroy_effect(effect);
		effect = next;
	}
}
/**
* @param {Effect} effect
* @param {boolean} [remove_dom]
* @returns {void}
*/
function destroy_effect(effect, remove_dom = true) {
	var removed = false;
	var previous_renderer = custom_renderers_flag ? push_renderer(effect.r) : null;
	try {
		if ((remove_dom || (effect.f & 262144) !== 0) && effect.nodes !== null && effect.nodes.end !== null) {
			remove_effect_dom(effect.nodes.start, effect.nodes.end);
			removed = true;
		}
		effect.f |= DESTROYING;
		destroy_effect_children(effect, remove_dom && !removed);
		remove_reactions(effect);
		var transitions = effect.nodes && effect.nodes.t;
		if (transitions !== null) for (const transition of transitions) transition.stop();
		execute_effect_teardown(effect);
	} finally {
		if (custom_renderers_flag) pop_renderer(previous_renderer);
	}
	effect.f ^= DESTROYING;
	effect.f |= DESTROYED;
	var parent = effect.parent;
	if (parent !== null && parent.first !== null) unlink_effect(effect);
	effect.next = effect.prev = effect.teardown = effect.ctx = effect.deps = effect.dv = effect.edges = effect.fn = effect.nodes = effect.ac = effect.b = effect.r = null;
}
/**
*
* @param {TemplateNode | null} node
* @param {TemplateNode} end
*/
function remove_effect_dom(node, end) {
	while (node !== null) {
		/** @type {TemplateNode | null} */
		var next = node === end ? null : /* @__PURE__ */ get_next_sibling(node);
		remove_node(node);
		node = next;
	}
}
/**
* Detach an effect from the effect tree, freeing up memory and
* reducing the amount of work that happens on subsequent traversals
* @param {Effect} effect
*/
function unlink_effect(effect) {
	var parent = effect.parent;
	var prev = effect.prev;
	var next = effect.next;
	if (prev !== null) prev.next = next;
	if (next !== null) next.prev = prev;
	if (parent !== null) {
		if (parent.first === effect) parent.first = next;
		if (parent.last === effect) parent.last = prev;
	}
}
/**
* When a block effect is removed, we don't immediately destroy it or yank it
* out of the DOM, because it might have transitions. Instead, we 'pause' it.
* It stays around (in memory, and in the DOM) until outro transitions have
* completed, and if the state change is reversed then we _resume_ it.
* A paused effect does not update, and the DOM subtree becomes inert.
* @param {Effect} effect
* @param {() => void} [callback]
* @param {boolean} [destroy]
*/
function pause_effect(effect, callback, destroy = true) {
	/** @type {TransitionManager[]} */
	var transitions = [];
	effect.f |= 256;
	pause_children(effect, transitions, true);
	var fn = () => {
		if (destroy) destroy_effect(effect);
		if (callback) callback();
	};
	var remaining = transitions.length;
	if (remaining > 0) {
		var context = teardown_context;
		var check = () => {
			if (!--remaining) {
				var previous_context = teardown_context;
				try {
					if (context) {
						context.derived_cache.clear();
						set_teardown_context(context);
					}
					fn();
				} finally {
					if (context) set_teardown_context(previous_context);
				}
			}
		};
		for (var transition of transitions) transition.out(check);
	} else fn();
}
/**
* @param {Effect} effect
* @param {TransitionManager[]} transitions
* @param {boolean} local
*/
function pause_children(effect, transitions, local) {
	if ((effect.f & 8192) !== 0) return;
	effect.f ^= INERT;
	var t = effect.nodes && effect.nodes.t;
	if (t !== null) {
		for (const transition of t) if (transition.is_global || local) transitions.push(transition);
	}
	var child = effect.first;
	while (child !== null) {
		var sibling = child.next;
		if ((child.f & 64) === 0) {
			var transparent = (child.f & 65536) !== 0 || (child.f & 32) !== 0 && (effect.f & 16) !== 0;
			pause_children(child, transitions, transparent ? local : false);
		}
		child = sibling;
	}
}
/**
* The opposite of `pause_effect`. We call this if (for example)
* `x` becomes falsy then truthy: `{#if x}...{/if}`
* @param {Effect} effect
*/
function resume_effect(effect) {
	effect.f &= -257;
	resume_children(effect, true);
}
/**
* @param {Effect} effect
* @param {boolean} local
*/
function resume_children(effect, local) {
	if ((effect.f & 256) !== 0) return;
	if ((effect.f & 8192) === 0) return;
	effect.f ^= INERT;
	if ((effect.f & 1024) === 0 || false) Batch.ensure().schedule(effect, MAYBE_DIRTY);
	var child = effect.first;
	while (child !== null) {
		var sibling = child.next;
		var transparent = (child.f & 65536) !== 0 || (child.f & 32) !== 0;
		resume_children(child, transparent ? local : false);
		child = sibling;
	}
	var t = effect.nodes && effect.nodes.t;
	if (t !== null) {
		for (const transition of t) if (transition.is_global || local) transition.in();
	}
}
/**
* @param {Effect} effect
* @param {DocumentFragment} fragment
*/
function move_effect(effect, fragment) {
	if (!effect.nodes) return;
	var previous_renderer = custom_renderers_flag ? push_renderer(effect.r) : null;
	try {
		/** @type {TemplateNode | null} */
		var node = effect.nodes.start;
		var end = effect.nodes.end;
		while (node !== null) {
			/** @type {TemplateNode | null} */
			var next = node === end ? null : /* @__PURE__ */ get_next_sibling(node);
			append_child(fragment, node);
			node = next;
		}
	} finally {
		if (custom_renderers_flag) pop_renderer(previous_renderer);
	}
}
var eager_effects_used;
var init_effects = __esmMin((() => {
	init_runtime();
	init_constants();
	init_error_handling();
	init_errors();
	init_esm_env();
	init_utils$2();
	init_operations();
	init_context();
	init_batch();
	init_async$1();
	init_status();
	init_state();
	init_flags();
	eager_effects_used = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/legacy.js
var captured_signals;
var init_legacy$2 = __esmMin((() => {
	init_sources();
	init_runtime();
	captured_signals = null;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/misc.js
/**
* The child of a textarea actually corresponds to the defaultValue property, so we need
* to remove it upon hydration to avoid a bug when someone resets the form value.
* @param {HTMLTextAreaElement} dom
* @returns {void}
*/
function remove_textarea_child(dom) {
	if (hydrating && /* @__PURE__ */ get_first_child(dom) !== null) clear_text_content(dom);
}
function add_form_reset_listener() {
	if (!listening_to_form_reset) {
		listening_to_form_reset = true;
		add_event_listener(document, "reset", (evt) => {
			Promise.resolve().then(() => {
				if (!evt.defaultPrevented) for (const e of evt.target.elements)
 /** @type {any} */ e[FORM_RESET_HANDLER]?.();
			});
		}, { capture: true });
	}
}
var listening_to_form_reset;
var init_misc$1 = __esmMin((() => {
	init_hydration();
	init_operations();
	init_task();
	init_constants();
	listening_to_form_reset = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/shared.js
/**
* @template T
* @param {() => T} fn
*/
function without_reactive_context(fn) {
	var previous_reaction = active_reaction;
	var previous_effect = active_effect;
	set_active_reaction(null);
	set_active_effect(null);
	try {
		return fn();
	} finally {
		set_active_reaction(previous_reaction);
		set_active_effect(previous_effect);
	}
}
var init_shared$1 = __esmMin((() => {
	init_effects();
	init_runtime();
	init_constants();
	init_misc$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/runtime.js
/**
* @param {boolean} value
* @param {number} [version]
*/
function set_is_destroying_effect(value, version = write_version) {
	is_destroying_effect = value;
	teardown_version = version;
}
/** @param {null | Reaction} reaction */
function set_active_reaction(reaction) {
	active_reaction = reaction;
}
/** @param {null | Effect} effect */
function set_active_effect(effect) {
	active_effect = effect;
}
/** @param {Value} value */
function push_reaction_value(value) {
	if (active_reaction !== null && ((active_reaction.f & 2097152) !== 0 || (active_reaction.f & 2) !== 0)) (current_sources ??= /* @__PURE__ */ new Set()).add(value);
}
/** @param {null | Value[]} value */
function set_untracked_writes(value) {
	untracked_writes = value;
}
/** @param {number} value */
function set_update_version(value) {
	update_version = value;
}
function invalidate_derived_checks() {
	if (checked_deps !== 0) {
		derived_checks?.clear();
		derived_checks_version++;
	}
}
/** End an outermost derived read (see `get`) */
function end_derived_checks() {
	checked_deps = 0;
	derived_checks = null;
}
/**
* What `get_view` resolved for a disconnected derived earlier in the current outermost derived read, if anything
* @param {Derived} derived
* @returns {Derived | DerivedRecord | BatchValue | undefined}
*/
function get_view_check(derived) {
	if (derived_checks === null) return;
	var check = derived_checks.get(derived);
	if (check && check.entry.wv === check.wv) return check.entry;
}
/**
* Remember what `get_view` resolved for a disconnected derived, unless an explicit write happened since it
* started (`version` is the `derived_checks_version` from then), which may have invalidated what it read
* @param {Derived} derived
* @param {Derived | DerivedRecord | BatchValue} entry
* @param {number} version
*/
function set_view_check(derived, entry, version) {
	if (derived_checks !== null && version === derived_checks_version) derived_checks.set(derived, {
		entry,
		wv: entry.wv
	});
}
/** @param {boolean} [is_derived] A computed result, rather than an explicit write (including a derived assignment). */
function increment_write_version(is_derived = false) {
	if (!is_derived) invalidate_derived_checks();
	return ++write_version;
}
/**
* The version `signal` has in the active view of the world, bringing deriveds up to date
* @param {Value} signal
*/
function version_of(signal) {
	if (batch_values === null) {
		update_derived(signal);
		return signal.wv;
	}
	if ((signal.f & 2) !== 0) return get_view(signal).wv;
	return (batch_values.get(signal) ?? signal).wv;
}
/**
* Whether the values with the given versions are (still) what `deps` hold in the active view of the world.
* Dependencies are checked in order and deriveds are brought up to date along the way, so that we
* don't evaluate a derived that the reaction would no longer read (e.g. `a ? b : c` where `a` changed)
* @param {Value[] | null} deps
* @param {number[]} dv
*/
function is_current(deps, dv) {
	if (deps !== null) {
		if (checked_deps !== 0 && batch_values !== null) {
			checked_deps += dv.length;
			if (checked_deps > 1e5) derived_checks ??= /* @__PURE__ */ new Map();
		}
		for (var i = 0; i < dv.length; i++) if (version_of(deps[i]) !== dv[i]) return false;
	}
	return true;
}
/**
* Whether none of `deps` has been written since the version `wv` in the active view of the world, which is
* how a value assigned to a derived (whose version is `wv`) holds: until one of the values read by the run
* that applies in the view (see `get_view`) is written after it. Comparing versions with those the
* dependencies had at the time of the assignment, like `is_current` does, wouldn't work: a view might undo
* a write the assignment saw, and a committed fork might apply one it didn't see — but both writes happened
* before the assignment, so they don't make it outdated.
*
* This (and its counterpart in `teardown_view`) is where versions are compared by order across views. That only works for versions of writes
* (including assignments), which are allocated when the write happens. A derived's version is allocated when it is
* evaluated, which can be after the assignment even if everything it read was written before it (e.g. because it is
* evaluated lazily, or again in another view). So a derived only counts as changed if, in addition, one of the
* values its run in the view read was written after the assignment
* @param {Value[] | null} deps
* @param {number} wv
* @param {Set<Derived | DerivedRecord | BatchValue> | null} [unchanged] runs that this walk found unchanged,
* to avoid walking a derived that is reachable by more than one path (e.g. a diamond) once per path. Only valid
* within one top-level call: `wv` and the view are fixed, and the walk itself doesn't write anything
*/
function changed_since(deps, wv, unchanged = null) {
	if (deps !== null) for (var i = 0; i < deps.length; i++) {
		var dep = deps[i];
		if ((dep.f & 2) === 0) {
			if (version_of(dep) > wv) return true;
			continue;
		}
		/** @type {Derived | DerivedRecord | BatchValue} */
		var run = dep;
		if (batch_values === null) update_derived(dep);
		else run = get_view(dep);
		if (run.wv > wv) {
			if (run === dep ? (dep.f & 67108864) !== 0 : !("dv" in run)) return true;
			if (unchanged === null) unchanged = /* @__PURE__ */ new Set();
			else if (unchanged.has(run)) continue;
			if (changed_since(
				/** @type {DerivedRecord} */
				run.deps,
				wv,
				unchanged
			)) return true;
			unchanged.add(run);
		}
	}
	return false;
}
/**
* For block/async effects returns the record of the {@link view_batch} (if any), else reaction itself.
* @param {Reaction} reaction
* @returns {Reaction | BatchRecord}
*/
function run_of(reaction) {
	return (reaction.f & 4194320) !== 0 && view_batch?.get_record(reaction) || reaction;
}
/**
* Determines whether a derived or effect is dirty.
* If it is MAYBE_DIRTY (or an assigned derived) and isn't, will set the status to CLEAN.
* Deriveds are only checked like this in the real world — within the view of a batch,
* see {@link get_view}. Effects are checked against the run that applies (see `run_of`).
* @param {Reaction} reaction
* @returns {boolean}
*/
function is_dirty(reaction) {
	var flags = reaction.f;
	if ((flags & 6144) === 0) return false;
	if ((flags & 67108864) !== 0) {
		if (changed_since(reaction.deps, reaction.wv)) return true;
	} else if ((flags & 2048) !== 0) return true;
	else {
		var run = run_of(reaction);
		var deps = run.deps;
		var dv = run.dv;
		if (dv === null) return true;
		if (batch_values === null) {
			var checking = checked_deps !== 0;
			var checks_version = derived_checks_version;
			if (checking) {
				checked_deps += dv.length;
				if (checked_deps > 1e5) {
					derived_checks ??= /* @__PURE__ */ new Map();
					if ((flags & 512) === 0 && derived_checks.get(reaction) === null) return false;
				}
			}
			for (var i = 0, length = dv.length; i < length; i++) {
				var dependency = deps[i];
				update_derived(dependency);
				if (dependency.wv !== dv[i]) return true;
			}
			if (checking && (flags & 514) === 2 && checks_version === derived_checks_version) derived_checks?.set(reaction, null);
		} else if (!is_current(deps, dv)) return true;
	}
	if ((flags & 512) !== 0) set_signal_status(reaction, CLEAN);
	return false;
}
/**
* @param {Value} value
* @param {Effect} effect
* @param {Set<Reaction>} [seen]
*/
function schedule_possible_effect_self_invalidation(value, effect, seen) {
	var reactions = value.reactions;
	if (reactions === null) return;
	if (current_sources !== null && current_sources.has(value)) return;
	for (var i = 0; i < reactions.length; i++) {
		var reaction = reactions[i];
		if ((reaction.f & 2) !== 0) {
			var derived = reaction;
			seen ??= /* @__PURE__ */ new Set();
			if (seen.has(derived)) continue;
			seen.add(derived);
			schedule_possible_effect_self_invalidation(derived, effect, seen);
		} else if (effect === reaction) current_batch.schedule(effect, seen === void 0 ? DIRTY : MAYBE_DIRTY);
	}
}
/** @param {AbortController | null | undefined} controller */
function abort_signal(controller) {
	if (abort_signals_used && controller) without_reactive_context(() => controller.abort(STALE_REACTION));
}
/**
* Abort the signal of a record of `reaction` that a batch replaces or drops — unless another batch holds the
* record, too (see `keep_global_run`), in which case it aborts once the last one lets go of it
* @param {Reaction} reaction
* @param {BatchRecord | undefined} record
* @param {boolean} [rerun] whether `reaction` is about to run again (see `abort_replaced`). The active batch
* and the batches that the new run supersedes still hold the record then, but don't count
*/
function abort_record(reaction, record, rerun = false) {
	if (!abort_signals_used || !record?.ac) return;
	for (var b = first_batch; b !== null; b = b.next) if (b.records?.get(reaction) === record && !(rerun && (b === view_batch || supersedes(current_batch, b)))) return;
	abort_signal(record.ac);
	record.ac = null;
}
/**
* Before `reaction` runs again, abort the signals of the runs it replaces: its run in the active batch (which the
* new run replaces either way, see `update_record`), its global run if the new run is going to replace that one,
* and the runs of earlier batches that a run in a real batch supersedes (see `supersedes`). (Forks stay
* independent until they're committed or discarded.) Whether a derived's run in a view replaces the global run
* is only known once it's done (see `set_global_signal`) — unless the global run is outdated in the real world
* anyway
* @param {Reaction} reaction
* @param {number} flags
*/
function abort_replaced(reaction, flags) {
	var batch = current_batch;
	var is_derived = (flags & 2) !== 0;
	if (is_derived && is_destroying_effect) return;
	var real = batch === null || !batch.is_fork;
	abort_record(reaction, view_batch?.records?.get(reaction), true);
	if (is_derived ? batch_values === null || real && is_outdated(reaction) : real) abort_signal(reaction.ac);
	for (var b = first_batch; b !== null; b = b.next) if (supersedes(batch, b)) abort_record(reaction, b.records?.get(reaction), true);
}
/**
* The run that just ended is the global state of `reaction`: its signal replaces the global run's, which aborts —
* unless other batches took that run over, along with its signal (see `keep_global_run`)
* @param {Reaction} reaction
*/
function set_global_signal(reaction) {
	abort_signal(reaction.ac);
	reaction.ac = abort_controller;
}
/**
* Whether a run is invalid or a dependency's real-world version has changed.
* This does not evaluate derived dependencies, which may themselves be outdated.
* @param {Reaction | BatchRecord} run
*/
function is_outdated({ deps, dv }) {
	return dv === null || dv.some((version, i) => deps[i].wv !== version);
}
/**
* Whether a run in `batch` supersedes the runs of batch `other`, so that their signals abort (see `abort_replaced`):
* a run in a real batch supersedes those of earlier batches whose writes it saw — because it ran in the real world,
* or in a view that folds them, or undoes none of their writes (e.g. because they committed, see `Batch#activate`).
* The runs of other earlier batches read their writes, which this run didn't see, so they still apply in their
* views. Forks stay independent until they're committed or discarded
* @param {Batch | null} batch
* @param {Batch} other
*/
function supersedes(batch, other) {
	return batch !== null && !batch.is_fork && !other.is_fork && other.id < batch.id && (batch_values === null || other.previous.size === 0 || batch.folded.includes(other));
}
/**
* Abort all signals of `reaction` (see `getAbortSignal`), e.g. because it's destroyed.
* Returns whether a run had requested a signal, even if it was already aborted
* @param {Reaction} reaction
*/
function abort_all(reaction) {
	if (!abort_signals_used || (reaction.f & 0x8000000) === 0) return false;
	reaction.f ^= HAS_ABORT_CONTROLLER;
	abort_signal(reaction.ac);
	reaction.ac = null;
	for (var b = first_batch; b !== null; b = b.next) {
		var record = b.records?.get(reaction);
		if (record?.ac) {
			abort_signal(record.ac);
			record.ac = null;
		}
	}
	return true;
}
/**
* Whether or not we should unconditionally record a reaction run within a batch, as opposed
* to updating the signal directly. True for async effects, and previously-initialized
* block effects (as long as they run during traversal, rather than on commit)
* @param {number} flags
*/
function is_recorded_effect(flags) {
	if ((flags & 4194304) === 0 && (flags & 32784) !== 32784) return false;
	return view_batch !== null && view_batch === current_batch;
}
/** @param {Reaction} reaction */
function update_reaction(reaction) {
	const batch = current_batch;
	var previous_deps = new_deps;
	var previous_skipped_deps = skipped_deps;
	var previous_view_read_versions = view_read_versions;
	var previous_untracked_writes = untracked_writes;
	var previous_reaction = active_reaction;
	var previous_sources = current_sources;
	var previous_component_context = component_context;
	var previous_untracking = untracking;
	var previous_update_version = update_version;
	var flags = reaction.f;
	new_deps = null;
	skipped_deps = 0;
	view_read_versions = null;
	untracked_writes = null;
	active_reaction = (flags & 96) === 0 ? reaction : null;
	current_sources = null;
	set_component_context(reaction.ctx);
	untracking = false;
	update_version = ++read_version;
	var previous_abort_controller = abort_controller;
	abort_controller = null;
	if (abort_signals_used && (flags & 0x8000000) !== 0) abort_replaced(reaction, flags);
	try {
		reaction.f |= REACTION_IS_UPDATING;
		var result = (0, reaction.fn)();
		reaction.f |= REACTION_RAN;
		update_dependencies(reaction, flags, result, false);
		if (is_runes() && untracked_writes !== null && !untracking && (new_deps !== null || skipped_deps > 0) && (reaction.f & 6146) === 0) for (var i = 0; i < untracked_writes.length; i++) schedule_possible_effect_self_invalidation(untracked_writes[i], reaction);
		if (previous_reaction !== null && previous_reaction !== reaction) {
			read_version++;
			if (previous_reaction.deps !== null) for (let i = 0; i < previous_skipped_deps; i += 1) previous_reaction.deps[i].rv = read_version;
			if (previous_deps !== null) for (const dep of previous_deps) dep.rv = read_version;
			if (untracked_writes !== null) {
				if (previous_untracked_writes === null) previous_untracked_writes = untracked_writes;
				else previous_untracked_writes.push(...untracked_writes);
			}
		}
		return result;
	} catch (error) {
		var value = error;
		try {
			value = handle_error(error);
		} finally {
			update_dependencies(reaction, flags, value, value === error);
		}
		return value;
	} finally {
		var signal = abort_controller?.signal;
		if (abort_signals_used && batch !== null && signal !== void 0) signal.addEventListener("abort", () => {
			if (current_batch !== null) {
				const target = merge_target(batch);
				if (target !== current_batch && target.linked && !target.is_fork) current_batch.merge_requests.add(target);
			}
		});
		reaction.f ^= REACTION_IS_UPDATING;
		new_deps = previous_deps;
		skipped_deps = previous_skipped_deps;
		view_read_versions = previous_view_read_versions;
		untracked_writes = previous_untracked_writes;
		active_reaction = previous_reaction;
		current_sources = previous_sources;
		set_component_context(previous_component_context);
		untracking = previous_untracking;
		update_version = previous_update_version;
		abort_controller = previous_abort_controller;
	}
}
/**
* Store the result of the current run of `reaction` where it belongs — the versions of the
* values it read and, for a derived, its value — and update the edges of the graph.
*
* A run belongs to the real world — and becomes the reaction's global state — unless
* - it is a derived that read values which aren't the latest ones (it is then stored in the batch
*   whose view of the world it ran in, see {@link get_view})
* - it is an effect run that belongs to a batch (see {@link update_record})
* - it is a derived evaluated in a teardown, in which case only the teardown sees it (see `teardown_view`)
*
* The edges of the graph (`reaction.edges` and the `reactions` of its dependencies) are a
* superset of the dependencies of every live record, so that changes to any of them reach
* the reaction. Global runs prune edges that neither the new run nor any batch record needs.
* @param {Reaction} reaction
* @param {number} flags the flags of the reaction before the run
* @param {any} value the value of the run (only relevant for deriveds)
* @param {boolean} error whether the value is an error
*/
function update_dependencies(reaction, flags, value, error) {
	var deps = reaction.deps;
	var length = skipped_deps + (new_deps === null ? 0 : new_deps.length);
	var dv = reaction.dv;
	if ((reaction.f & 16384) !== 0) {
		abort_signal(abort_controller);
		return;
	}
	if (abort_signals_used && abort_controller !== null && (reaction.f & 0x8000000) === 0) {
		abort_signal(abort_controller);
		abort_controller = null;
	}
	if ((flags & 2) !== 0 && is_destroying_effect) {
		var wv = 0;
		for (var j = 0; j < length; j++) {
			var dep = j < skipped_deps ? deps[j] : /** @type {Value[]} */ new_deps[j - skipped_deps];
			wv = Math.max(wv, teardown_version_of(dep));
		}
		teardown_run = {
			v: value,
			wv,
			e: error,
			assigned: (flags & ASSIGNED) !== 0
		};
		return;
	}
	if ((flags & 2) !== 0 && batch_values === null && first_batch !== null && first_batch.next !== null) keep_global_run(reaction, flags);
	if (new_deps === null && batch_values === null && dv !== null && length === deps?.length && reaction.edges === deps && (flags & 4194320) === 0) {
		for (var i = 0; i < length; i++) dv[i] = deps[i].wv;
		if (dv.length !== length) dv.length = length;
		if ((flags & 2) !== 0) set_derived_value(reaction, value, error);
		if (abort_signals_used && (reaction.ac || abort_controller)) set_global_signal(reaction);
		return;
	}
	update_record(reaction, flags, length, value, error);
}
/**
* Make `value` the (real-world) value of `derived` — it keeps its version if it is the same value
* @param {Derived} derived
* @param {any} value
* @param {boolean} error
*/
function set_derived_value(derived, value, error) {
	var flags = derived.f & ~ASSIGNED;
	if (error || (flags & 8388608) !== 0 || !derived.equals(value)) {
		derived.v = value;
		derived.wv = increment_write_version(true);
		flags = error ? flags | ERROR_VALUE : flags & ~ERROR_VALUE;
	}
	derived.f = flags;
	update_derived_status(derived);
}
/**
* The general case of `update_dependencies`, which
* 1. decides where the run belongs: to the batch whose view of the world is active (as a record, see
*    `Batch#records`), or to the real world (as the reaction's global state)
* 2. records the versions of the values the run read (`dv`)
* 3. updates the edges of the graph
* 4. stores the run where it belongs
* @param {Reaction} reaction
* @param {number} flags the flags of the reaction before the run
* @param {number} length the number of values the run read
* @param {any} value the value of the run (only relevant for deriveds)
* @param {boolean} error whether the value is an error
*/
function update_record(reaction, flags, length, value, error) {
	var should_record = is_recorded_effect(flags);
	if (batch_values !== null && (flags & 2) !== 0) {
		var written = batch_values.get(reaction);
		if (written !== void 0 && written.wv !== reaction.wv) should_record = true;
	}
	var deps = reaction.deps;
	var read = deps;
	if (new_deps !== null || skipped_deps !== deps?.length) read = skipped_deps === 0 ? new_deps : /** @type {Value[]} */ deps.slice(0, skipped_deps).concat(new_deps ?? []);
	var dv = !should_record && batch_values === null && reaction.dv !== null ? reaction.dv : [];
	for (var i = 0; i < length; i++) {
		var dep = read[i];
		dv[i] = seen_version(dep);
		if (batch_values !== null && (flags & 2) !== 0 && (dv[i] !== dep.wv || (dep.f & 1026) === 2)) should_record = true;
	}
	if (dv.length !== length) dv.length = length;
	if (!should_record && batch_values !== null && (flags & 2) !== 0) keep_global_run(reaction, flags);
	var keep = should_record || has_batch_record(reaction);
	var tracking = effect_tracking() && (reaction.f & 512) !== 0;
	var edges = reaction.edges;
	if (should_record && edges !== null) {
		if (new_deps !== null) {
			reaction.edges = edges = edges.slice();
			for (dep of new_deps) if (!includes.call(edges, dep)) {
				edges.push(dep);
				if (tracking) (dep.reactions ??= []).push(reaction);
			}
		}
	} else if (!keep && edges === deps) {
		if (edges !== null) for (i = skipped_deps; i < edges.length; i++) remove_reaction(reaction, edges[i]);
		if (tracking && new_deps !== null) for (dep of new_deps) (dep.reactions ??= []).push(reaction);
		reaction.edges = read;
	} else {
		var added = new Set(read);
		if (keep) for (var b = first_batch; b !== null; b = b.next) for (dep of b.records?.get(reaction)?.deps ?? []) added.add(dep);
		var next = keep ? Array.from(added) : read;
		for (dep of edges ?? []) if (!added.delete(dep)) remove_reaction(reaction, dep);
		if (tracking) for (dep of added) (dep.reactions ??= []).push(reaction);
		reaction.edges = next;
	}
	if (should_record) {
		var batch = view_batch;
		(batch.records ??= /* @__PURE__ */ new Map()).set(reaction, (flags & 2) !== 0 ? {
			deps: read,
			dv,
			v: value,
			e: error,
			wv: derived_version(reaction, batch, value, error),
			ac: abort_controller
		} : {
			deps: read,
			dv,
			ac: abort_controller
		});
	} else {
		reaction.deps = read;
		reaction.dv = dv;
		if (abort_signals_used && (reaction.ac || abort_controller)) set_global_signal(reaction);
		if ((flags & 2) !== 0) {
			set_derived_value(reaction, value, error);
			view_batch?.records?.delete(reaction);
		}
	}
}
/**
* A run of `derived` that becomes its global state replaces the current one, which other batches may still see:
* their views differ from the real world, and can undo the writes that made it outdated. It is kept as a record in
* each of them that doesn't have one, so that they don't evaluate the derived again — which would give an equal value
* a new version, and re-run what saw the current one (restarting async work, for example). That's also the case if
* the new value is equal, and so keeps its version: the derived itself would still run again, with whatever side
* effects it has (like asking for a new abort signal). (Like any record, it is only used where it `is_current`)
*
* If the derived uses an abort signal, the kept run's may have been aborted when the derived ran again. Only the batches
* that the new run supersedes (see `supersedes`) keep it regardless — it stays aborted for them until something it read
* changes in their view. The others (forks, later batches) evaluate the derived again.
*
* A fork's run supersedes nothing, though, so the run it replaces isn't aborted: a batch may still be waiting for it.
* Every other batch keeps it then, and the record takes over its signal, which aborts once no batch holds the record
* anymore (see `abort_record`)
* @param {Derived} derived
* @param {number} flags the flags of the derived before the run
*/
function keep_global_run(derived, flags) {
	var dv = derived.dv;
	if (dv === null || dv.length === 0 || (flags & 67108864) !== 0) return;
	/** @type {DerivedRecord | undefined} */
	var record;
	var ac = abort_signals_used ? derived.ac : null;
	var live = ac !== null && current_batch !== null && current_batch.is_fork && !ac.signal.aborted;
	for (var batch = first_batch; batch !== null; batch = batch.next) if (batch !== view_batch && !batch.records?.has(derived)) {
		if (ac === null || live || supersedes(current_batch, batch)) {
			record ??= {
				deps: derived.deps,
				dv: dv.slice(),
				v: derived.v,
				wv: derived.wv,
				e: (flags & ERROR_VALUE) !== 0
			};
			(batch.records ??= /* @__PURE__ */ new Map()).set(derived, record);
		}
	}
	if (live && record !== void 0) {
		record.ac = ac;
		derived.ac = null;
	}
}
/**
* The version of `signal` that the current run saw. Recording it never evaluates anything. A derived that
* isn't in the view's cache anymore was invalidated by a write during the run — the run then doesn't count
* as having seen its current version, just like in the real world, where a derived that changes during the
* run gets a new version only once it is evaluated again. A derived that was disconnected when the run read
* it can't be cached: the run remembers the version it read instead (see `view_read_versions`)
* @param {Value} signal
*/
function seen_version(signal) {
	if (batch_values === null) return signal.wv;
	if ((signal.f & 2) !== 0) {
		var cached = view_cache.get(signal);
		if (cached !== void 0) return cached.wv;
		return view_read_versions?.get(signal) ?? -1;
	}
	return (batch_values.get(signal) ?? signal).wv;
}
/**
* Reuse the version of an equal value in the batch's previous run, then the global value,
* or allocate a new one. Errors always get a new version
* @param {Derived} derived
* @param {Batch} batch
* @param {any} value
* @param {boolean} error
*/
function derived_version(derived, batch, value, error) {
	if (!error) {
		var previous = batch.get_record(derived);
		if (previous !== void 0 && !previous.e && derived.equals.call(previous, value)) return previous.wv;
		if ((derived.f & 8388608) === 0 && derived.equals(value)) return derived.wv;
	}
	return increment_write_version(true);
}
/**
* Make the record a batch holds of `reaction` its global state, e.g. because the batch
* committed, which makes its results the real-world ones (for a derived, that includes its value)
* @param {Reaction} reaction
* @param {BatchRecord} record
*/
function promote_record(reaction, record) {
	reaction.deps = record.deps;
	reaction.dv = (reaction.f & 2) !== 0 ? record.dv.slice() : record.dv;
	if ((reaction.f & 2) !== 0) {
		var derived = reaction;
		derived.v = record.v;
		derived.wv = record.wv;
		derived.f = (record.e ? derived.f | ERROR_VALUE : derived.f & ~ERROR_VALUE) & ~ASSIGNED;
		update_derived_status(derived);
	}
	if (abort_signals_used) abort_signal(reaction.ac);
	reaction.ac = record.ac ?? null;
	record.ac = null;
}
/** @param {Reaction} reaction */
function has_batch_record(reaction) {
	for (var batch = first_batch; batch !== null; batch = batch.next) if (batch.records?.has(reaction)) return true;
	return false;
}
/**
* Remove the edges of an effect that only runs no batch holds anymore needed (because the batch committed and
* its record was promoted, or because it was dropped), once no batch holds a record of it, so that its edges are
* what its global run read again. `update_record` only prunes edges in global runs,
* which block and async effects hardly ever have: they run in batches.
* (Not for deriveds: their edges also notify the reactions that read the value of a record that was dropped. They
* are pruned by their next global run)
* @param {Reaction} effect
*/
function prune_edges(effect) {
	var edges = effect.edges;
	var deps = effect.deps;
	if (edges === deps || has_batch_record(effect)) return;
	for (var dep of edges) if (deps === null || !includes.call(deps, dep)) remove_reaction(effect, dep);
	effect.edges = deps;
}
/**
* Connect a reaction outside its normal dependency update, without duplicating subscriptions
* @param {Value} signal
* @param {Reaction} reaction
*/
function add_reaction(signal, reaction) {
	var reactions = signal.reactions ??= [];
	if (!includes.call(reactions, reaction)) reactions.push(reaction);
}
/**
* @template V
* @param {Reaction} signal
* @param {Value<V>} dependency
* @returns {void}
*/
function remove_reaction(signal, dependency) {
	let reactions = dependency.reactions;
	if (reactions !== null) {
		var index = index_of.call(reactions, signal);
		if (index !== -1) {
			var new_length = reactions.length - 1;
			if (new_length === 0) reactions = dependency.reactions = null;
			else {
				reactions[index] = reactions[new_length];
				reactions.pop();
			}
		}
	}
	if (reactions === null && (dependency.f & 2) !== 0 && (new_deps === null || !includes.call(new_deps, dependency))) {
		var derived = dependency;
		if ((derived.f & 512) !== 0) {
			derived.f ^= 512;
			view_cache?.delete(derived);
		}
		if (derived.v !== UNINITIALIZED) update_derived_status(derived);
		if (abort_signals_used && abort_all(derived)) {
			invalidate_derived_checks();
			set_signal_status(derived, DIRTY);
			derived.dv = null;
			for (var b = first_batch; b !== null; b = b.next) b.records?.delete(derived);
			view_cache?.delete(derived);
		}
		freeze_derived_effects(derived);
		remove_reactions(derived);
	}
}
/**
* @param {Reaction} signal
* @returns {void}
*/
function remove_reactions(signal) {
	var dependencies = signal.edges;
	if (dependencies === null) return;
	for (var i = 0; i < dependencies.length; i++) remove_reaction(signal, dependencies[i]);
}
/**
* @param {Effect} effect
* @returns {void}
*/
function update_effect(effect) {
	var flags = effect.f;
	if ((flags & 16384) !== 0) return;
	set_signal_status(effect, CLEAN);
	var previous_effect = active_effect;
	active_effect = effect;
	var previous_renderer = custom_renderers_flag ? push_renderer(effect.r) : null;
	try {
		if ((flags & 16777232) !== 0) destroy_block_effect_children(effect);
		else destroy_effect_children(effect);
		execute_effect_teardown(effect);
		var teardown = update_reaction(effect);
		effect.teardown = typeof teardown === "function" ? teardown : null;
		effect.wv = write_version;
	} finally {
		active_effect = previous_effect;
		if (custom_renderers_flag) pop_renderer(previous_renderer);
	}
}
/**
* Returns a promise that resolves once any pending state changes have been applied.
* @returns {Promise<void>}
*/
async function tick() {
	await Promise.resolve();
	flushSync();
}
/**
* @template V
* @param {Value<V>} signal
* @returns {V}
*/
function get(signal) {
	var flags = signal.f;
	var is_derived = (flags & 2) !== 0;
	var should_connect = false;
	captured_signals?.add(signal);
	/** The reaction that reads `signal` after an `await`, if any */
	var late_reader = null;
	if (active_reaction !== null && !untracking) {
		if (!(active_effect !== null && (active_effect.f & 16384) !== 0) && (current_sources === null || !current_sources.has(signal))) {
			should_connect = is_derived && (signal.f & 512) === 0 && (active_reaction.f & 512) !== 0;
			var deps = active_reaction.deps;
			if ((active_reaction.f & 2097152) !== 0) {
				if (signal.rv < read_version) {
					signal.rv = read_version;
					if (new_deps === null && deps !== null && deps[skipped_deps] === signal) skipped_deps++;
					else if (new_deps === null) new_deps = [signal];
					else new_deps.push(signal);
				}
			} else {
				late_reader = active_reaction;
				var edges = active_reaction.edges;
				if (edges === null || !includes.call(edges, signal)) active_reaction.edges = edges === null ? [signal] : [...edges, signal];
				add_reaction(signal, active_reaction);
			}
		}
	}
	if (is_destroying_effect) {
		var held = teardown_view(signal);
		if (held !== void 0) {
			if (held.e) throw held.v;
			return held.v;
		}
	}
	/**
	* The value (and version) as the active view of the world sees it, if it differs from the real
	* world — for a derived, this is the derived itself if its global state applies (see `get_view`)
	* @type {{ v: any, wv: number, e?: boolean } | undefined}
	*/
	var view;
	if (is_derived) {
		var derived = signal;
		var is_new = (derived.f & REACTION_RAN) === 0;
		if (should_connect) derived.f |= 512;
		if ((flags & 512) === 0 && !is_new && checked_deps === 0) {
			checked_deps = 1;
			try {
				if (batch_values === null) update_derived(derived);
				else view = get_view(derived);
			} finally {
				end_derived_checks();
			}
		} else if (batch_values === null) update_derived(derived);
		else view = get_view(derived);
		if (view !== void 0 && (derived.f & 512) === 0 && active_reaction !== null && !untracking && (active_reaction.f & 2097152) !== 0) {
			var seen = (view_read_versions ??= /* @__PURE__ */ new Map()).get(derived);
			view_read_versions.set(derived, seen === void 0 || seen === view.wv ? view.wv : -1);
		}
		if (should_connect && !is_new) {
			unfreeze_derived_effects(derived);
			reconnect(derived);
		}
	} else if (batch_values !== null) view = batch_values.get(signal);
	if (late_reader !== null) record_late_read(late_reader, signal, view === void 0 ? signal.wv : view.wv);
	if (view !== void 0 && view !== signal) {
		if (view.e) throw view.v;
		return view.v;
	}
	if ((signal.f & 8388608) !== 0) throw signal.v;
	return signal.v;
}
/**
* Record that `reaction` read `signal` (with the given version) after an `await`, i.e. after
* its run — as part of the record of that run
* @param {Reaction} reaction
* @param {Value} signal
* @param {number} version
*/
function record_late_read(reaction, signal, version) {
	var run = run_of(reaction);
	var deps = run.deps;
	if (run.dv !== null && (deps === null || !includes.call(deps, signal))) {
		run.deps = deps === null ? [signal] : [...deps, signal];
		run.dv.push(version);
	}
}
/**
* (Re)connect a disconnected derived, so that it is notified
* of changes in `mark_reactions`
* @param {Derived} derived
*/
function reconnect(derived) {
	derived.f |= 512;
	if (derived.edges === null) return;
	for (const dep of derived.edges) {
		add_reaction(dep, derived);
		if ((dep.f & 2) !== 0 && (dep.f & 512) === 0) {
			unfreeze_derived_effects(dep);
			reconnect(dep);
		}
	}
}
/**
* The value of `signal` in the view of the world of the running teardown, if it differs from the active one:
* teardowns revert the writes that caused them, apart from their own (see `TeardownContext`). Deriveds always
* get one, since their runs in a teardown only belong to it, and it is cached until the view changes:
* - a value written to the derived, while none of its dependencies is written after it (like in `get_view`)
* - its global run, if its dependencies still have the versions that run read
* - otherwise a new run (see `update_dependencies`), which keeps the version of the value it replaces if equal
* @param {Value} signal
* @returns {BatchValue | undefined}
*/
function teardown_view(signal) {
	var written = signal.wv > teardown_version ? void 0 : teardown_context?.reverted_values.get(signal);
	if ((signal.f & 2) === 0) return written;
	var derived = signal;
	var cache = (teardown_context ?? push_teardown_context()).derived_cache;
	var record = cache.get(derived);
	if (record !== void 0) return record;
	var held = written ?? batch_values?.get(derived);
	var assigned = held === void 0 ? (derived.f & ASSIGNED) !== 0 : held.assigned;
	var dv = held === void 0 && !assigned ? derived.dv : null;
	var deps = derived.deps ?? [];
	var holds = assigned || dv !== null;
	var length = dv?.length ?? deps.length;
	held ??= {
		v: derived.v,
		wv: derived.wv,
		e: (derived.f & ERROR_VALUE) !== 0,
		assigned: (derived.f & ASSIGNED) !== 0
	};
	for (var i = 0; holds && i < length; i++) {
		var version = teardown_version_of(deps[i]);
		holds = dv === null ? version <= held.wv : version === dv[i];
	}
	if (holds) record = held;
	else {
		execute_derived(derived);
		record = teardown_run;
		if (held.wv < record.wv && !held.e && !record.e && derived.equals.call(held, record.v)) record.wv = held.wv;
	}
	cache.set(derived, record);
	return record;
}
/**
* The version of `signal` in the view of the world of the running teardown
* @param {Value} signal
*/
function teardown_version_of(signal) {
	return (teardown_view(signal) ?? batch_values?.get(signal) ?? signal).wv;
}
/**
* When used inside a [`$derived`](https://svelte.dev/docs/svelte/$derived) or [`$effect`](https://svelte.dev/docs/svelte/$effect),
* any state read inside `fn` will not be treated as a dependency.
*
* ```ts
* $effect(() => {
*   // this will run when `data` changes, but not when `time` changes
*   save(data, {
*     timestamp: untrack(() => time)
*   });
* });
* ```
* @template T
* @param {() => T} fn
* @returns {T}
*/
function untrack(fn) {
	var previous_untracking = untracking;
	try {
		untracking = true;
		return fn();
	} finally {
		untracking = previous_untracking;
	}
}
/**
* Possibly traverse an object and read all its properties so that they're all reactive in case this is `$state`.
* Does only check first level of an object for performance reasons (heuristic should be good for 99% of all cases).
* @param {any} value
* @returns {void}
*/
function deep_read_state(value) {
	if (typeof value !== "object" || !value || value instanceof EventTarget) return;
	if (STATE_SYMBOL in value) deep_read(value);
	else if (!Array.isArray(value)) for (let key in value) {
		const prop = value[key];
		if (typeof prop === "object" && prop && STATE_SYMBOL in prop) deep_read(prop);
	}
}
/**
* Deeply traverse an object and read all its properties
* so that they're all reactive in case this is `$state`
* @param {any} value
* @param {Set<any>} visited
* @returns {void}
*/
function deep_read(value, visited = /* @__PURE__ */ new Set()) {
	if (typeof value === "object" && value !== null && !(value instanceof EventTarget) && !visited.has(value)) {
		visited.add(value);
		if (value instanceof Date) value.getTime();
		for (let key in value) try {
			deep_read(value[key], visited);
		} catch (e) {}
		const proto = get_prototype_of(value);
		if (proto !== Object.prototype && proto !== Array.prototype && proto !== Map.prototype && proto !== Set.prototype && proto !== Date.prototype) {
			const descriptors = get_descriptors(proto);
			for (let key in descriptors) {
				const get = descriptors[key].get;
				if (get) try {
					get.call(value);
				} catch (e) {}
			}
		}
	}
}
var is_destroying_effect, teardown_version, teardown_run, active_reaction, untracking, active_effect, current_sources, new_deps, skipped_deps, view_read_versions, untracked_writes, write_version, read_version, update_version, checked_deps, derived_checks, derived_checks_version, abort_controller, abort_signals_used;
var init_runtime = __esmMin((() => {
	init_esm_env();
	init_utils$2();
	init_effects();
	init_constants();
	init_deriveds();
	init_flags();
	init_tracing();
	init_dev();
	init_context();
	init_batch();
	init_error_handling();
	init_constants$1();
	init_legacy$2();
	init_shared$1();
	init_status();
	init_async$1();
	init_errors();
	init_warnings();
	init_state();
	is_destroying_effect = false;
	teardown_version = 0;
	teardown_run = {
		v: void 0,
		wv: 0,
		e: false,
		assigned: false
	};
	active_reaction = null;
	untracking = false;
	active_effect = null;
	current_sources = null;
	new_deps = null;
	skipped_deps = 0;
	view_read_versions = null;
	untracked_writes = null;
	write_version = 1;
	read_version = 0;
	update_version = read_version;
	checked_deps = 0;
	derived_checks = null;
	derived_checks_version = 0;
	abort_controller = null;
	abort_signals_used = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/hydratable.js
var init_hydratable = __esmMin((() => {
	init_hydration();
	init_errors();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/utils.js
/**
* Returns `true` if `name` is a passive event
* @param {string} name
*/
function is_passive_event(name) {
	return PASSIVE_EVENTS.includes(name);
}
var DOM_BOOLEAN_ATTRIBUTES, PASSIVE_EVENTS, STATE_CREATION_RUNES;
var init_utils$1 = __esmMin((() => {
	DOM_BOOLEAN_ATTRIBUTES = [
		"allowfullscreen",
		"async",
		"autofocus",
		"autoplay",
		"checked",
		"controls",
		"default",
		"disabled",
		"formnovalidate",
		"indeterminate",
		"inert",
		"ismap",
		"loop",
		"multiple",
		"muted",
		"nomodule",
		"novalidate",
		"open",
		"playsinline",
		"readonly",
		"required",
		"reversed",
		"seamless",
		"selected",
		"webkitdirectory",
		"defer",
		"disablepictureinpicture",
		"disableremoteplayback"
	];
	[...DOM_BOOLEAN_ATTRIBUTES];
	PASSIVE_EVENTS = ["touchstart", "touchmove"];
	STATE_CREATION_RUNES = [
		"$state",
		"$state.raw",
		"$derived",
		"$derived.by"
	];
	[...STATE_CREATION_RUNES];
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/events.js
/**
* @param {string} event_name
* @param {EventTarget} dom
* @param {EventListener} [handler]
* @param {AddEventListenerOptions} [options]
*/
function create_event(event_name, dom, handler, options = {}) {
	var is_custom_renderer = current_renderer != null;
	/**
	* @this {EventTarget}
	* @param  {...any} args
	*/
	function target_handler(...args) {
		if (is_custom_renderer) return without_reactive_context(() => {
			return handler?.apply(this, args);
		});
		var event = args[0];
		if (!options.capture) handle_event_propagation.call(dom, event);
		if (options.capture || event[propagation_stopped_at] !== dom) return without_reactive_context(() => {
			return handler?.call(this, event);
		});
	}
	add_event_listener(dom, event_name, target_handler, options);
	return target_handler;
}
/**
* @param {string} event_name
* @param {Element} dom
* @param {EventListener} [handler]
* @param {boolean} [capture]
* @param {boolean} [passive]
* @returns {void}
*/
function event(event_name, dom, handler, capture, passive) {
	var options = {
		capture,
		passive
	};
	var target_handler = create_event(event_name, dom, handler, options);
	if (current_renderer == null && (dom === document.body || dom === window || dom === document || dom instanceof HTMLMediaElement)) teardown(() => {
		remove_event_listener(dom, event_name, target_handler, options);
	});
}
/**
* Makes `target` a root for delegated events: listens on `target` and on `document`
* for every delegated event type, including types registered later, and dispatches
* them to the handlers set with `delegated(...)`. Used for `mount`/`hydrate` targets,
* and for DOM containers that DOM content is rendered into from a custom renderer.
*
* This always uses DOM methods directly (rather than renderer-aware operations),
* since it may be torn down while a custom renderer is active.
* @param {EventTarget} target
* @returns {() => void} stops listening
*/
function listen_to_delegated_events(target) {
	/** @type {Set<string>} */
	var registered_events = /* @__PURE__ */ new Set();
	/** @param {Array<string>} events */
	var event_handle = (events) => {
		for (var i = 0; i < events.length; i++) {
			var event_name = events[i];
			if (registered_events.has(event_name)) continue;
			registered_events.add(event_name);
			var passive = is_passive_event(event_name);
			for (const node of [target, document]) {
				var counts = delegated_listeners.get(node);
				if (counts === void 0) {
					counts = /* @__PURE__ */ new Map();
					delegated_listeners.set(node, counts);
				}
				var count = counts.get(event_name);
				if (count === void 0) {
					node.addEventListener(event_name, handle_event_propagation, { passive });
					counts.set(event_name, 1);
				} else counts.set(event_name, count + 1);
			}
		}
	};
	event_handle(array_from(all_registered_events));
	root_event_handles.add(event_handle);
	return () => {
		for (var event_name of registered_events) for (const node of [target, document]) {
			var counts = delegated_listeners.get(node);
			var count = counts.get(event_name);
			if (--count == 0) {
				node.removeEventListener(event_name, handle_event_propagation);
				counts.delete(event_name);
				if (counts.size === 0) delegated_listeners.delete(node);
			} else counts.set(event_name, count);
		}
		root_event_handles.delete(event_handle);
	};
}
/**
* @this {EventTarget}
* @param {Event} event
* @returns {void}
*/
function handle_event_propagation(event) {
	var handler_element = this;
	var was_stopped = event.cancelBubble;
	if (was_stopped && event[propagation_stopped_at] === handler_element) return;
	if (!was_stopped) delete event[propagation_stopped_at];
	var owner_document = handler_element.ownerDocument;
	var event_name = event.type;
	var path = event.composedPath?.() || [];
	var current_target = path[0] || event.target;
	last_propagated_event = event;
	if (!last_propagated_event_clear_scheduled) {
		last_propagated_event_clear_scheduled = true;
		setTimeout(() => {
			last_propagated_event_clear_scheduled = false;
			last_propagated_event = null;
		});
	}
	var path_idx = 0;
	var handled_at = last_propagated_event === event && event[event_symbol];
	if (handled_at) {
		var at_idx = path.indexOf(handled_at);
		if (at_idx !== -1 && (handler_element === document || handler_element === window)) {
			event[event_symbol] = handler_element;
			return;
		}
		var handler_idx = path.indexOf(handler_element);
		if (handler_idx === -1) return;
		if (at_idx <= handler_idx) path_idx = at_idx;
	}
	current_target = path[path_idx] || event.target;
	if (current_target === handler_element) return;
	define_property(event, "currentTarget", {
		configurable: true,
		get() {
			return current_target || owner_document;
		}
	});
	var previous_reaction = active_reaction;
	var previous_effect = active_effect;
	set_active_reaction(null);
	set_active_effect(null);
	try {
		/**
		* @type {unknown}
		*/
		var throw_error;
		/**
		* @type {unknown[]}
		*/
		var other_errors = [];
		while (current_target !== null) {
			if (current_target === handler_element) break;
			try {
				var delegated = current_target[event_symbol]?.[event_name];
				if (delegated != null && (!current_target.disabled || event.target === current_target)) delegated.call(current_target, event);
			} catch (error) {
				if (throw_error) other_errors.push(error);
				else throw_error = error;
			}
			if (event.cancelBubble) {
				if (!was_stopped) event[propagation_stopped_at] = handler_element;
				break;
			}
			path_idx++;
			current_target = path_idx < path.length ? path[path_idx] : null;
		}
		if (throw_error) {
			for (let error of other_errors) queueMicrotask(() => {
				throw error;
			});
			throw throw_error;
		}
	} finally {
		current_target = null;
		event[event_symbol] = handler_element;
		delete event.currentTarget;
		set_active_reaction(previous_reaction);
		set_active_effect(previous_effect);
	}
}
var event_symbol, propagation_stopped_at, all_registered_events, root_event_handles, delegated_listeners, last_propagated_event, last_propagated_event_clear_scheduled;
var init_events = __esmMin((() => {
	init_effects();
	init_utils$2();
	init_utils$1();
	init_hydration();
	init_runtime();
	init_shared$1();
	init_operations();
	init_state();
	event_symbol = Symbol("events");
	propagation_stopped_at = Symbol("propagation stopped at");
	all_registered_events = /* @__PURE__ */ new Set();
	root_event_handles = /* @__PURE__ */ new Set();
	delegated_listeners = /* @__PURE__ */ new Map();
	last_propagated_event = null;
	last_propagated_event_clear_scheduled = false;
}));
var init_reconciler = __esmMin((() => {
	init_operations();
	globalThis?.window?.trustedTypes;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/template.js
/**
* @param {TemplateNode} start
* @param {TemplateNode | null} end
*/
function assign_nodes(start, end) {
	var effect = active_effect;
	if (effect.nodes === null) effect.nodes = {
		start,
		end,
		a: null,
		t: null
	};
}
/**
* @param {TemplateStructure[]} structure
* @param {typeof NAMESPACE_SVG | typeof NAMESPACE_MATHML | undefined} [ns]
*/
function fragment_from_tree(structure, ns) {
	var fragment = create_fragment();
	for (var item of structure) {
		if (typeof item === "string") {
			append_child(fragment, create_text(item));
			continue;
		}
		if (item === void 0 || item[0][0] === "/") {
			append_child(fragment, create_comment(item ? item[0].slice(3) : ""));
			continue;
		}
		const [name, attributes, ...children] = item;
		const namespace = name === "svg" ? NAMESPACE_SVG : name === "math" ? NAMESPACE_MATHML : ns;
		var element = create_element(name, namespace, attributes?.is);
		for (var key in attributes) set_attribute$1(element, key, attributes[key]);
		if (children.length > 0) append_child(node_name(element) === TEMPLATE_TAG ? element.content : element, fragment_from_tree(children, node_name(element) === "foreignObject" ? void 0 : namespace));
		append_child(fragment, element);
	}
	return fragment;
}
/**
* @param {TemplateStructure[]} structure
* @param {number} flags
* @returns {() => Node | Node[]}
*/
/*#__NO_SIDE_EFFECTS__*/
function from_tree(structure, flags) {
	var is_fragment = (flags & 1) !== 0;
	const ns = (flags & 4) !== 0 ? NAMESPACE_SVG : (flags & 8) !== 0 ? NAMESPACE_MATHML : void 0;
	/** The DOM template that is cloned for each instance @type {Node | undefined} */
	var node;
	function create() {
		var fragment = fragment_from_tree(structure, ns);
		return is_fragment ? fragment : /* @__PURE__ */ get_first_child(fragment);
	}
	return () => {
		if (hydrating) {
			assign_nodes(hydrate_node, null);
			return hydrate_node;
		}
		/** @type {TemplateNode} */
		var clone;
		if (current_renderer !== null) clone = create();
		else {
			node ??= create();
			clone = import_node(node, true);
		}
		if (is_fragment) assign_nodes(/* @__PURE__ */ get_first_child(clone), get_last_child(clone));
		else assign_nodes(clone, clone);
		return clone;
	};
}
/**
* @returns {TemplateNode | DocumentFragment}
*/
function comment() {
	if (hydrating) {
		assign_nodes(hydrate_node, null);
		return hydrate_node;
	}
	var frag = create_fragment();
	var start = create_comment("");
	var anchor = create_anchor();
	append_child(frag, start);
	append_child(frag, anchor);
	assign_nodes(start, anchor);
	return frag;
}
/**
* Assign the created (or in hydration mode, traversed) dom elements to the current block
* and insert the elements into the dom (in client mode).
* @param {Text | Comment | Element} anchor
* @param {DocumentFragment | Element} dom
*/
function append(anchor, dom) {
	if (hydrating) {
		var effect = active_effect;
		if ((effect.f & 32768) === 0 || effect.nodes.end === null) effect.nodes.end = hydrate_node;
		hydrate_next();
		return;
	}
	if (anchor === null) return;
	insert_before(anchor, dom);
}
var TEMPLATE_TAG;
var init_template = __esmMin((() => {
	init_constants();
	init_constants$1();
	init_state();
	init_runtime();
	init_hydration();
	init_operations();
	init_reconciler();
	TEMPLATE_TAG = IS_XHTML ? "template" : "TEMPLATE";
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/reactivity/create-subscriber.js
var init_create_subscriber = __esmMin((() => {
	init_runtime();
	init_effects();
	init_sources();
	init_tracing();
	init_task();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/boundary.js
var flags, boundaries_used, Boundary;
var init_boundary = __esmMin((() => {
	init_constants();
	init_constants$1();
	init_context();
	init_error_handling();
	init_effects();
	init_runtime();
	init_hydration();
	init_task();
	init_errors();
	init_warnings();
	init_batch();
	init_sources();
	init_tracing();
	init_create_subscriber();
	init_operations();
	init_status();
	init_state();
	init_flags();
	flags = EFFECT_TRANSPARENT | EFFECT_PRESERVED;
	boundaries_used = false;
	Boundary = class {
		/** @type {Boundary | null} */
		parent;
		is_pending = false;
		/**
		* API-level transformError transform function. Transforms errors before they reach the `failed` snippet.
		* Inherited from parent boundary, or defaults to identity.
		* @type {(error: unknown) => unknown}
		*/
		transform_error;
		/** @type {TemplateNode} */
		#anchor;
		/** @type {TemplateNode | null} */
		#hydrate_open = hydrating ? hydrate_node : null;
		/** @type {BoundaryProps} */
		#props;
		/** @type {((anchor: Node) => void)} */
		#children;
		/** @type {Effect} */
		#effect;
		/** @type {Effect | null} */
		#main_effect = null;
		/** @type {Effect | null} */
		#pending_effect = null;
		/** @type {Effect | null} */
		#failed_effect = null;
		/** @type {DocumentFragment | null} */
		#offscreen_fragment = null;
		/**
		* The number of pending async deriveds/expressions. Public so that `pending()` can
		* create the `effect_pending` source with the current count
		*/
		local_pending_count = 0;
		#pending_count_update_queued = false;
		/**
		* User effects created inside this boundary. They will run when the boundary is revealed
		* @type {Effect[]}
		*/
		#effects = [];
		/**
		* A source containing the number of pending async deriveds/expressions.
		* Only created if `$effect.pending()` is used inside the boundary,
		* otherwise updating the source results in needless `Batch.ensure()`
		* calls followed by no-op flushes. Created and cleared by `pending()` (outside the class, so
		* that `createSubscriber` is tree-shaken when `$effect.pending()` is unused)
		* @type {Source<number> | null}
		*/
		effect_pending = null;
		/**
		* Subscribes the current reaction to `effect_pending`. Created by `pending()` on first use
		* @type {(() => void) | null}
		*/
		effect_pending_subscriber = null;
		/**
		* @param {TemplateNode} node
		* @param {BoundaryProps} props
		* @param {((anchor: Node) => void)} children
		* @param {((error: unknown) => unknown) | undefined} [transform_error]
		*/
		constructor(node, props, children, transform_error) {
			this.#anchor = node;
			this.#props = props;
			this.#children = (anchor) => {
				var effect = active_effect;
				effect.b = this;
				effect.f |= 128;
				children(anchor);
			};
			this.parent = active_effect.b;
			this.transform_error = transform_error ?? this.parent?.transform_error ?? ((e) => e);
			this.#effect = block(() => {
				if (hydrating) {
					const comment_data = read_hydration_instruction(this.#hydrate_open);
					hydrate_next();
					if (comment_data.startsWith("[?")) {
						const serialized_error = JSON.parse(comment_data.slice(2));
						this.#hydrate_failed_content(serialized_error);
					} else this.#hydrate_resolved_content();
				} else this.#render();
			}, flags);
			if (hydrating) this.#anchor = hydrate_node;
		}
		#hydrate_resolved_content() {
			var was_hydrating = hydrating;
			try {
				this.#main_effect = branch(() => this.#children(this.#anchor));
			} catch (error) {
				if (was_hydrating) set_hydrating(true);
				this.error(error);
			}
		}
		/**
		* @param {unknown} error The deserialized error from the server's hydration comment
		*/
		#hydrate_failed_content(error) {
			const failed = this.#props.failed;
			const { reset, invoke_onerror } = this.#create_reset(error);
			queue_micro_task(invoke_onerror);
			if (!failed) return;
			this.#failed_effect = branch(() => {
				failed(this.#anchor, () => error, () => reset);
			});
		}
		/**
		* Creates the `reset` function for a failed boundary, along with a function
		* that invokes `onerror` with it (if provided)
		* @param {unknown} error
		* @returns {{ reset: () => void, invoke_onerror: () => void }}
		*/
		#create_reset(error) {
			var did_reset = false;
			var calling_on_error = false;
			const reset = () => {
				if (this.#is_destroyed()) return;
				if (did_reset) {
					svelte_boundary_reset_noop();
					return;
				}
				did_reset = true;
				if (calling_on_error) svelte_boundary_reset_onerror();
				if (this.#failed_effect !== null) pause_effect(this.#failed_effect, () => {
					this.#failed_effect = null;
				});
				this.#run(() => {
					this.#render();
				});
			};
			const invoke_onerror = () => {
				if (this.#is_destroyed()) return;
				try {
					calling_on_error = true;
					this.#props.onerror?.(error, reset);
					calling_on_error = false;
				} catch (err) {
					invoke_error_boundary(err, this.#effect && this.#effect.parent);
				}
			};
			return {
				reset,
				invoke_onerror
			};
		}
		#is_destroyed() {
			return (this.#effect.f & (DESTROYED | DESTROYING)) !== 0;
		}
		#hydrate_pending_content() {
			this.#props.pending;
		}
		#render() {
			try {
				this.local_pending_count = 0;
				this.#main_effect = branch(() => {
					this.#children(this.#anchor);
				});
				Batch.ensure();
			} catch (error) {
				this.error(error);
			}
		}
		/**
		* Defer an effect inside a pending boundary until the boundary resolves
		* @param {Effect} effect
		*/
		defer_effect(effect) {
			this.#effects.push(effect);
		}
		/**
		* @template T
		* @param {() => T} fn
		*/
		#run(fn) {
			var previous_effect = active_effect;
			var previous_reaction = active_reaction;
			var previous_ctx = component_context;
			set_active_effect(this.#effect);
			set_active_reaction(this.#effect);
			set_component_context(this.#effect.ctx);
			var previous_renderer = custom_renderers_flag ? push_renderer(this.#effect.r) : null;
			try {
				Batch.ensure();
				return fn();
			} finally {
				set_active_effect(previous_effect);
				set_active_reaction(previous_reaction);
				set_component_context(previous_ctx);
				if (custom_renderers_flag) pop_renderer(previous_renderer);
			}
		}
		/**
		* @param {Batch} batch
		*/
		is_ready(batch) {
			return batch.is_boundary_ready(this.#main_effect);
		}
		reveal() {
			this.is_pending = false;
			if (this.#pending_effect) pause_effect(this.#pending_effect, () => {
				this.#pending_effect = null;
			});
			if (this.#offscreen_fragment) {
				var previous_renderer = custom_renderers_flag ? push_renderer(this.#effect.r) : null;
				try {
					insert_before(this.#anchor, this.#offscreen_fragment);
					this.#offscreen_fragment = null;
				} finally {
					if (custom_renderers_flag) pop_renderer(previous_renderer);
				}
			}
		}
		/**
		* @param {Effect[]} queue
		*/
		queue_effects(queue) {
			for (const effect of this.#effects) {
				set_signal_status(effect, DIRTY);
				queue.push(effect);
			}
			this.#effects.length = 0;
		}
		/**
		* Update the source that powers `$effect.pending()` inside this boundary.
		* Do not call from inside the class
		* @param {1 | -1} d
		*/
		update_effect_pending(d) {}
		/** @param {unknown} error */
		error(error) {
			if (error === HYDRATION_ERROR) throw error;
			if (!boundaries_used || !this.#props.onerror && !this.#props.failed) throw error;
			this.#handle_error(error);
		}
		/**
		* @param {unknown} error
		*/
		#handle_error(error) {
			if (!boundaries_used) return;
			if (this.#main_effect) {
				destroy_effect(this.#main_effect);
				this.#main_effect = null;
			}
			if (this.#pending_effect) {
				destroy_effect(this.#pending_effect);
				this.#pending_effect = null;
			}
			if (this.#failed_effect) {
				destroy_effect(this.#failed_effect);
				this.#failed_effect = null;
			}
			if (hydrating) {
				set_hydrate_node(this.#hydrate_open);
				next();
				set_hydrate_node(skip_nodes());
			}
			let failed = this.#props.failed;
			/** @param {unknown} transformed_error */
			const handle_error_result = (transformed_error) => {
				if (this.#is_destroyed()) return;
				const { reset, invoke_onerror } = this.#create_reset(transformed_error);
				invoke_onerror();
				if (failed && !this.#is_destroyed()) this.#failed_effect = this.#run(() => {
					try {
						return branch(() => {
							var effect = active_effect;
							effect.b = this;
							effect.f |= 128;
							failed(this.#anchor, () => transformed_error, () => reset);
						});
					} catch (error) {
						invoke_error_boundary(error, this.#effect.parent);
						return null;
					}
				});
			};
			queue_micro_task(() => {
				if (this.#is_destroyed()) return;
				/** @type {unknown} */
				var result;
				try {
					result = this.transform_error(error);
				} catch (e) {
					invoke_error_boundary(e, this.#effect && this.#effect.parent);
					return;
				}
				if (result !== null && typeof result === "object" && typeof result.then === "function")
 /** @type {any} */ result.then(
					handle_error_result,
					/** @param {unknown} e */
					(e) => invoke_error_boundary(e, this.#effect && this.#effect.parent)
				);
				else handle_error_result(result);
			});
		}
	};
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/render.js
/**
* @param {Element} text
* @param {string} value
* @returns {void}
*/
function set_text(text, value) {
	var str = value == null ? "" : typeof value === "object" ? `${value}` : value;
	if (str !== (text[TEXT_CACHE] ??= get_node_value(text))) {
		/** @type {any} */ text[TEXT_CACHE] = str;
		set_node_value(text, `${str}`);
	}
}
/**
* Mounts a component to the given target and returns the exports and potentially the props (if compiled with `accessors: true`) of the component.
* Transitions will play during the initial render unless the `intro` option is set to `false`.
*
* @template {Record<string, any>} Props
* @template {Record<string, any>} Exports
* @template [Renderer=undefined]
* @param {ComponentType<SvelteComponent<Props>> | Component<Props, Exports, any>} component
* @param {MountOptions<Props, Renderer>} options
* @returns {Exports}
*/
function mount(component, options) {
	return _mount(component, options);
}
/**
* @template {Record<string, any>} Exports
* @param {ComponentType<SvelteComponent<any>> | Component<any>} Component
* @param {MountOptions<any, any> & { renderer?: Renderer }} options
* @returns {Exports}
*/
function _mount(Component, options) {
	if (custom_renderers_flag && options.renderer) {
		var previous_renderer = push_renderer(options.renderer);
		try {
			return _mount_inner(Component, options);
		} finally {
			pop_renderer(previous_renderer);
		}
	}
	return _mount_inner(Component, options);
}
/**
* @template {Record<string, any>} Exports
* @param {ComponentType<SvelteComponent<any>> | Component<any>} Component
* @param {MountOptions<any, any> & { renderer?: Renderer }} options
* @returns {Exports}
*/
function _mount_inner(Component, { target, anchor, props = {}, events, context, intro = true, transformError, renderer }) {
	/** @type {Exports} */
	var component = void 0;
	var unmount = component_root(() => {
		var anchor_node = anchor ?? append_child(target, create_anchor());
		new Boundary(anchor_node, { pending: () => {} }, (anchor_node) => {
			push({});
			var ctx = component_context;
			if (context) ctx.c = context;
			if (events)
 /** @type {any} */ props.$$events = events;
			if (hydrating) assign_nodes(anchor_node, null);
			should_intro = intro;
			component = Component(anchor_node, props) || mark_as_component();
			should_intro = true;
			if (hydrating) {
				/** @type {Effect & { nodes: EffectNodes }} */ active_effect.nodes.end = hydrate_node;
				if (hydrate_node === null || node_type(hydrate_node) !== 8 || get_node_value(hydrate_node) !== "]") {
					hydration_mismatch();
					throw HYDRATION_ERROR;
				}
			}
			pop();
		}, transformError);
		var stop_listening = renderer ? null : listen_to_delegated_events(target);
		return () => {
			stop_listening?.();
			if (anchor_node !== anchor) {
				var parent = get_parent_node(anchor_node);
				if (parent) remove_child(parent, anchor_node);
			}
		};
	});
	mounted_components.set(component, unmount);
	return component;
}
/**
* Unmounts a component that was previously mounted using `mount` or `hydrate`.
*
* Since 5.13.0, if `options.outro` is `true`, [transitions](https://svelte.dev/docs/svelte/transition) will play before the component is removed from the DOM.
*
* Returns a `Promise` that resolves after transitions have completed if `options.outro` is true, or immediately otherwise (prior to 5.13.0, returns `void`).
*
* ```js
* import { mount, unmount } from 'svelte';
* import App from './App.svelte';
*
* const app = mount(App, { target: document.body });
*
* // later...
* unmount(app, { outro: true });
* ```
* @param {Record<string, any>} component
* @param {{ outro?: boolean }} [options]
* @returns {Promise<void>}
*/
function unmount(component, options) {
	const fn = mounted_components.get(component);
	if (fn) {
		mounted_components.delete(component);
		return fn(options);
	}
	return Promise.resolve();
}
var should_intro, mounted_components;
var init_render = __esmMin((() => {
	init_esm_env();
	init_operations();
	init_constants$1();
	init_runtime();
	init_context();
	init_effects();
	init_hydration();
	init_events();
	init_warnings();
	init_errors();
	init_template();
	init_constants();
	init_boundary();
	init_state();
	init_flags();
	init_batch();
	mounted_components = /* @__PURE__ */ new WeakMap();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/shared/validate.js
var init_validate$1 = __esmMin((() => {
	init_utils$1();
	init_errors$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/branches.js
var BranchManager;
var init_branches = __esmMin((() => {
	init_batch();
	init_effects();
	init_constants();
	init_hydration();
	init_operations();
	init_esm_env();
	init_state();
	init_flags();
	BranchManager = class {
		/** @type {TemplateNode} */
		anchor;
		/** @type {Map<Batch, Key>} */
		#batches = /* @__PURE__ */ new Map();
		/**
		* Map of keys to effects that are currently rendered in the DOM.
		* These effects are visible and actively part of the document tree.
		* Example:
		* ```
		* {#if condition}
		* 	foo
		* {:else}
		* 	bar
		* {/if}
		* ```
		* Can result in the entries `true->Effect` and `false->Effect`
		* @type {Map<Key, Effect>}
		*/
		#onscreen = /* @__PURE__ */ new Map();
		/**
		* Similar to #onscreen with respect to the keys, but contains branches that are not yet
		* in the DOM, because their insertion is deferred.
		* @type {Map<Key, Branch>}
		*/
		#offscreen = /* @__PURE__ */ new Map();
		/**
		* Keys of effects that are currently outroing
		* @type {Set<Key>}
		*/
		#outroing = /* @__PURE__ */ new Set();
		/**
		* Whether to pause (i.e. outro) on change, or destroy immediately.
		* This is necessary for `<svelte:element>`
		*/
		#transition = true;
		/**
		* The renderer that was active when this BranchManager was created.
		* Needed so that #commit can push the correct renderer when doing DOM operations
		* outside of an effect context (e.g. as a batch commit callback).
		* @type {Renderer | null}
		*/
		#renderer = null;
		/**
		* @param {TemplateNode} anchor
		* @param {boolean} transition
		*/
		constructor(anchor, transition = true) {
			this.anchor = anchor;
			this.#transition = transition;
			this.#renderer = current_renderer;
		}
		/**
		* @param {Batch} batch
		*/
		#commit = (batch) => {
			if (!this.#batches.has(batch)) return;
			var previous_renderer = custom_renderers_flag ? push_renderer(this.#renderer) : null;
			try {
				var key = this.#batches.get(batch);
				var onscreen = this.#onscreen.get(key);
				if (onscreen) {
					resume_effect(onscreen);
					this.#outroing.delete(key);
				} else {
					var offscreen = this.#offscreen.get(key);
					if (offscreen) {
						resume_effect(offscreen.effect);
						this.#onscreen.set(key, offscreen.effect);
						this.#offscreen.delete(key);
						remove_node(get_last_child(offscreen.fragment));
						insert_before(this.anchor, offscreen.fragment);
						onscreen = offscreen.effect;
						onscreen.f &= ~EFFECT_OFFSCREEN;
					}
				}
				this.#discard(batch);
				for (const [k, effect] of this.#onscreen) {
					if (k === key || this.#outroing.has(k)) continue;
					const on_destroy = () => {
						if (Array.from(this.#batches.values()).includes(k)) {
							var fragment = create_fragment();
							move_effect(effect, fragment);
							append_child(fragment, create_anchor());
							this.#offscreen.set(k, {
								effect,
								fragment
							});
						} else destroy_effect(effect);
						this.#outroing.delete(k);
						this.#onscreen.delete(k);
					};
					if (this.#transition || !onscreen) {
						this.#outroing.add(k);
						pause_effect(effect, on_destroy, false);
					} else on_destroy();
				}
			} finally {
				if (custom_renderers_flag) pop_renderer(previous_renderer);
			}
		};
		/**
		* @param {Batch} batch
		*/
		#discard = (batch) => {
			for (const b of this.#batches.keys()) if (b === batch || !b.linked) this.#batches.delete(b);
			const keys = Array.from(this.#batches.values());
			for (const [k, branch] of this.#offscreen) if (!keys.includes(k)) {
				destroy_effect(branch.effect);
				this.#offscreen.delete(k);
			}
		};
		/**
		*
		* @param {any} key
		* @param {null | ((target: TemplateNode) => void)} fn
		*/
		ensure(key, fn) {
			var batch = current_batch;
			var defer = should_defer_append();
			if (fn && !this.#onscreen.has(key) && !this.#offscreen.has(key)) {
				if (defer) {
					var fragment = create_fragment();
					var target = create_anchor();
					append_child(fragment, target);
					var effect = branch(() => fn(target));
					effect.f |= EFFECT_OFFSCREEN;
					batch.unskip_new_effect(effect);
					this.#offscreen.set(key, {
						effect,
						fragment
					});
				} else this.#onscreen.set(key, branch(() => fn(this.anchor)));
			}
			this.#batches.set(batch, key);
			if (defer) {
				for (const [k, effect] of this.#onscreen) if (k === key) batch.unskip_effect(effect);
				else batch.skip_effect(effect);
				for (const [k, branch] of this.#offscreen) if (k === key) batch.unskip_effect(branch.effect);
				else batch.skip_effect(branch.effect);
				batch.oncommit(this.#commit);
				batch.ondiscard(this.#discard);
			} else {
				if (hydrating) this.anchor = hydrate_node;
				this.#commit(batch);
			}
		}
	};
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/elements.js
var init_elements = __esmMin((() => {
	init_constants();
	init_hydration();
	init_context();
	init_operations();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/custom-renderer/containers.js
/**
* Registers a crossing whose content (between `start` and `end`) was appended to `container`
* @param {unknown} container
* @param {Crossing} crossing
*/
function add_crossing(container, crossing) {
	var crossings = containers.get(container);
	if (crossings === void 0) {
		containers.set(container, [crossing]);
		return;
	}
	crossings.push(crossing);
	if (crossings.length === 2 && shared_containers++ === 0) set_before_effects(sync_shared_containers);
	if (!queued) {
		queued = true;
		queue_micro_task(() => {
			queued = false;
			sync_shared_containers();
		});
	}
}
/**
* @param {unknown} container
* @param {Crossing} crossing
*/
function remove_crossing(container, crossing) {
	var crossings = containers.get(container);
	crossings.splice(crossings.indexOf(crossing), 1);
	if (crossings.length === 1 && --shared_containers === 0) set_before_effects(null);
	if (crossings.length === 0) containers.delete(container);
}
/**
* Reorders the content of crossings that share a container to match the order of their host nodes,
* which can change without the crossings being recreated (e.g. in a keyed `{#each}` block)
*/
function sync_shared_containers() {
	do {
		var moved = false;
		for (var crossings of containers.values()) if (crossings.length > 1 && sync(crossings)) moved = true;
	} while (moved && shared_containers > 1);
}
/**
* @param {Crossing[]} crossings
* @returns {boolean} whether any content was moved
*/
function sync(crossings) {
	var host = crossings[0].host;
	for (var crossing of crossings) if (crossing.host !== host) return false;
	var previous_renderer = push_renderer(host);
	try {
		/** @type {Map<Crossing, TemplateNode[]>} */
		var paths = /* @__PURE__ */ new Map();
		/**
		* The crossings whose host nodes are in the same tree, by the root of that tree. Host nodes
		* can be in different trees (e.g. one is offscreen while an async batch is pending, or the
		* host renderer has several roots), in which case there's no order between them
		* @type {Map<TemplateNode, Crossing[]>}
		*/
		var trees = /* @__PURE__ */ new Map();
		for (crossing of crossings) {
			var nodes = path(crossing.host_node);
			var tree = trees.get(nodes[0]);
			if (tree === void 0) trees.set(nodes[0], tree = []);
			tree.push(crossing);
			paths.set(crossing, nodes);
		}
		for (tree of trees.values()) tree.sort((a, b) => compare(paths.get(a), paths.get(b)));
		var order = crossings.map((crossing) => {
			var root = paths.get(crossing)[0];
			return trees.get(root).shift();
		});
		if (order.every((crossing, index) => crossing === crossings[index])) return false;
	} finally {
		pop_renderer(previous_renderer);
	}
	previous_renderer = push_renderer(order[0].guest);
	try {
		for (var k = order.length - 2; k >= 0; k--) {
			var next = order[k + 1].start;
			if (/* @__PURE__ */ get_next_sibling(order[k].end) === next) continue;
			var node = order[k].start;
			while (node !== null) {
				var sibling = node === order[k].end ? null : /* @__PURE__ */ get_next_sibling(node);
				insert_before(next, node);
				node = sibling;
			}
		}
	} finally {
		pop_renderer(previous_renderer);
	}
	crossings.splice(0, crossings.length, ...order);
	return true;
}
/**
* The node and its ancestors, starting with the root (uses the current renderer)
* @param {TemplateNode} node
*/
function path(node) {
	/** @type {TemplateNode[]} */
	var nodes = [];
	for (var n = node; n !== null; n = get_parent_node(n)) {
		nodes.push(n);
		if (node_type(n) === 11) break;
	}
	return nodes.reverse();
}
/**
* Compares the positions of two nodes in the same tree, given their paths (uses the current renderer)
* @param {TemplateNode[]} a
* @param {TemplateNode[]} b
*/
function compare(a, b) {
	var i = 0;
	while (i < a.length && i < b.length && a[i] === b[i]) i++;
	if (i === a.length || i === b.length) return 0;
	for (var node = /* @__PURE__ */ get_next_sibling(a[i]); node !== null; node = /* @__PURE__ */ get_next_sibling(node)) if (node === b[i]) return -1;
	return 1;
}
var containers, shared_containers, queued;
var init_containers = __esmMin((() => {
	init_constants();
	init_operations();
	init_task();
	init_batch();
	init_state();
	containers = /* @__PURE__ */ new Map();
	shared_containers = 0;
	queued = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/custom-renderer/cross.js
/**
* Returns `true` if rendering content that belongs to `renderer` at the current
* position means crossing from one renderer into another (DOM is `null`)
* @param {Renderer | null} renderer
*/
function is_crossing(renderer) {
	return current_renderer !== renderer;
}
/**
* Renders content belonging to `renderer` inside content belonging to a different renderer.
*
* The crossing is represented in the host tree by a single host-owned node, so
* that the host can move and remove it like any other node without ever walking
* siblings that belong to another renderer. The guest content is rendered into a
* container owned by `renderer`, between two guest-owned markers.
*
* @template T
* @param {Renderer | null} renderer The renderer the content belongs to (`null` for DOM)
* @param {TemplateNode} anchor An anchor owned by the current (host) renderer
* @param {(anchor: TemplateNode) => T} render
* @returns {T}
*/
function cross(renderer, anchor, render) {
	var host = current_renderer;
	var parent = get_parent_node(anchor);
	/** @type {RendererConnection<unknown, unknown>} */
	var connection;
	if (renderer?.embed) connection = renderer.embed({
		host,
		parent,
		anchor
	});
	else if (host?.host) connection = host.host({
		guest: renderer,
		parent,
		anchor
	});
	else renderer_cannot_cross(renderer === null ? "the DOM" : "a custom renderer", host === null ? "the DOM" : render !== null ? "a different custom renderer" : "a custom renderer");
	var host_node = connection.node ?? create_anchor();
	insert_before(anchor, host_node);
	assign_nodes(host_node, host_node);
	/**
	* The guest-owned markers, set once they are both in the container
	* @type {TemplateNode | null}
	*/
	var start = null;
	/** @type {TemplateNode | null} */
	var end = null;
	/**
	* Stops listening for delegated events on a DOM container
	* @type {(() => void) | null}
	*/
	var stop_listening = null;
	/** @type {T} */
	var result;
	var previous_renderer = push_renderer(renderer);
	try {
		var first = create_anchor();
		var last = create_anchor();
		var container = connection.container;
		append_child(container, first);
		append_child(container, last);
		start = first;
		end = last;
		var crossing = {
			host,
			guest: renderer,
			host_node,
			start,
			end
		};
		add_crossing(container, crossing);
		if (renderer === null) stop_listening = listen_to_delegated_events(container);
		branch(() => {
			result = render(last);
		});
	} finally {
		pop_renderer(previous_renderer);
		teardown(() => {
			if (crossing !== void 0) remove_crossing(container, crossing);
			var previous_renderer = push_renderer(renderer);
			try {
				var node = start;
				while (node !== null) {
					var next = node === end ? null : /* @__PURE__ */ get_next_sibling(node);
					remove_node(node);
					node = next;
				}
			} finally {
				pop_renderer(previous_renderer);
			}
			stop_listening?.();
			connection.destroy?.();
		});
	}
	return result;
}
var init_cross = __esmMin((() => {
	init_effects();
	init_template();
	init_operations();
	init_events();
	init_errors();
	init_state();
	init_containers();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/snippet.js
/**
* @template {(node: TemplateNode, ...args: any[]) => void} SnippetFn
* @param {TemplateNode} node
* @param {() => SnippetFn | null | undefined} get_snippet
* @param {(() => any)[]} args
* @returns {void}
*/
function snippet(node, get_snippet, ...args) {
	var branches = new BranchManager(node);
	block(() => {
		const snippet = get_snippet() ?? null;
		branches.ensure(snippet, snippet && ((anchor) => snippet(anchor, ...args)));
	}, EFFECT_TRANSPARENT);
}
/**
* Wraps a snippet function so that it remembers which renderer it was compiled for
* (`null` for DOM). If it is rendered by a different renderer, the snippet content
* is rendered across a renderer boundary (see `cross`).
* @template {(...args: any[]) => any} T
* @param {Renderer | null} renderer
* @param {T} fn
* @returns {T}
*/
function renderer_snippet(renderer, fn) {
	var wrapped = ((anchor, ...args) => {
		if (is_crossing(renderer)) return cross(renderer, anchor, (anchor) => fn(anchor, ...args));
		return fn(anchor, ...args);
	});
	/** @type {any} */ wrapped.__renderer = renderer;
	return wrapped;
}
/**
* Validates that a snippet can be rendered by a custom renderer. Snippets compiled with
* custom renderer support know which renderer they belong to and can cross renderer
* boundaries; anything else (e.g. snippets from components compiled without the
* `experimental.customRenderer` option) can only be rendered by the DOM.
* @template {((...args: any[]) => void) | null | undefined} T
* @param {T} fn
* @returns {T}
*/
function validate_snippet_renderer(fn) {
	if (fn != null && !has_own_property.call(fn, "__renderer")) snippet_renderer_mismatch();
	return fn;
}
var init_snippet = __esmMin((() => {
	init_constants();
	init_effects();
	init_context();
	init_hydration();
	init_reconciler();
	init_template();
	init_errors();
	init_esm_env();
	init_operations();
	init_validate$1();
	init_branches();
	init_elements();
	init_state();
	init_cross();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/index-client.js
var init_index_client = __esmMin((() => {
	init_runtime();
	init_utils$2();
	init_client();
	init_errors();
	init_context();
	init_batch();
	init_hydratable();
	init_render();
	init_snippet();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/attachments/index.js
var init_attachments$1 = __esmMin((() => {
	init_each();
	init_index_client();
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/assign.js
var init_assign = __esmMin((() => {
	init_constants();
	init_utils$1();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/css.js
var init_css$1 = __esmMin((() => {
	init_operations();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/hmr.js
var init_hmr = __esmMin((() => {
	init_constants();
	init_hydration();
	init_effects();
	init_sources();
	init_render();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/ownership.js
var init_ownership = __esmMin((() => {
	init_utils$2();
	init_constants();
	init_context();
	init_utils$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/legacy.js
var init_legacy$1 = __esmMin((() => {
	init_errors();
	init_context();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/inspect.js
var init_inspect = __esmMin((() => {
	init_clone();
	init_effects();
	init_runtime();
	init_dev();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/async.js
var init_async = __esmMin((() => {
	init_async$1();
	init_runtime();
	init_hydration();
	init_template();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/validation.js
var init_validation = __esmMin((() => {
	init_state();
	init_errors();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/await.js
var init_await = __esmMin((() => {
	init_utils$2();
	init_effects();
	init_sources();
	init_hydration();
	init_task();
	init_operations();
	init_constants();
	init_context();
	init_batch();
	init_branches();
	init_async$1();
	init_runtime();
	init_error_handling();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/if.js
/**
* @param {TemplateNode} node
* @param {(branch: (fn: (anchor: Node) => void, key?: number | false) => void) => void} fn
* @param {boolean} [elseif] True if this is an `{:else if ...}` block rather than an `{#if ...}`, as that affects which transitions are considered 'local'
* @returns {void}
*/
function if_block(node, fn, elseif = false) {
	/** @type {TemplateNode | undefined} */
	var marker;
	if (hydrating) {
		marker = hydrate_node;
		hydrate_next();
	}
	var branches = new BranchManager(node);
	var flags = elseif ? EFFECT_TRANSPARENT : 0;
	/**
	* @param {number | false} key
	* @param {null | ((anchor: Node) => void)} fn
	*/
	function update_branch(key, fn) {
		if (hydrating) {
			var data = read_hydration_instruction(marker);
			if (key !== parseInt(data.substring(1))) {
				var anchor = skip_nodes();
				set_hydrate_node(anchor);
				branches.anchor = anchor;
				set_hydrating(false);
				branches.ensure(key, fn);
				set_hydrating(true);
				return;
			}
		}
		branches.ensure(key, fn);
	}
	block(() => {
		var has_branch = false;
		fn((fn, key = 0) => {
			has_branch = true;
			update_branch(key, fn);
		});
		if (!has_branch) update_branch(-1, null);
	}, flags);
}
var init_if = __esmMin((() => {
	init_constants();
	init_hydration();
	init_effects();
	init_branches();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/key.js
var init_key = __esmMin((() => {
	init_context();
	init_effects();
	init_hydration();
	init_branches();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/shared/attributes.js
/**
* @param {any} value
* @param {string | null} [hash]
* @param {Record<string, boolean>} [directives]
* @returns {string | null}
*/
function to_class(value, hash, directives) {
	var classname = value == null ? "" : "" + value;
	if (hash) classname = classname ? classname + " " + hash : hash;
	if (directives) {
		for (var key of Object.keys(directives)) if (directives[key]) classname = classname ? classname + " " + key : key;
		else if (classname.length) {
			var len = key.length;
			var a = 0;
			while ((a = classname.indexOf(key, a)) >= 0) {
				var b = a + len;
				if ((a === 0 || whitespace.includes(classname[a - 1])) && (b === classname.length || whitespace.includes(classname[b]))) classname = (a === 0 ? "" : classname.substring(0, a)) + classname.substring(b + 1);
				else a = b;
			}
		}
	}
	return classname === "" ? null : classname;
}
/**
*
* @param {Record<string,any>} styles
* @param {boolean} important
*/
function append_styles(styles, important = false) {
	var separator = important ? " !important;" : ";";
	var css = "";
	for (var key of Object.keys(styles)) {
		var value = styles[key];
		if (value != null && value !== "") css += " " + key + ": " + value + separator;
	}
	return css;
}
/**
* @param {string} name
* @returns {string}
*/
function to_css_name(name) {
	if (name[0] !== "-" || name[1] !== "-") return name.toLowerCase();
	return name;
}
/**
* @param {any} value
* @param {Record<string, any> | [Record<string, any>, Record<string, any>]} [styles]
* @returns {string | null}
*/
function to_style(value, styles) {
	if (styles) {
		var new_style = "";
		/** @type {Record<string,any> | undefined} */
		var normal_styles;
		/** @type {Record<string,any> | undefined} */
		var important_styles;
		if (Array.isArray(styles)) {
			normal_styles = styles[0];
			important_styles = styles[1];
		} else normal_styles = styles;
		if (value) {
			value = String(value).replaceAll(/\/\*.*?\*\//g, "").trim();
			/** @type {boolean | '"' | "'"} */
			var in_str = false;
			var in_apo = 0;
			var in_comment = false;
			var reserved_names = [];
			if (normal_styles) reserved_names.push(...Object.keys(normal_styles).map(to_css_name));
			if (important_styles) reserved_names.push(...Object.keys(important_styles).map(to_css_name));
			var start_index = 0;
			var name_index = -1;
			const len = value.length;
			for (var i = 0; i < len; i++) {
				var c = value[i];
				if (in_comment) {
					if (c === "/" && value[i - 1] === "*") in_comment = false;
				} else if (in_str) {
					if (in_str === c) in_str = false;
				} else if (c === "/" && value[i + 1] === "*") in_comment = true;
				else if (c === "\"" || c === "'") in_str = c;
				else if (c === "(") in_apo++;
				else if (c === ")") in_apo--;
				if (!in_comment && in_str === false && in_apo === 0) {
					if (c === ":" && name_index === -1) name_index = i;
					else if (c === ";" || i === len - 1) {
						if (name_index !== -1) {
							var name = to_css_name(value.substring(start_index, name_index).trim());
							if (!reserved_names.includes(name)) {
								if (c !== ";") i++;
								var property = value.substring(start_index, i).trim();
								new_style += " " + property + ";";
							}
						}
						start_index = i + 1;
						name_index = -1;
					}
				}
			}
		}
		if (normal_styles) new_style += append_styles(normal_styles);
		if (important_styles) new_style += append_styles(important_styles, true);
		new_style = new_style.trim();
		return new_style === "" ? null : new_style;
	}
	return value == null ? null : String(value);
}
var whitespace;
var init_attributes$1 = __esmMin((() => {
	init_utils$2();
	whitespace = [..." 	\n\r\f\xA0\v﻿"];
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/css-props.js
var init_css_props = __esmMin((() => {
	init_effects();
	init_hydration();
	init_operations();
	init_attributes$1();
	init_state();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/each.js
/**
* Pause multiple effects simultaneously, and coordinate their
* subsequent destruction. Used in each blocks
* @param {EachState} state
* @param {Effect[]} to_destroy
* @param {null | Node} controlled_anchor
*/
function pause_effects(state, to_destroy, controlled_anchor) {
	/** @type {Effect[]} */
	var done = [];
	var length = to_destroy.length;
	/** @type {EachOutroGroup} */
	var group;
	for (var i = 0; i < length; i++) {
		let effect = to_destroy[i];
		pause_effect(effect, () => {
			if (group) {
				group.pending.delete(effect);
				group.done.add(effect);
				if (group.pending.size === 0) {
					var groups = state.outrogroups;
					destroy_effects(state, array_from(group.done));
					groups.delete(group);
					if (groups.size === 0) state.outrogroups = null;
				}
			} else done.push(effect);
		}, false);
	}
	if (done.length === length) {
		var fast_path = controlled_anchor !== null && state.pending.size === 0;
		if (fast_path) {
			var anchor = controlled_anchor;
			var parent_node = get_parent_node(anchor);
			clear_text_content(parent_node);
			append_child(parent_node, anchor);
			state.items.clear();
		}
		destroy_effects(state, to_destroy, !fast_path);
	} else {
		group = {
			pending: new Set(to_destroy),
			done: new Set(done)
		};
		for (const effect of done) group.pending.delete(effect);
		(state.outrogroups ??= /* @__PURE__ */ new Set()).add(group);
	}
}
/**
* @param {EachState} state
* @returns {Set<Effect>}
*/
function selected_effects(state) {
	var selected = /* @__PURE__ */ new Set();
	for (const keys of state.pending.values()) for (const key of keys) selected.add(
		/** @type {EachItem} */
		state.items.get(key).e
	);
	return selected;
}
/**
* @param {EachState} state
* @param {Effect[]} to_destroy
* @param {boolean} remove_dom
*/
function destroy_effects(state, to_destroy, remove_dom = true) {
	var preserved_effects = state.pending.size > 0 ? selected_effects(state) : void 0;
	for (var i = 0; i < to_destroy.length; i++) {
		var e = to_destroy[i];
		if (preserved_effects?.has(e)) {
			e.f |= EFFECT_OFFSCREEN;
			move_effect(e, create_fragment());
			if (e !== state.effect.last) {
				link(state, e.prev, e.next);
				link(state, state.effect.last, e);
				link(state, e, null);
			}
		} else destroy_effect(to_destroy[i], remove_dom);
	}
}
/**
* Whether the item is outroing, i.e. `pause_effects` destroys it (or keeps it offscreen) once its outro is done
* @param {EachState} state
* @param {Effect} effect
*/
function is_outroing(state, effect) {
	if (state.outrogroups !== null) {
		for (const group of state.outrogroups) if (group.pending.has(effect) || group.done.has(effect)) return true;
	}
	return false;
}
/**
* Returns an anchor node suitable for offscreen rendering.
* When a custom renderer is active, the anchor must have a parent
* (so that `getParent()` works), so we place the text node inside
* a fragment. The result is cached just like the non-renderer path.
* @returns {TemplateNode}
*/
function get_offscreen_anchor() {
	var cached = offscreen_anchors.get(current_renderer ?? dom_weak_key);
	if (cached) return cached;
	var offscreen_anchor = create_anchor();
	if (current_renderer) append_child(create_fragment(), offscreen_anchor);
	offscreen_anchors.set(current_renderer ?? dom_weak_key, offscreen_anchor);
	return offscreen_anchor;
}
/**
* @template V
* @param {Element | Comment} node The next sibling node, or the parent node if this is a 'controlled' block
* @param {number} flags
* @param {() => V[]} get_collection
* @param {(value: V, index: number) => any} get_key
* @param {(anchor: Node, item: MaybeSource<V>, index: MaybeSource<number>) => void} render_fn
* @param {null | ((anchor: Node) => void)} fallback_fn
* @returns {void}
*/
function each$1(node, flags, get_collection, get_key, render_fn, fallback_fn = null) {
	var anchor = node;
	/** @type {Map<any, EachItem>} */
	var items = /* @__PURE__ */ new Map();
	var is_controlled = (flags & 4) !== 0;
	var renderer = current_renderer;
	if (is_controlled) {
		var parent_node = node;
		anchor = hydrating ? set_hydrate_node(/* @__PURE__ */ get_first_child(parent_node)) : append_child(parent_node, create_anchor());
	}
	if (hydrating) hydrate_next();
	/** @type {Effect | null} */
	var fallback = null;
	var each_array = /* @__PURE__ */ derived_safe_equal(() => {
		var collection = get_collection();
		return is_array(collection) ? collection : collection == null ? [] : array_from(collection);
	});
	/** @type {Map<Batch, Set<any>>} */
	var pending = /* @__PURE__ */ new Map();
	var first_run = true;
	/**
	* @param {Batch} batch
	*/
	function commit(batch) {
		if ((state.effect.f & 16384) !== 0) return;
		var previous_renderer = custom_renderers_flag ? push_renderer(renderer) : null;
		try {
			state.pending.delete(batch);
			var array = get(each_array);
			state.fallback = fallback;
			reconcile(state, array, anchor, flags, get_key);
			if (fallback !== null) {
				if (array.length === 0) {
					if ((fallback.f & 33554432) === 0) resume_effect(fallback);
					else {
						fallback.f ^= EFFECT_OFFSCREEN;
						move(fallback, null, anchor);
					}
				} else pause_effect(fallback, () => {
					fallback = null;
				});
			}
		} finally {
			if (custom_renderers_flag) pop_renderer(previous_renderer);
		}
		destroy_unselected();
	}
	/**
	* @param {Batch} batch
	*/
	function discard(batch) {
		state.pending.delete(batch);
		if ((state.effect.f & 16384) === 0) destroy_unselected();
	}
	/**
	* Destroys the offscreen items that no pending batch selects anymore. Offscreen items only exist
	* for the batches that select them: they were created in their view, or kept for them when a
	* commit removed them (see `destroy_effects`). A batch stops selecting an item when it's discarded,
	* or when its block runs again without it. `reconcile` doesn't destroy such an item if it was kept,
	* as kept items are paused, and it leaves paused items alone (taking them to be outroing)
	*/
	function destroy_unselected() {
		/** @type {Set<Effect> | undefined} */
		var selected;
		var effect = state.effect.last;
		while (effect !== null) {
			var prev = effect.prev;
			if ((effect.f & 32) !== 0 && effect !== fallback) {
				if ((effect.f & 33554432) === 0) break;
				selected ??= selected_effects(state);
				if (!selected.has(effect) && !is_outroing(state, effect)) destroy_effect(effect);
			}
			effect = prev;
		}
	}
	/** @type {EachState} */
	var state = {
		effect: block(() => {
			var array = get(each_array);
			var length = array.length;
			/** `true` if there was a hydration mismatch. Needs to be a `let` or else it isn't treeshaken out */
			let mismatch = false;
			if (hydrating) {
				if (read_hydration_instruction(anchor) === "[!" !== (length === 0)) {
					anchor = skip_nodes();
					set_hydrate_node(anchor);
					set_hydrating(false);
					mismatch = true;
				}
			}
			var keys = /* @__PURE__ */ new Set();
			var batch = current_batch;
			var defer = should_defer_append();
			for (var index = 0; index < length; index += 1) {
				if (hydrating && node_type(hydrate_node) === 8 && get_node_value(hydrate_node) === "]") {
					anchor = hydrate_node;
					mismatch = true;
					set_hydrating(false);
				}
				var value = array[index];
				var key = get_key(value, index);
				var item = first_run ? null : items.get(key);
				if (item) {
					if (item.v) internal_set(item.v, value);
					if (item.i) internal_set(item.i, index);
					if (defer) batch.unskip_effect(item.e);
				} else {
					item = create_item(items, first_run ? anchor : get_offscreen_anchor(), value, key, index, render_fn, flags, get_collection);
					if (!first_run) {
						item.e.f |= EFFECT_OFFSCREEN;
						if (defer) batch.unskip_new_effect(item.e);
					}
					items.set(key, item);
				}
				keys.add(key);
			}
			if (length === 0 && fallback_fn && !fallback) {
				if (first_run) fallback = branch(() => fallback_fn(anchor));
				else {
					fallback = branch(() => fallback_fn(get_offscreen_anchor()));
					fallback.f |= EFFECT_OFFSCREEN;
					if (defer) batch.unskip_new_effect(fallback);
				}
			}
			if (defer && fallback !== null) {
				if (length === 0) batch.unskip_effect(fallback);
				else batch.skip_effect(fallback);
			}
			if (length > keys.size) each_key_duplicate("", "", "");
			if (hydrating && length > 0) set_hydrate_node(skip_nodes());
			if (!first_run) {
				pending.set(batch, keys);
				if (defer) {
					for (const [key, item] of items) if (!keys.has(key)) batch.skip_effect(item.e);
					batch.oncommit(commit);
					batch.ondiscard(discard);
				} else commit(batch);
			}
			if (mismatch) set_hydrating(true);
			get(each_array);
		}),
		flags,
		items,
		pending,
		outrogroups: null,
		fallback
	};
	first_run = false;
	if (hydrating) anchor = hydrate_node;
}
/**
* Skip past any non-branch effects (which could be created with `createSubscriber`, for example) to find the next branch effect
* @param {Effect | null} effect
* @returns {Effect | null}
*/
function skip_to_branch(effect) {
	while (effect !== null && (effect.f & 32) === 0) effect = effect.next;
	return effect;
}
/**
* Add, remove, or reorder items output by an each block as its input changes
* @template V
* @param {EachState} state
* @param {Array<V>} array
* @param {Element | Comment | Text} anchor
* @param {number} flags
* @param {(value: V, index: number) => any} get_key
* @returns {void}
*/
function reconcile(state, array, anchor, flags, get_key) {
	var is_animated = (flags & 8) !== 0;
	var length = array.length;
	var items = state.items;
	var current = skip_to_branch(state.effect.first);
	/** @type {undefined | Set<Effect>} */
	var seen;
	/** @type {Effect | null} */
	var prev = null;
	/** @type {undefined | Set<Effect>} */
	var to_animate;
	/** @type {Effect[]} */
	var matched = [];
	/** @type {Effect[]} */
	var stashed = [];
	/** @type {V} */
	var value;
	/** @type {any} */
	var key;
	/** @type {Effect | undefined} */
	var effect;
	/** @type {number} */
	var i;
	if (is_animated) for (i = 0; i < length; i += 1) {
		value = array[i];
		key = get_key(value, i);
		effect = items.get(key).e;
		if ((effect.f & 33554432) === 0) {
			effect.nodes?.a?.measure();
			(to_animate ??= /* @__PURE__ */ new Set()).add(effect);
		}
	}
	for (i = 0; i < length; i += 1) {
		value = array[i];
		key = get_key(value, i);
		effect = items.get(key).e;
		if (state.outrogroups !== null) for (const group of state.outrogroups) {
			group.pending.delete(effect);
			group.done.delete(effect);
		}
		if ((effect.f & 8192) !== 0) {
			resume_effect(effect);
			if (is_animated) {
				effect.nodes?.a?.unfix();
				(to_animate ??= /* @__PURE__ */ new Set()).delete(effect);
			}
		}
		if ((effect.f & 33554432) !== 0) {
			effect.f ^= EFFECT_OFFSCREEN;
			if (effect === current) move(effect, null, anchor);
			else {
				var next = prev ? prev.next : current;
				if (effect === state.effect.last) state.effect.last = effect.prev;
				if (effect.prev) effect.prev.next = effect.next;
				if (effect.next) effect.next.prev = effect.prev;
				link(state, prev, effect);
				link(state, effect, next);
				move(effect, next, anchor);
				prev = effect;
				matched = [];
				stashed = [];
				current = skip_to_branch(prev.next);
				continue;
			}
		}
		if (effect !== current) {
			if (seen !== void 0 && seen.has(effect)) {
				if (matched.length < stashed.length) {
					var start = stashed[0];
					var j;
					prev = start.prev;
					var a = matched[0];
					var b = matched[matched.length - 1];
					for (j = 0; j < matched.length; j += 1) move(matched[j], start, anchor);
					for (j = 0; j < stashed.length; j += 1) seen.delete(stashed[j]);
					link(state, a.prev, b.next);
					link(state, prev, a);
					link(state, b, start);
					current = start;
					prev = b;
					i -= 1;
					matched = [];
					stashed = [];
				} else {
					seen.delete(effect);
					move(effect, current, anchor);
					link(state, effect.prev, effect.next);
					link(state, effect, prev === null ? state.effect.first : prev.next);
					link(state, prev, effect);
					prev = effect;
				}
				continue;
			}
			matched = [];
			stashed = [];
			while (current !== null && current !== effect) {
				(seen ??= /* @__PURE__ */ new Set()).add(current);
				stashed.push(current);
				current = skip_to_branch(current.next);
			}
			if (current === null) continue;
		}
		if ((effect.f & 33554432) === 0) matched.push(effect);
		prev = effect;
		current = skip_to_branch(effect.next);
	}
	if (state.outrogroups !== null) {
		for (const group of state.outrogroups) if (group.pending.size === 0) {
			destroy_effects(state, array_from(group.done));
			state.outrogroups?.delete(group);
		}
		if (state.outrogroups.size === 0) state.outrogroups = null;
	}
	if (current !== null || seen !== void 0) {
		/** @type {Effect[]} */
		var to_destroy = [];
		if (seen !== void 0) {
			for (effect of seen) if ((effect.f & 8192) === 0) to_destroy.push(effect);
		}
		while (current !== null) {
			if ((current.f & 8192) === 0 && current !== state.fallback) to_destroy.push(current);
			current = skip_to_branch(current.next);
		}
		var destroy_length = to_destroy.length;
		if (destroy_length > 0) {
			var controlled_anchor = (flags & 4) !== 0 && length === 0 ? anchor : null;
			if (is_animated) {
				for (i = 0; i < destroy_length; i += 1) {
					var am = to_destroy[i].nodes?.a;
					am?.measure();
					am?.capture_size();
				}
				for (i = 0; i < destroy_length; i += 1) to_destroy[i].nodes?.a?.set_position();
				for (i = 0; i < destroy_length; i += 1) to_destroy[i].nodes?.a?.set_transform();
			}
			pause_effects(state, to_destroy, controlled_anchor);
		}
	}
	if (is_animated) queue_micro_task(() => {
		if (to_animate === void 0) return;
		for (effect of to_animate) effect.nodes?.a?.apply();
	});
}
/**
* @template V
* @param {Map<any, EachItem>} items
* @param {Node} anchor
* @param {V} value
* @param {unknown} key
* @param {number} index
* @param {(anchor: Node, item: MaybeSource<V>, index: MaybeSource<number>, collection: () => V[]) => void} render_fn
* @param {number} flags
* @param {() => V[]} get_collection
* @returns {EachItem}
*/
function create_item(items, anchor, value, key, index, render_fn, flags, get_collection) {
	var v = (flags & 1) !== 0 ? (flags & 16) === 0 ? /* @__PURE__ */ mutable_source(value, false, false) : source(value) : null;
	var i = (flags & 2) !== 0 ? source(index) : null;
	return {
		v,
		i,
		e: branch(() => {
			render_fn(anchor, v ?? value, i ?? index, get_collection);
			return () => {
				items.delete(key);
			};
		})
	};
}
/**
* @param {Effect} effect
* @param {Effect | null} next
* @param {Text | Element | Comment} anchor
*/
function move(effect, next, anchor) {
	if (!effect.nodes) return;
	var node = effect.nodes.start;
	var end = effect.nodes.end;
	var dest = next && (next.f & 33554432) === 0 ? next.nodes.start : anchor;
	while (node !== null) {
		var next_node = /* @__PURE__ */ get_next_sibling(node);
		insert_before(dest, node);
		if (node === end) return;
		node = next_node;
	}
}
/**
* @param {EachState} state
* @param {Effect | null} prev
* @param {Effect | null} next
*/
function link(state, prev, next) {
	if (prev === null) state.effect.first = next;
	else prev.next = next;
	if (next === null) state.effect.last = prev;
	else next.prev = prev;
}
var offscreen_anchors, dom_weak_key;
var init_each$1 = __esmMin((() => {
	init_constants$1();
	init_hydration();
	init_operations();
	init_effects();
	init_sources();
	init_utils$2();
	init_constants();
	init_task();
	init_runtime();
	init_esm_env();
	init_deriveds();
	init_batch();
	init_errors();
	init_tracing();
	init_state();
	init_flags();
	offscreen_anchors = /* @__PURE__ */ new WeakMap();
	dom_weak_key = {};
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/html.js
var init_html = __esmMin((() => {
	init_effects();
	init_hydration();
	init_template();
	init_utils$1();
	init_context();
	init_operations();
	init_runtime();
	init_constants();
	init_elements();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/slot.js
var init_slot = __esmMin((() => {
	init_elements();
	init_hydration();
	init_operations();
	init_template();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/svelte-component.js
/**
* @template P
* @template {(props: P) => void} C
* @param {TemplateNode} node
* @param {() => C} get_component
* @param {(anchor: TemplateNode, component: C) => Dom | void} render_fn
* @returns {void}
*/
function component(node, get_component, render_fn) {
	/** @type {TemplateNode | undefined} */
	var hydration_start_node;
	if (hydrating) {
		hydration_start_node = hydrate_node;
		hydrate_next();
	}
	var branches = new BranchManager(node);
	block(() => {
		var component = get_component() ?? null;
		if (hydrating) {
			if (read_hydration_instruction(hydration_start_node) === "[" !== (component !== null)) {
				var anchor = skip_nodes();
				set_hydrate_node(anchor);
				branches.anchor = anchor;
				set_hydrating(false);
				branches.ensure(component, component && ((target) => render_fn(target, component)));
				set_hydrating(true);
				return;
			}
		}
		branches.ensure(component, component && ((target) => render_fn(target, component)));
	}, EFFECT_TRANSPARENT);
}
var init_svelte_component = __esmMin((() => {
	init_constants();
	init_effects();
	init_hydration();
	init_branches();
	init_constants$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/timing.js
var init_timing = __esmMin((() => {
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/loop.js
var init_loop = __esmMin((() => {
	init_timing();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/transitions.js
var init_transitions = __esmMin((() => {
	init_utils$2();
	init_effects();
	init_runtime();
	init_loop();
	init_render();
	init_constants();
	init_task();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/svelte-element.js
var init_svelte_element = __esmMin((() => {
	init_hydration();
	init_operations();
	init_effects();
	init_render();
	init_runtime();
	init_context();
	init_constants();
	init_template();
	init_utils$1();
	init_branches();
	init_transitions();
	init_elements();
	init_state();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/blocks/svelte-head.js
var init_svelte_head = __esmMin((() => {
	init_hydration();
	init_operations();
	init_effects();
	init_constants();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/css.js
var init_css = __esmMin((() => {
	init_css$1();
	init_effects();
	init_operations();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/actions.js
/**
* @template P
* @param {Element} dom
* @param {(dom: Element, value?: P) => ActionPayload<P>} action
* @param {() => P} [get_value]
* @returns {void}
*/
function action(dom, action, get_value) {
	effect(() => {
		var payload = untrack(() => action(dom, get_value?.()) || {});
		if (get_value && payload?.update) {
			var inited = false;
			/** @type {P} */
			var prev = {};
			render_effect(() => {
				var value = get_value();
				deep_read_state(value);
				if (inited && safe_not_equal(prev, value)) {
					prev = value;
					/** @type {Function} */ payload.update(value);
				}
			});
			inited = true;
		}
		if (payload?.destroy) return () => payload.destroy();
	});
}
var init_actions = __esmMin((() => {
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/attachments.js
var init_attachments = __esmMin((() => {
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/class.js
/**
* @param {Element} dom
* @param {boolean | number} is_html
* @param {string | null} value
* @param {string} [hash]
* @param {Record<string, any>} [prev_classes]
* @param {Record<string, any>} [next_classes]
* @returns {Record<string, boolean> | undefined}
*/
function set_class(dom, is_html, value, hash, prev_classes, next_classes) {
	var prev = dom[CLASS_CACHE];
	if (hydrating || prev !== value || prev === void 0 || custom_renderers_flag && current_renderer !== null) {
		var next_class_name = to_class(value, hash, next_classes);
		if (!hydrating || next_class_name !== get_attribute(dom, "class")) {
			if (next_class_name == null) remove_attribute(dom, "class");
			else if (is_html) dom.className = next_class_name;
			else set_attribute$1(dom, "class", next_class_name);
		}
		/** @type {any} */ dom[CLASS_CACHE] = value;
	} else if (next_classes && prev_classes !== next_classes) for (var key in next_classes) {
		var is_present = !!next_classes[key];
		if (prev_classes == null || is_present !== !!prev_classes[key]) class_list_toggle(dom, key, is_present);
	}
	return next_classes;
}
var init_class = __esmMin((() => {
	init_attributes$1();
	init_flags();
	init_state();
	init_constants();
	init_hydration();
	init_operations();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/style.js
/**
* @param {Element & ElementCSSInlineStyle} dom
* @param {Record<string, any>} prev
* @param {Record<string, any>} next
* @param {string} [priority]
*/
function update_styles(dom, prev = {}, next, priority) {
	for (var key in next) {
		var value = next[key];
		if (prev[key] !== value) {
			if (next[key] == null) style_remove_property(dom, key);
			else style_set_property(dom, key, value, priority);
		}
	}
}
/**
* @param {Element & ElementCSSInlineStyle} dom
* @param {string | null} value
* @param {Record<string, any> | [Record<string, any>, Record<string, any>]} [prev_styles]
* @param {Record<string, any> | [Record<string, any>, Record<string, any>]} [next_styles]
*/
function set_style(dom, value, prev_styles, next_styles) {
	var prev = dom[STYLE_CACHE];
	if (hydrating || prev !== value || custom_renderers_flag && current_renderer !== null) {
		var next_style_attr = to_style(value, next_styles);
		if (!hydrating || next_style_attr !== get_attribute(dom, "style")) {
			if (next_style_attr == null) remove_attribute(dom, "style");
			else set_css_text(dom, next_style_attr);
		}
		/** @type {any} */ dom[STYLE_CACHE] = value;
	} else if (next_styles) {
		if (Array.isArray(next_styles)) {
			update_styles(dom, prev_styles?.[0], next_styles[0]);
			update_styles(dom, prev_styles?.[1], next_styles[1], "important");
		} else update_styles(dom, prev_styles, next_styles);
	}
	return next_styles;
}
var init_style = __esmMin((() => {
	init_attributes$1();
	init_flags();
	init_state();
	init_constants();
	init_hydration();
	init_operations();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/select.js
var init_select$1 = __esmMin((() => {
	init_effects();
	init_shared$1();
	init_proxy();
	init_utils$2();
	init_batch();
	init_operations();
	init_state();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/attributes.js
/**
* The value/checked attribute in the template actually corresponds to the defaultValue property, so we need
* to remove it upon hydration to avoid a bug when someone resets the form value.
* @param {HTMLInputElement} input
* @returns {void}
*/
function remove_input_defaults(input) {
	if (!hydrating) return;
	var already_removed = false;
	var remove_defaults = () => {
		if (already_removed) return;
		already_removed = true;
		if (has_attribute(input, "value")) {
			var value = input.value;
			set_attribute(input, "value", null);
			input.value = value;
		}
		if (has_attribute(input, "checked")) {
			var checked = input.checked;
			set_attribute(input, "checked", null);
			input.checked = checked;
		}
	};
	/** @type {any} */ input[FORM_RESET_HANDLER] = remove_defaults;
	queue_micro_task(remove_defaults);
	add_form_reset_listener();
}
/**
* @param {Element} element
* @param {any} value
*/
function set_value(element, value) {
	var attributes = get_attributes(element);
	if (attributes.value === (attributes.value = value ?? void 0) || current_renderer == null && typeof value === "string" && element.value === value) return;
	set_element_value(element, value);
}
/**
* @param {Element} element
* @param {boolean} checked
*/
function set_checked(element, checked) {
	var attributes = get_attributes(element);
	if (attributes.checked === (attributes.checked = checked ?? void 0)) return;
	set_element_checked(element, checked);
}
/**
* @param {Element} element
* @param {string} attribute
* @param {string | null} value
* @param {boolean} [skip_warning]
*/
function set_attribute(element, attribute, value, skip_warning) {
	var attributes = get_attributes(element);
	if (hydrating) {
		attributes[attribute] = get_attribute(element, attribute);
		if (attribute === "src" || attribute === "srcset" || attribute === "href" && node_name(element) === LINK_TAG) {
			if (!skip_warning);
			return;
		}
	}
	var previous = attributes[attribute];
	if (previous === (attributes[attribute] = value)) return;
	if (value == null) remove_attribute(element, attribute);
	else if (typeof value !== "string" && get_setters(element).has(attribute)) element[attribute] = value;
	else if (!(hydrating && (typeof value === "number" || typeof value === "boolean") && previous === String(value))) set_attribute$1(element, attribute, value);
}
/**
*
* @param {Element} element
*/
function get_attributes(element) {
	return element[ATTRIBUTES_CACHE] ??= {
		[IS_CUSTOM_ELEMENT]: node_name(element).includes("-"),
		[IS_HTML]: current_renderer == null && element.namespaceURI === "http://www.w3.org/1999/xhtml"
	};
}
/** @param {Element} element */
function get_setters(element) {
	if (current_renderer) return empty_setters;
	var is = get_attribute(element, "is");
	var cache_key = is || node_name(element);
	var setters = setters_cache.get(cache_key);
	if (setters) return setters;
	setters = /* @__PURE__ */ new Set();
	if (!customElements || !(is || cache_key.includes("-")) || customElements.get(is || cache_key.toLowerCase())) setters_cache.set(cache_key, setters);
	var descriptors;
	var proto = element;
	var element_proto = Element.prototype;
	while (element_proto !== proto) {
		descriptors = get_descriptors(proto);
		for (var key in descriptors) if (descriptors[key].set && key !== "innerHTML" && key !== "textContent" && key !== "innerText") setters.add(key);
		proto = get_prototype_of(proto);
	}
	return setters;
}
var IS_CUSTOM_ELEMENT, IS_HTML, LINK_TAG, setters_cache, empty_setters;
var init_attributes = __esmMin((() => {
	init_esm_env();
	init_hydration();
	init_utils$2();
	init_events();
	init_misc$1();
	init_warnings();
	init_constants();
	init_task();
	init_utils$1();
	init_runtime();
	init_attachments();
	init_attributes$1();
	init_class();
	init_style();
	init_constants$1();
	init_effects();
	init_select$1();
	init_async$1();
	init_operations();
	init_state();
	IS_CUSTOM_ELEMENT = Symbol("is custom element");
	IS_HTML = Symbol("is html");
	LINK_TAG = IS_XHTML ? "link" : "LINK";
	setters_cache = /* @__PURE__ */ new Map();
	empty_setters = /* @__PURE__ */ new Set();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/customizable-select.js
var init_customizable_select = __esmMin((() => {
	init_hydration();
	init_operations();
	init_reconciler();
	init_attachments();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/document.js
var init_document = __esmMin((() => {
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/input.js
var init_input = __esmMin((() => {
	init_effects();
	init_shared$1();
	init_errors();
	init_proxy();
	init_task();
	init_hydration();
	init_runtime();
	init_batch();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/media.js
var init_media = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/navigator.js
var init_navigator = __esmMin((() => {
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/props.js
var init_props$1 = __esmMin((() => {
	init_effects();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/size.js
var init_size = __esmMin((() => {
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/this.js
/**
* @param {any} bound_value
* @param {Element} element_or_component
* @returns {boolean}
*/
function is_bound_this(bound_value, element_or_component) {
	return bound_value === element_or_component || bound_value?.[STATE_SYMBOL] === element_or_component;
}
/**
* @param {any} element_or_component
* @param {(value: unknown, ...parts: unknown[]) => void} update
* @param {(...parts: unknown[]) => unknown} get_value
* @param {() => unknown[]} [get_parts] Set if the this binding is used inside an each block,
* 										returns all the parts of the each block context that are used in the expression
* @returns {void}
*/
function bind_this(element_or_component = mark_as_component(), update, get_value, get_parts) {
	var component_effect = component_context.r;
	var parent = active_effect;
	effect(() => {
		/** @type {unknown[]} */
		var old_parts;
		/** @type {unknown[]} */
		var parts;
		render_effect(() => {
			old_parts = parts;
			parts = get_parts?.() || [];
			untrack(() => {
				if (!is_bound_this(get_value(...parts), element_or_component)) {
					update(element_or_component, ...parts);
					if (old_parts && is_bound_this(get_value(...old_parts), element_or_component)) update(null, ...old_parts);
				}
			});
		});
		return () => {
			let p = parent;
			while (p !== component_effect && p.parent !== null && p.parent.f & 33554432) p = p.parent;
			const teardown = () => {
				if (parts && is_bound_this(get_value(...parts), element_or_component)) update(null, ...parts);
			};
			const original_teardown = p.teardown;
			p.teardown = () => {
				teardown();
				original_teardown?.();
			};
		};
	});
	return element_or_component;
}
var init_this = __esmMin((() => {
	init_constants();
	init_context();
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/universal.js
var init_universal = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/elements/bindings/window.js
var init_window = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/legacy/event-modifiers.js
var init_event_modifiers = __esmMin((() => {
	init_utils$2();
	init_effects();
	init_events();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/legacy/lifecycle.js
/**
* Legacy-mode only: Call `onMount` callbacks and set up `beforeUpdate`/`afterUpdate` effects
* @param {boolean} [immutable]
*/
function init(immutable = false) {
	const context = component_context;
	const callbacks = context.l.u;
	if (!callbacks) return;
	let props = () => deep_read_state(context.s);
	if (immutable) {
		let version = 0;
		let prev = {};
		const d = /* @__PURE__ */ derived(() => {
			let changed = false;
			const props = context.s;
			for (const key in props) if (props[key] !== prev[key]) {
				prev[key] = props[key];
				changed = true;
			}
			if (changed) version++;
			return version;
		});
		props = () => get(d);
	}
	if (callbacks.b.length) user_pre_effect(() => {
		observe_all(context, props);
		run_all(callbacks.b);
	});
	user_effect(() => {
		const fns = untrack(() => callbacks.m.map(run));
		return () => {
			for (const fn of fns) if (typeof fn === "function") fn();
		};
	});
	if (callbacks.a.length) user_effect(() => {
		observe_all(context, props);
		run_all(callbacks.a);
	});
}
/**
* Invoke the getter of all signals associated with a component
* so they can be registered to the effect this function is called in.
* @param {ComponentContextLegacy} context
* @param {(() => void)} props
*/
function observe_all(context, props) {
	if (context.l.s) for (const signal of context.l.s) get(signal);
	props();
}
var init_lifecycle = __esmMin((() => {
	init_utils$2();
	init_context();
	init_deriveds();
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dom/legacy/misc.js
var init_misc = __esmMin((() => {
	init_sources();
	init_runtime();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/store/utils.js
var init_utils = __esmMin((() => {
	init_runtime();
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/store/shared/index.js
var init_shared = __esmMin((() => {
	init_utils$2();
	init_utils();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/store.js
/**
* Returns a tuple that indicates whether `fn()` reads a prop that is a store binding.
* Used to prevent `binding_property_non_reactive` validation false positives and
* ensure that these props are treated as mutable even in runes mode
* @template T
* @param {() => T} fn
* @returns {[T, boolean]}
*/
function capture_store_binding(fn) {
	var previous_is_store_binding = is_store_binding;
	try {
		is_store_binding = false;
		return [fn(), is_store_binding];
	} finally {
		is_store_binding = previous_is_store_binding;
	}
}
var is_store_binding;
var init_store = __esmMin((() => {
	init_utils();
	init_shared();
	init_utils$2();
	init_runtime();
	init_effects();
	init_sources();
	is_store_binding = false;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/reactivity/props.js
/**
* This function is responsible for synchronizing a possibly bound prop with the inner component state.
* It is used whenever the compiler sees that the component writes to the prop, or when it has a default prop_value.
* @template V
* @param {Record<string, unknown>} props
* @param {string} key
* @param {number} flags
* @param {V | (() => V)} [fallback]
* @returns {(() => V | ((arg: V) => V) | ((arg: V, mutation: boolean) => V))}
*/
function prop(props, key, flags, fallback) {
	var runes = !legacy_mode_flag || (flags & 2) !== 0;
	var bindable = (flags & 8) !== 0;
	var lazy = (flags & 16) !== 0;
	var fallback_value = fallback;
	var fallback_dirty = true;
	var fallback_signal = void 0;
	var get_fallback = () => {
		if (lazy && runes) {
			fallback_signal ??= /* @__PURE__ */ derived(fallback);
			return get(fallback_signal);
		}
		if (fallback_dirty) {
			fallback_dirty = false;
			fallback_value = lazy ? untrack(fallback) : fallback;
		}
		return fallback_value;
	};
	/** @type {((v: V) => void) | undefined} */
	let setter;
	if (bindable) {
		var is_entry_props = STATE_SYMBOL in props || LEGACY_PROPS in props;
		setter = get_descriptor(props, key)?.set ?? (is_entry_props && key in props ? (v) => props[key] = v : void 0);
	}
	/** @type {V} */
	var initial_value;
	var is_store_sub = false;
	if (bindable) [initial_value, is_store_sub] = capture_store_binding(() => props[key]);
	else initial_value = props[key];
	if (initial_value === void 0 && fallback !== void 0) {
		initial_value = get_fallback();
		if (setter) {
			if (runes) props_invalid_value(key);
			setter(initial_value);
		}
	}
	/** @type {() => V} */
	var getter;
	if (runes) getter = () => {
		var value = props[key];
		if (value === void 0) return get_fallback();
		fallback_dirty = true;
		return value;
	};
	else getter = () => {
		var value = props[key];
		if (value !== void 0) fallback_value = void 0;
		return value === void 0 ? fallback_value : value;
	};
	if (runes && (flags & 4) === 0) return getter;
	if (setter) {
		var legacy_parent = props.$$legacy;
		return (function(value, mutation) {
			if (arguments.length > 0) {
				if (!runes || !mutation || legacy_parent || is_store_sub)
 /** @type {Function} */ setter(mutation ? getter() : value);
				return value;
			}
			return getter();
		});
	}
	var overridden = false;
	var d = ((flags & 1) !== 0 ? derived : derived_safe_equal)(() => {
		overridden = false;
		return getter();
	});
	if (bindable) get(d);
	var parent_effect = active_effect;
	return (function(value, mutation) {
		if (arguments.length > 0) {
			const new_value = mutation ? get(d) : runes && bindable ? proxy(value) : value;
			set(d, new_value);
			overridden = true;
			if (fallback_value !== void 0) fallback_value = new_value;
			return value;
		}
		if (is_destroying_effect && overridden || (parent_effect.f & 16384) !== 0) return d.v;
		return get(d);
	});
}
var init_props = __esmMin((() => {
	init_esm_env();
	init_constants$1();
	init_utils$2();
	init_sources();
	init_deriveds();
	init_runtime();
	init_errors();
	init_constants();
	init_proxy();
	init_store();
	init_flags();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/validate.js
var init_validate = __esmMin((() => {
	init_context();
	init_effects();
	init_store();
	init_async$1();
}));
var init_legacy_client = __esmMin((() => {
	init_constants();
	init_effects();
	init_sources();
	init_render();
	init_runtime();
	init_batch();
	init_utils$2();
	init_errors();
	init_context();
	init_flags();
	init_status();
	init_event_modifiers();
}));
var init_custom_element = __esmMin((() => {
	init_legacy_client();
	init_effects();
	init_template();
	init_utils$2();
	init_operations();
	if (typeof HTMLElement === "function");
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/dev/console-log.js
var init_console_log = __esmMin((() => {
	init_constants();
	init_clone();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/client/index.js
var init_client = __esmMin((() => {
	init_attachments$1();
	init_constants$1();
	init_context();
	init_assign();
	init_css$1();
	init_elements();
	init_hmr();
	init_ownership();
	init_legacy$1();
	init_tracing();
	init_inspect();
	init_async();
	init_validation();
	init_await();
	init_if();
	init_key();
	init_css_props();
	init_each$1();
	init_html();
	init_slot();
	init_snippet();
	init_svelte_component();
	init_svelte_element();
	init_svelte_head();
	init_css();
	init_actions();
	init_attachments();
	init_attributes();
	init_class();
	init_events();
	init_misc$1();
	init_customizable_select();
	init_style();
	init_transitions();
	init_document();
	init_input();
	init_media();
	init_navigator();
	init_props$1();
	init_select$1();
	init_size();
	init_this();
	init_universal();
	init_window();
	init_hydration();
	init_event_modifiers();
	init_lifecycle();
	init_misc();
	init_template();
	init_async$1();
	init_batch();
	init_deriveds();
	init_effects();
	init_sources();
	init_props();
	init_store();
	init_boundary();
	init_legacy$2();
	init_render();
	init_runtime();
	init_validate();
	init_timing();
	init_proxy();
	init_custom_element();
	init_operations();
	init_attributes$1();
	init_clone();
	init_utils$2();
	init_validate$1();
	init_equality();
	init_console_log();
	init_state();
	init_cross();
}));
// ../../packages/tern/dist/native/each.js
function inSelect(node, controlled) {
	const tag = (controlled ? node : node?.parent)?.tag;
	return tag === "select" || tag === "optgroup" || tag === "datalist";
}
/** Svelte's each, with a long array rendered progressively; see above. */
function each(node, flags, getCollection, getKey, render, fallback) {
	const run = each$1;
	if ((flags & EACH_IS_ANIMATED) !== 0 || inSelect(node, (flags & EACH_IS_CONTROLLED) !== 0)) {
		run(node, flags, getCollection, getKey, render, fallback);
		return;
	}
	const shown = /* @__PURE__ */ state$1(20);
	let whole = false;
	let armed = false;
	const grow = () => {
		armed = false;
		set(shown, get(shown) + 40);
	};
	const view = () => {
		const c = getCollection();
		if (whole) return c;
		if (!Array.isArray(c)) {
			whole = true;
			return c;
		}
		const n = get(shown);
		if (c.length <= (n === 20 ? 40 : n)) {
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
var EACH_IS_CONTROLLED, EACH_IS_ANIMATED;
var init_each = __esmMin((() => {
	init_client();
	init_client();
	EACH_IS_CONTROLLED = 4;
	EACH_IS_ANIMATED = 8;
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/version.js
var init_version = __esmMin((() => {}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/disclose-version.js
var init_disclose_version = __esmMin((() => {
	init_version();
	if (typeof window !== "undefined") ((globalThis.__svelte ??= {}).v ??= /* @__PURE__ */ new Set()).add("5");
}));
// ../../node_modules/.pnpm/svelte@5.60.2/node_modules/svelte/src/internal/flags/legacy.js
var init_legacy = __esmMin((() => {
	init_flags();
	enable_legacy_mode_flag();
}));
// ../../packages/tern/dist/runtime/state.svelte.js
function setNavigating(n) {
	navigatingState.current = n;
}
/** Updates page state for a rendered payload. */
function applyPayloadToPage(p, url, state, data) {
	if (p.env) {
		for (const k of Object.keys(env$1)) delete env$1[k];
		Object.assign(env$1, p.env);
	}
	page$1.url = url;
	page$1.params = p.params ?? {};
	page$1.route = { id: p.route ?? null };
	page$1.status = p.status;
	page$1.error = p.type === "error" ? p.error ?? { message: "Error" } : null;
	page$1.data = data[data.length - 1] ?? {};
	page$1.state = state;
	page$1.form = p.hasForm ? p.form ?? null : null;
	page$1.stale = p.cached != null;
	page$1.cachedAt = p.cached != null ? new Date(p.cached) : null;
}
var PageState, page$1, NavigatingState, navigatingState, env$1;
var init_state_svelte = __esmMin((() => {
	init_each();
	PageState = class {
		#url = /* @__PURE__ */ state$1(proxy(new URL("http://localhost/")));
		get url() {
			return get(this.#url);
		}
		set url(value) {
			set(this.#url, value, true);
		}
		#params = /* @__PURE__ */ state$1(proxy({}));
		get params() {
			return get(this.#params);
		}
		set params(value) {
			set(this.#params, value, true);
		}
		#route = /* @__PURE__ */ state$1(proxy({ id: null }));
		get route() {
			return get(this.#route);
		}
		set route(value) {
			set(this.#route, value, true);
		}
		#status = /* @__PURE__ */ state$1(200);
		get status() {
			return get(this.#status);
		}
		set status(value) {
			set(this.#status, value, true);
		}
		#error = /* @__PURE__ */ state$1(null);
		get error() {
			return get(this.#error);
		}
		set error(value) {
			set(this.#error, value, true);
		}
		#data = /* @__PURE__ */ state$1(proxy({}));
		get data() {
			return get(this.#data);
		}
		set data(value) {
			set(this.#data, value, true);
		}
		#form = /* @__PURE__ */ state$1(null);
		get form() {
			return get(this.#form);
		}
		set form(value) {
			set(this.#form, value, true);
		}
		#state = /* @__PURE__ */ state$1(proxy({}));
		get state() {
			return get(this.#state);
		}
		set state(value) {
			set(this.#state, value, true);
		}
		#stale = /* @__PURE__ */ state$1(false);
		get stale() {
			return get(this.#stale);
		}
		set stale(value) {
			set(this.#stale, value, true);
		}
		#cachedAt = /* @__PURE__ */ state$1(null);
		get cachedAt() {
			return get(this.#cachedAt);
		}
		set cachedAt(value) {
			set(this.#cachedAt, value, true);
		}
	};
	page$1 = new PageState();
	NavigatingState = class {
		#current = /* @__PURE__ */ state$1(null);
		get current() {
			return get(this.#current);
		}
		set current(value) {
			set(this.#current, value, true);
		}
	};
	navigatingState = new NavigatingState();
	env$1 = {};
}));
// ../../packages/tern/dist/runtime/DefaultError.svelte
function DefaultError($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => DefaultError($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		push($$props, false);
		init();
		var main = root$2();
		var h1 = child(main);
		var text = only_child(h1, true);
		var text_1 = only_child(sibling(h1, 2), true);
		reset(main);
		template_effect(() => {
			set_text(text, page$1.status);
			set_text(text_1, page$1.error?.message);
		});
		append($$anchor, main);
		pop();
	} finally {
		pop_renderer($$previous_renderer);
	}
}
var root$2;
var init_DefaultError = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_legacy();
	init_each();
	init_state_svelte();
	root$2 = /* @__PURE__ */ from_tree([[
		"main",
		{ style: "font-family: system-ui, sans-serif; max-width: 36rem; margin: 4rem auto; padding: 0 1rem;" },
		[
			"h1",
			null,
			" "
		],
		" ",
		[
			"p",
			null,
			" "
		]
	]]);
}));
// ../../packages/tern/dist/runtime/Passthrough.svelte
function Passthrough($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => Passthrough($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		var fragment = comment();
		snippet(first_child(fragment), () => validate_snippet_renderer($$props.children) ?? noop);
		append($$anchor, fragment);
	} finally {
		pop_renderer($$previous_renderer);
	}
}
var init_Passthrough = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_each();
}));
// ../../packages/tern/dist/runtime/Root.svelte
function Root($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => Root($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		push($$props, true);
		const level = renderer_snippet(renderer, ($$anchor, i = noop) => {
			const Current = /* @__PURE__ */ user_derived(() => $$props.components[i()]);
			var fragment = comment();
			var node = first_child(fragment);
			var consequent_1 = ($$anchor) => {
				var fragment_1 = comment();
				var node_1 = first_child(fragment_1);
				var consequent = ($$anchor) => {
					var fragment_2 = comment();
					component(first_child(fragment_2), () => get(Current), ($$anchor, Current_1) => {
						Current_1($$anchor, {
							get data() {
								return $$props.data[i()];
							},
							get form() {
								return $$props.form;
							}
						});
					});
					append($$anchor, fragment_2);
				};
				var alternate = ($$anchor) => {
					var fragment_3 = comment();
					component(first_child(fragment_3), () => get(Current), ($$anchor, Current_2) => {
						Current_2($$anchor, {
							get data() {
								return $$props.data[i()];
							},
							children: renderer_snippet(renderer, ($$anchor, $$slotProps) => {
								validate_snippet_renderer(level)($$anchor, () => i() + 1);
							}),
							$$slots: { default: true }
						});
					});
					append($$anchor, fragment_3);
				};
				if_block(node_1, ($$render) => {
					if (i() === $$props.components.length - 1) $$render(consequent);
					else $$render(alternate, -1);
				});
				append($$anchor, fragment_1);
			};
			if_block(node, ($$render) => {
				if (get(Current)) $$render(consequent_1);
			});
			append($$anchor, fragment);
		});
		validate_snippet_renderer(level)($$anchor, () => 0);
		pop();
	} finally {
		pop_renderer($$previous_renderer);
	}
}
var init_Root = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_each();
}));
// ../../packages/tern/dist/native/Screen.svelte
function Screen($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => Screen($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		push($$props, true);
		function two(n) {
			return n < 10 ? `0${n}` : String(n);
		}
		/** When the data was fetched: the time today, else the date and time. */
		function when(ms) {
			const d = new Date(ms);
			const now = /* @__PURE__ */ new Date();
			const time = `${two(d.getHours())}:${two(d.getMinutes())}`;
			if (d.getFullYear() === now.getFullYear() && d.getMonth() === now.getMonth() && d.getDate() === now.getDate()) return time;
			return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${time}`;
		}
		var fragment = root_1$1();
		var node = first_child(fragment);
		var consequent = ($$anchor) => {
			var p = root$1();
			var text = only_child(p);
			template_effect(($0) => set_text(text, `Offline. Showing data from ${$0 ?? ""}.`), [() => when($$props.cached)]);
			append($$anchor, p);
		};
		if_block(node, ($$render) => {
			if ($$props.cached != null && $$props.banner) $$render(consequent);
		});
		Root(sibling(node, 2), {
			get components() {
				return $$props.components;
			},
			get data() {
				return $$props.data;
			},
			get form() {
				return $$props.form;
			}
		});
		append($$anchor, fragment);
		pop();
	} finally {
		pop_renderer($$previous_renderer);
	}
}
var root$1, root_1$1;
var init_Screen = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_each();
	init_Root();
	root$1 = /* @__PURE__ */ from_tree([[
		"p",
		{
			class: "tern-offline svelte-jee8hx",
			role: "status"
		},
		" "
	]]);
	root_1$1 = /* @__PURE__ */ from_tree([
		,
		,
		" ",
		,
	], 1);
}));
// ../../packages/tern/dist/runtime/base.js
function setBase(b) {
	base = b;
}
var base;
var init_base = __esmMin((() => {}));
// ../../packages/tern/dist/runtime/i18n.svelte.js
function flatten(tree, prefix = "", out = {}) {
	for (const [k, v] of Object.entries(tree)) {
		const key = prefix ? `${prefix}.${k}` : k;
		if (typeof v === "string") out[key] = v;
		else flatten(v, key, out);
	}
	return out;
}
function configureI18n(c) {
	config = c;
	if (c?.messages) for (const [l, m] of Object.entries(c.messages)) loaded.set(l, flatten(m));
}
async function messagesFor(locale) {
	const hit = loaded.get(locale);
	if (hit) return hit;
	const loader = config?.load?.[locale];
	if (!loader) return {};
	const flat = flatten((await loader()).default);
	loaded.set(locale, flat);
	return flat;
}
/** Loads a locale's messages (and the default's, for fallbacks) and makes it current. */
async function useLocale(locale) {
	if (!config || !locale) return;
	const [messages, fallback] = await Promise.all([messagesFor(locale), messagesFor(config.defaultLocale)]);
	state.fallback = fallback;
	state.messages = messages;
	state.locale = locale;
	if (typeof document !== "undefined") document.documentElement.lang = locale;
}
/**
* Tern Native, for a page rendered on the device without its server: the
* locale shown, else the first of the phone's languages the app has (by
* tag, then by language), else the default. Undefined without src/locales.
*/
function deviceLocale(languages) {
	if (!config) return void 0;
	if (state.locale) return state.locale;
	const have = config.locales?.length ? config.locales : [config.defaultLocale];
	for (const l of languages) {
		const exact = have.find((h) => h.toLowerCase() === l.toLowerCase());
		if (exact) return exact;
		const lang = l.split("-")[0].toLowerCase();
		const near = have.find((h) => h.split("-")[0].toLowerCase() === lang);
		if (near) return near;
	}
	return config.defaultLocale;
}
var I18nState, state, config, loaded;
var init_i18n_svelte = __esmMin((() => {
	init_each();
	I18nState = class {
		#locale = /* @__PURE__ */ state$1("");
		get locale() {
			return get(this.#locale);
		}
		set locale(value) {
			set(this.#locale, value, true);
		}
		#messages = /* @__PURE__ */ state$1(proxy({}));
		get messages() {
			return get(this.#messages);
		}
		set messages(value) {
			set(this.#messages, value, true);
		}
		fallback = {};
	};
	state = new I18nState();
	config = null;
	loaded = /* @__PURE__ */ new Map();
}));
// ../../packages/tern/dist/runtime/navigation.js
/** Runs beforeNavigate callbacks; reports whether the navigation may go ahead. */
function runBefore(nav, willUnload) {
	let cancelled = false;
	const event = {
		...nav,
		willUnload,
		cancel: () => cancelled = true
	};
	for (const fn of before) fn(event);
	return !cancelled;
}
/** Runs onNavigate callbacks and returns the cleanups to call afterwards. */
async function runOn(nav, complete) {
	return (await Promise.all([...on$1].map((fn) => fn({
		...nav,
		complete
	})))).filter((r) => typeof r === "function");
}
function runAfter(nav) {
	for (const fn of after) fn(nav);
}
var before, on$1, after;
var init_navigation = __esmMin((() => {
	init_index_client();
	before = /* @__PURE__ */ new Set();
	on$1 = /* @__PURE__ */ new Set();
	after = /* @__PURE__ */ new Set();
}));
// ../../packages/tern/dist/runtime/select.js
function mergeData(list) {
	const out = [];
	let acc = {};
	for (const node of list) {
		acc = {
			...acc,
			...node ?? {}
		};
		out.push(acc);
	}
	return out;
}
/** The innermost error page whose layouts all loaded successfully. */
function pickErrorPage(errors, failed) {
	let pick = -1;
	errors.forEach((e, i) => {
		if (e.layouts <= failed) pick = i;
	});
	return pick;
}
function plan(tree, p) {
	const received = p.nodes ?? [];
	const route = p.route ? tree.routes[p.route] : void 0;
	if (p.type === "data") {
		if (!route || !p.route) return { kind: "not-a-page" };
		return {
			kind: "page",
			route: p.route,
			layouts: route.layouts,
			data: mergeData(received)
		};
	}
	if (p.type !== "error" || p.route && !route) return { kind: "not-a-page" };
	const layouts = route ? route.layouts : tree.fallback.layouts;
	const errors = route ? route.errors : tree.fallback.errors;
	const index = pickErrorPage(errors, p.failed ?? 0);
	if (index < 0) return {
		kind: "default-error",
		data: [{}]
	};
	const above = errors[index].layouts;
	const merged = mergeData(received.slice(0, above));
	return {
		kind: "error",
		route: p.route ?? null,
		layouts: layouts.slice(0, above),
		errorIndex: index,
		data: [...merged, merged[merged.length - 1] ?? {}]
	};
}
// ../../packages/tern/dist/native/forms.js
function attr(form, submitter, name) {
	return submitter?.getAttribute("form" + name) ?? form.getAttribute(name) ?? "";
}
/**
* Posts a form, as its submit event's default action: GET forms navigate
* with the fields as the query; POST forms go to the action. Experimental.
*/
async function postForm(form, submitter) {
	const r = await router();
	const method = (attr(form, submitter, "method") || "get").toLowerCase();
	const action = new URL(attr(form, submitter, "action") || "", location.href);
	const formData = new FormData(form, submitter);
	const pairs = () => [...formData].map(([k, v]) => [k, typeof v === "string" ? v : v.name]);
	if (method !== "post") {
		action.search = new URLSearchParams(pairs()).toString();
		const filtering = action.pathname === location.pathname;
		await r.goto(action, {
			keepFocus: filtering,
			noScroll: filtering,
			replaceState: filtering
		});
		return;
	}
	const controller = new AbortController();
	let cancelled = false;
	const callback = await (enhanced.get(form)?.submit ?? (() => {}))({
		action,
		formData,
		formElement: form,
		controller,
		submitter,
		cancel: () => cancelled = true
	});
	if (cancelled) return;
	let result;
	try {
		const res = await fetch(action, {
			method: "POST",
			headers: {
				accept: "application/json",
				"x-tern-action": "true"
			},
			body: attr(form, submitter, "enctype").toLowerCase() === "multipart/form-data" ? formData : new URLSearchParams(pairs()),
			signal: controller.signal
		});
		if (res.headers.get("content-type")?.includes("application/json")) result = await res.json();
		else result = {
			type: "error",
			status: res.status,
			error: { message: res.statusText || `The server answered ${res.status}` }
		};
	} catch (err) {
		if (controller.signal.aborted) return;
		result = {
			type: "error",
			status: 500,
			error: { message: err instanceof Error ? err.message : String(err) }
		};
	}
	const update = async ({ reset = true, invalidateAll: invalidate = true } = {}) => {
		if (result.type === "success") {
			if (reset) form.reset();
			if (invalidate) await r.invalidateAll();
		}
		if (location.origin + location.pathname === action.origin + action.pathname || result.type === "redirect" || result.type === "error") await r.applyAction(result);
	};
	if (callback) await callback({
		action,
		formData,
		formElement: form,
		result,
		update
	});
	else await update();
}
var router, enhanced;
var init_forms = __esmMin((() => {
	router = () => Promise.resolve().then(() => (init_router_svelte(), router_svelte_exports));
	enhanced = /* @__PURE__ */ new WeakMap();
}));
// ../../packages/tern/dist/runtime/deferred.js
/**
* Replaces deferred placeholders in data with promises from scope. The data
* must be fresh from JSON.parse: it is changed in place, which saves
* copying every page's data on every render.
*/
function revive(value, promise) {
	if (value === null || typeof value !== "object") return value;
	if (Array.isArray(value)) {
		for (let i = 0; i < value.length; i++) {
			const v = value[i];
			if (v !== null && typeof v === "object") {
				const r = revive(v, promise);
				if (r !== v) value[i] = r;
			}
		}
		return value;
	}
	const obj = value;
	if (typeof obj.__tern_deferred === "number" && Object.keys(obj).length === 1) return promise(obj.__tern_deferred);
	for (const k in obj) {
		const v = obj[k];
		if (v !== null && typeof v === "object") {
			const r = revive(v, promise);
			if (r !== v) Object.defineProperty(obj, k, {
				value: r,
				writable: true,
				enumerable: true,
				configurable: true
			});
		}
	}
	return value;
}
var DeferredScope;
var init_deferred = __esmMin((() => {
	DeferredScope = class {
		#pending = /* @__PURE__ */ new Map();
		#early = /* @__PURE__ */ new Map();
		promise(id) {
			const early = this.#early.get(id);
			if (early) {
				this.#early.delete(id);
				return early.error ? Promise.reject(new Error(early.error.message)) : Promise.resolve(early.data);
			}
			return new Promise((resolve, reject) => this.#pending.set(id, {
				resolve,
				reject
			}));
		}
		settle(chunk) {
			const p = this.#pending.get(chunk.id);
			if (!p) {
				this.#early.set(chunk.id, chunk);
				return;
			}
			this.#pending.delete(chunk.id);
			if (chunk.error) p.reject(new Error(chunk.error.message));
			else p.resolve(chunk.data);
		}
		/** Rejects every value still pending, e.g. when the stream ends early. */
		close(reason) {
			for (const p of this.#pending.values()) p.reject(new Error(reason));
			this.#pending.clear();
		}
	};
}));
// ../../packages/tern/dist/native/pages.js
/** The payload a failed connection gives: the error page's. */
function unreachable(message) {
	return {
		type: "error",
		status: 503,
		error: { message: `Can't reach the server: ${message}` }
	};
}
/** Whether payload p is the one a failed connection gives. Experimental. */
function isUnreachable(p) {
	return !!p && p.type === "error" && p.status === 503 && !!p.error?.message.startsWith("Can't reach the server");
}
/** Loads the data of the page at url (its __data.json URL). Experimental. */
function loadPage(url) {
	return new Promise((resolve) => {
		const id = nextPage++;
		loading.set(id, {
			resolve,
			scope: null,
			rest: "",
			status: 0,
			json: false
		});
		try {
			host("page", JSON.stringify({
				id,
				url
			}));
		} catch (err) {
			loading.delete(id);
			resolve(unreachable(err instanceof Error ? err.message : String(err)));
		}
	});
}
/** Handles line, a complete line of the response of l. */
function line(l, text) {
	if (!text.trim()) return;
	if (!l.scope) {
		const scope = new DeferredScope();
		let p;
		try {
			p = JSON.parse(text);
		} catch {
			p = {
				type: "error",
				status: l.status || 500,
				error: { message: "The server answered with data that is not JSON" }
			};
		}
		if (p.deferred) p.nodes = revive(p.nodes, (id) => scope.promise(id));
		if (l.cached) p.cached = l.cached;
		l.scope = scope;
		l.resolve(p);
		return;
	}
	try {
		l.scope.settle(JSON.parse(text));
	} catch {}
}
/** Delivers the host's page data event. Experimental. */
function settlePage(e) {
	const l = loading.get(e.id);
	if (!l) return;
	if (!l.status && e.status) {
		l.status = e.status;
		l.cached = e.cached;
		l.json = (e.headers?.find(([k]) => k === "content-type")?.[1] ?? "").includes("application/json");
	}
	if (e.error && !l.scope) {
		loading.delete(e.id);
		l.resolve(unreachable(e.error));
		return;
	}
	if (!l.json && !e.error) {
		if (!e.done) return;
		loading.delete(e.id);
		l.resolve({
			type: "error",
			status: l.status || 500,
			error: { message: `The server answered ${l.status}` }
		});
		return;
	}
	if (e.body) {
		const parts = (l.rest + e.body).split("\n");
		l.rest = parts.pop() ?? "";
		for (const p of parts) line(l, p);
	}
	if (!e.done) return;
	loading.delete(e.id);
	if (l.rest) line(l, l.rest);
	if (!l.scope) {
		l.resolve({
			type: "error",
			status: l.status || 500,
			error: { message: "The server sent no data" }
		});
		return;
	}
	l.scope.close(e.error ? "The connection closed before this value arrived" : "The server did not send this value");
}
var loading, nextPage;
var init_pages = __esmMin((() => {
	init_timers();
	init_deferred();
	loading = /* @__PURE__ */ new Map();
	nextPage = 1;
}));
// ../../packages/tern/dist/native/links.js
/** Delivers a link (JSON, from the host's tick). */
function opened(body) {
	const link = JSON.parse(body);
	let handled = false;
	for (const fn of [...listeners$2]) try {
		if (fn(link) === true) handled = true;
	} catch (err) {
		console.error(err);
	}
	if (handled) return;
	if (navigate$1) navigate$1(link.path);
	else if (!listeners$2.size) unheard = [...unheard.slice(-4), link];
}
/**
* The tab a deep link opens in: the tab whose path is the link's path, or
* else the one whose path is the longest prefix of it by whole segments
* (/search for /search/books?q=x), not counting a tab at /, which would
* take every link. -1: none, so the link opens on the tab shown. A tab's
* query must match too when it has one. Experimental.
*/
function linkTab(tabPaths, url) {
	let best = -1;
	let bestLen = -1;
	for (const [i, p] of tabPaths.entries()) {
		const t = new URL(p, url);
		if (t.search && t.search !== url.search) continue;
		const tp = t.pathname.replace(/\/+$/, "") || "/";
		const lp = url.pathname.replace(/\/+$/, "") || "/";
		if (tp === lp) return i;
		if (tp === "/" || !lp.startsWith(tp + "/")) continue;
		if (tp.length > bestLen) {
			best = i;
			bestLen = tp.length;
		}
	}
	return best;
}
var listeners$2, navigate$1, unheard;
var init_links = __esmMin((() => {
	listeners$2 = /* @__PURE__ */ new Set();
	navigate$1 = null;
	unheard = [];
}));
// ../../packages/tern/dist/native/match.js
/**
* normalize decodes each segment of an escaped path and escapes only "%"
* and "/" again, as the server's router does (internal/routes), without
* the trailing slash: "/" is "". Null if a segment doesn't decode.
*/
function normalize(path) {
	if (!path.startsWith("/")) return null;
	const p = path.replace(/\/$/, "");
	if (!p) return "";
	const out = [];
	for (const seg of p.slice(1).split("/")) {
		let d;
		try {
			d = decodeURIComponent(seg);
		} catch {
			return null;
		}
		out.push(d.replace(/%/g, "%25").replace(/\//g, "%2F"));
	}
	return "/" + out.join("/");
}
function compile(routes) {
	let c = compiled.get(routes);
	if (!c) {
		c = routes.map((r) => ({
			...r,
			regexp: new RegExp(r.re)
		}));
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
function matchRoute(routes, path) {
	const p = normalize(path);
	if (p === null) return null;
	for (const r of compile(routes)) {
		const m = r.regexp.exec(p);
		if (!m) continue;
		const params = {};
		let ok = true;
		let unsure = false;
		for (const [i, [name, kind, matcher]] of r.params.entries()) {
			const raw = m[i + 1] ?? "";
			if (raw === "" && kind === "optional") continue;
			let v;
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
		if (ok) return unsure ? {
			id: r.id,
			params,
			server: r.server,
			unsure
		} : {
			id: r.id,
			params,
			server: r.server
		};
	}
	return null;
}
var builtin, compiled;
var init_match = __esmMin((() => {
	builtin = {
		integer(v) {
			const m = /^([+-]?)0*(\d{1,19})$/.exec(v);
			if (!m) return false;
			const digits = m[2];
			if (digits.length < 19) return true;
			return digits <= (m[1] === "-" ? "9223372036854775808" : "9223372036854775807");
		},
		uuid: (v) => /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/.test(v)
	};
	compiled = /* @__PURE__ */ new WeakMap();
}));
// ../../packages/tern/dist/native/router.svelte.js
var router_svelte_exports = /* @__PURE__ */ __exportAll({
	applyAction: () => applyAction,
	back: () => back,
	goto: () => goto,
	invalidate: () => invalidate,
	invalidateAll: () => invalidateAll,
	open: () => open,
	openLink: () => openLink,
	preloadData: () => preloadData,
	resolve: () => resolve$1,
	selectTab: () => selectTab,
	start: () => start,
	startRouter: () => startRouter
});
function cur() {
	return modals.length ? modals[modals.length - 1].stack : stacks[active];
}
/** A presentation style, or undefined for anything else. */
function presentation(v) {
	return v === "sheet" || v === "fullscreen" ? v : void 0;
}
/** Presents a new, empty stack over the one shown. */
function present(style) {
	const stack = [];
	stacks.push(stack);
	modals.push({
		stack,
		style
	});
	record([
		25,
		stacks.length - 1,
		style
	]);
}
/** Closes the presented stacks above the first depth, top first, with their screens. */
function dismissTo(depth) {
	if (modals.length <= depth) return;
	while (modals.length > depth) {
		const m = modals.pop();
		for (const s of [...m.stack].reverse()) close(s);
		m.stack.length = 0;
		const i = stacks.indexOf(m.stack);
		stacks.splice(i, 1);
		record([26, i]);
	}
	const t = top();
	if (t) reflect(t);
}
/** The screen on top of the stack shown, or undefined. */
function top() {
	const stack = cur();
	return stack[stack.length - 1];
}
/** The stack s is in, or undefined. */
function stackOf(s) {
	return stacks.find((st) => st.includes(s));
}
/**
* Starts the router on the app's route tree, the manifest tern gen writes
* (.tern/generated/manifest.js). The native build's default entry calls
* it when the app has no src/native.js. Experimental.
*/
function startRouter(m, tabList = [], opts = {}) {
	manifest = m;
	routeTable = Array.isArray(opts.routes) ? opts.routes : null;
	banner = opts.offlineBanner !== false;
	globalThis.addEventListener?.("online", () => {
		if (showsStale()) invalidateAll();
	});
	tabs = tabList.filter((t) => t && typeof t.path === "string");
	stacks = tabs.length ? tabs.map(() => []) : [[]];
	modals = [];
	active = 0;
	setBase(m.base ?? "");
	configureI18n(m.i18n ?? null);
	setDefaultActions({
		link(a) {
			const href = String(a.attrs.href ?? "");
			const target = String(a.attrs.target ?? "");
			if (!href || href.startsWith("#")) return;
			const url = new URL(href, here$1());
			if (!inApp(url) || target && target !== "_self" || a.attrs.download != null || String(a.attrs.rel ?? "").split(/\s+/).includes("external")) {
				openExternal(url);
				return;
			}
			navigate(url, {
				replaceState: a.closest("[data-tern-replacestate]") !== null,
				presentation: presentation(a.attrs["data-native-presentation"])
			}, "link", 0);
		},
		press(a) {
			const href = String(a.attrs.href ?? "");
			if (!href || href.startsWith("#") || a.closest("[data-tern-preload=\"off\"]")) return;
			const url = new URL(href, here$1());
			const t = top();
			if (!inApp(url) || t && t.url.pathname === url.pathname && t.url.search === url.search) return;
			const target = String(a.attrs.target ?? "");
			if (target && target !== "_self" || a.attrs.download != null || String(a.attrs.rel ?? "").split(/\s+/).includes("external")) return;
			preloadData(url);
		},
		submit(form, submitter) {
			postForm(form, submitter);
		}
	});
}
/**
* Opens the first screen at path, or, after a reload in tern native dev,
* the screens the app had (stack). Experimental.
*/
function open(start, stackURLs, tabStacks, tab = 0) {
	opening = openFirst(start, stackURLs, tabStacks, tab);
	return opening;
}
async function openFirst(start, stackURLs, tabStacks, tab = 0) {
	if (!tabs.length) {
		await openStack(stackURLs?.length ? stackURLs : [start]);
		return;
	}
	record([
		16,
		0,
		JSON.stringify(tabs)
	]);
	if (!tabStacks?.some((s) => s?.length)) {
		await openStack([tabs[0].path]);
		return;
	}
	for (const [i, urls] of tabStacks.entries()) {
		if (i >= tabs.length || !urls?.length) continue;
		active = i;
		await openStack(urls);
	}
	active = Math.min(Math.max(tab, 0), tabs.length - 1);
	record([18, active]);
	if (top()) reflect(top());
	else await openStack([tabs[active].path]);
}
/**
* Opens a deep link's path (links.ts's linkTab picks the tab): in its
* tab, on that tab's first page, which shows; on the tab shown when no
* tab's path is a prefix of it, pushed as goto does. Experimental.
*/
async function openLink(path) {
	if (opening) await opening.catch(() => {});
	const url = new URL(path, origin());
	if (inApp(url)) dismissTo(0);
	const i = tabs.length ? linkTab(tabs.map((t) => t.path), url) : -1;
	if (i < 0 || !inApp(url)) return goto(url);
	if (i !== active) {
		active = i;
		record([18, active]);
	}
	if (!top()) {
		await openStack(isTab(tabs[i], url) ? [url.href] : [tabs[i].path, url.href]);
		return;
	}
	popTo(cur()[0]);
	if (isTab(tabs[i], url)) {
		if (top().url.href !== url.href) await navigate(url, { replaceState: true }, "goto", 0);
		return;
	}
	await navigate(url, { push: true }, "goto", 0);
}
/** Opens the screens at urls on the stack shown, bottom first. */
async function openStack(urls) {
	for (const [i, u] of urls.entries()) await navigate(new URL(u, origin()), i === 0 ? { replaceState: true } : { push: true }, i === 0 ? "enter" : "goto", 0);
}
/** Whether url is tab t's page: its path, and its query if it has one. */
function isTab(t, url) {
	const u = new URL(t.path, origin());
	return u.pathname === url.pathname && (!u.search || u.search === url.search);
}
/**
* The user chose tab i (the host's tab bar). Its first page opens the
* first time; a stack that an action made stale loads again. Experimental.
*/
async function selectTab(i) {
	if (i < 0 || i >= tabs.length) return;
	dismissTo(0);
	active = i;
	const t = top();
	if (!t) {
		await openStack([tabs[i].path]);
		return;
	}
	reflect(t);
	if (!t.stale) return;
	if (cur().length === 1 && !isTab(tabs[i], t.url)) {
		await navigate(new URL(tabs[i].path, origin()), { replaceState: true }, "goto", 0);
		return;
	}
	await invalidateAll();
}
/** The server's origin and base, where pages live. */
function origin() {
	return baseURL() || "http://localhost/";
}
/** The URL of the page on top. */
function here$1() {
	return top()?.url.href ?? origin();
}
function inApp(url) {
	const o = new URL(origin());
	if (url.origin !== o.origin) return false;
	const base = manifest?.base ?? "";
	return !base || url.pathname === base || url.pathname.startsWith(base + "/");
}
/** Opens a URL that isn't the app's in the system's browser. */
function openExternal(url) {
	record([
		15,
		0,
		url.href
	]);
}
/** Navigates to href, which may be relative to the page on top. */
async function goto(href, opts = {}) {
	const url = new URL(href, here$1());
	if (!inApp(url)) {
		openExternal(url);
		return;
	}
	await navigate(url, opts, "goto", 0);
}
/** Reruns the loads of the page on top that depend on key; on native, all of its loads. */
function invalidate(_key) {
	return invalidateAll();
}
/** Reruns every load of the page on top. The screens below load again when they're back on top. */
function invalidateAll() {
	const t = top();
	markStale(t);
	if (!t) return Promise.resolve();
	return navigate(t.url, {
		replaceState: true,
		noScroll: true,
		keepFocus: true,
		state: t.state,
		reload: true
	}, "goto", 0);
}
/** Loads a page's data; a navigation there in the next 10 seconds uses it. */
function preloadData(href) {
	const url = new URL(href, here$1());
	const key = url.pathname + url.search;
	const hit = preloads.get(key);
	if (hit && Date.now() - hit.at < PRELOAD_TTL) return hit.promise;
	const promise = fetchPayload(url);
	preloads.set(key, {
		at: Date.now(),
		promise
	});
	return promise;
}
/** The preloaded data for url, if it is recent and not an error; used once. */
function takePreload(url) {
	const key = url.pathname + url.search;
	const hit = preloads.get(key);
	preloads.delete(key);
	if (!hit || Date.now() - hit.at >= PRELOAD_TTL) return null;
	return hit.promise.then((p) => p.type === "error" ? fetchPayload(url) : p);
}
/** Whether the screen on top shows stale data, or couldn't reach the server. */
function showsStale() {
	const t = top();
	return !!t && (t.payload.cached != null || isUnreachable(t.payload));
}
/** Tries the server again later while the screen on top shows stale data. */
function retryStale() {
	if (retry != null || !showsStale()) return;
	retry = setTimeout(() => {
		retry = null;
		if (showsStale()) invalidateAll();
	}, RETRY_STALE);
}
/** Applies a form action's result to the page on top, as use:enhance does. */
async function applyAction(result) {
	const t = top();
	switch (result.type) {
		case "success":
		case "failure":
			page$1.status = result.status;
			page$1.form = result.data ?? null;
			if (t) t.props.form = result.data ?? null;
			return;
		case "redirect":
			await navigate(new URL(result.location, here$1()), {
				invalidateAll: true,
				fromAction: true
			}, "goto", 0);
			return;
		case "error":
			if (!t) return;
			await show(t, {
				type: "error",
				route: page$1.route.id ?? void 0,
				params: page$1.params,
				status: result.status,
				error: result.error,
				nodes: t.payload.nodes,
				failed: 0
			}, t.url, t.state);
	}
}
/** Unused on native: the app starts with startRouter and open. */
async function start() {
	throw new Error("Tern Native: start() is the web router; native apps start with startRouter");
}
/** Whether the app has a server (mobile.server, or the host's -TernServer). */
function hasServer() {
	return baseURL() !== "";
}
/**
* The payload of a page that renders on the device, without its server:
* its route matched and needs no server. Null when the server has to
* answer. Without a server, a path no route matches is a 404, and a page
* that needs the server an error.
*/
function localPayload(url) {
	if (!routeTable || !manifest) return null;
	const base = manifest.base ?? "";
	const path = url.pathname.slice(base.length) || "/";
	const m = matchRoute(routeTable, path);
	const server = hasServer();
	if (!m) return server ? null : {
		type: "error",
		status: 404,
		error: { message: "Not Found" }
	};
	if (server && (m.server || m.unsure)) return null;
	if (m.server) return {
		type: "error",
		status: 503,
		error: { message: "This page needs the app's server, and the app has none (mobile.server)" }
	};
	const route = manifest.routes[m.id];
	if (!route) return {
		type: "error",
		status: 404,
		error: { message: "Not a page" }
	};
	const langs = globalThis.navigator?.languages ?? [];
	return {
		type: "data",
		status: 200,
		route: m.id,
		params: m.params,
		nodes: [...route.layouts.map(() => null), null],
		locale: deviceLocale(langs)
	};
}
/**
* Fetches a page's data from the server, or from the page cache when it
* can't be reached; a page without a server renders without either.
*/
function fetchPayload(url) {
	const local = localPayload(url);
	if (local) return Promise.resolve(local);
	const path = url.pathname.replace(/\/$/, "");
	return loadPage(`${url.origin}${path}/__data.json${url.search}`);
}
/** Marks every screen but keep stale: it loads again when it's shown. */
function markStale(keep) {
	for (const st of stacks) for (const s of st) if (s !== keep) s.stale = true;
	preloads.clear();
}
function target(url, p) {
	return {
		url,
		params: p?.params ?? null,
		route: { id: p?.route ?? null }
	};
}
function current() {
	const t = top();
	return t ? target(t.url, t.payload) : null;
}
async function navigate(url, opts, type, redirects) {
	const id = ++token;
	const nav = {
		from: current(),
		to: target(url),
		type
	};
	if (!opts.reload && type !== "enter" && !runBefore(nav, false)) return;
	if (!opts.reload) setNavigating(nav);
	try {
		const payload = await (!opts.reload && takePreload(url) || fetchPayload(url));
		if (id !== token && !opts.push) return;
		const shown = top();
		if (opts.reload && payload.cached != null && shown && shown.url.href === url.href && shown.payload.cached === payload.cached) {
			shown.stale = true;
			retryStale();
			return;
		}
		if (payload?.type === "redirect" && payload.location) {
			const next = new URL(payload.location, url);
			if (redirects >= MAX_REDIRECTS || !inApp(next)) {
				openExternal(next);
				return;
			}
			return navigate(next, {
				...opts,
				replaceState: opts.push ? false : true,
				reload: false
			}, type, redirects + 1);
		}
		nav.to = target(url, payload ?? void 0);
		let finish;
		const complete = new Promise((r) => finish = r);
		const cleanups = opts.reload ? [] : await runOn(nav, complete);
		let t = top();
		let screen;
		const same = (s) => s.url.pathname === url.pathname && s.url.search === url.search;
		const pres = presentation(opts.presentation);
		if (pres && t && !opts.reload && type !== "enter") {
			present(pres);
			t = void 0;
		} else if (modals.length && t && !opts.push && !opts.reload && !cur().some(same)) {
			for (let level = modals.length - 1; level >= 0; level--) if ((level === 0 ? stacks[active] : modals[level - 1].stack).some(same)) {
				dismissTo(level);
				t = top();
				break;
			}
		}
		const other = pres ? -1 : tabs.findIndex((tab, i) => (i !== active || opts.fromAction) && isTab(tab, url));
		if (other >= 0 && t && !opts.push && !opts.reload && type !== "enter" && (opts.fromAction || !cur().some(same))) {
			if (modals.length) dismissTo(0);
			if (other !== active) {
				active = other;
				record([18, active]);
			}
			const first = cur()[0];
			if (first) popTo(first);
			t = top();
			if (t) opts = {
				...opts,
				replaceState: true
			};
		}
		const stack = cur();
		const lower = stack.findIndex(same);
		if (!t || !opts.push && type === "enter") screen = t;
		else if (opts.push) screen = void 0;
		else if (opts.replaceState || t.url.pathname === url.pathname) screen = t;
		else if (lower >= 0) {
			popTo(stack[lower]);
			screen = stack[lower];
		} else if (opts.fromAction) screen = t;
		const state = opts.state ?? {};
		if (opts.fromAction) markStale(screen);
		if (!screen) {
			const s = screen = newScreen(url);
			await show(s, payload, url, state, () => {
				stack.push(s);
				if (tabs.length || stacks.indexOf(stack) > 0) record([
					17,
					s.id,
					stacks.indexOf(stack)
				]);
				record([
					11,
					s.id,
					s.root.id,
					url.href
				]);
			});
		} else await show(screen, payload, url, state);
		setHere(top().url.href);
		setNavigating(null);
		retryStale();
		await tick();
		finish();
		if (!opts.reload) runAfter(nav);
		for (const fn of cleanups) fn();
	} finally {
		if (id === token) setNavigating(null);
	}
}
function newScreen(url) {
	const root = renderer.createElement("body");
	screenRoot(root, true);
	const props = proxy({
		components: [],
		data: [],
		form: null,
		cached: null,
		banner
	});
	return {
		id: nextScreen++,
		root,
		props,
		inst: null,
		url,
		payload: {
			type: "data",
			status: 200
		},
		data: [],
		state: {},
		stale: false
	};
}
/** Pops the screens above s, in its stack. */
function popTo(s) {
	const stack = stackOf(s) ?? cur();
	while (stack.length && stack[stack.length - 1] !== s) close(stack.pop());
	reflect(s);
}
function close(s) {
	if (s.inst) unmount(s.inst);
	s.inst = null;
	screenRoot(s.root, false);
	record([12, s.id]);
}
/** Makes page (the global state) describe screen s, now on top. */
function reflect(s) {
	applyPayloadToPage(s.payload, s.url, s.state, s.data);
	page$1.form = s.props.form;
	setHere(s.url.href);
}
async function loadLayout(i) {
	const entry = manifest.layouts[i];
	if (!entry?.component) return Passthrough;
	return (await entry.component()).default;
}
/** Renders a payload on screen s. */
async function show(s, p, url, state, opening) {
	const m = manifest;
	const what = plan(m, p);
	const ready = useLocale(p.locale);
	let components;
	let data = what.kind === "not-a-page" ? [] : what.data;
	switch (what.kind) {
		case "page": {
			const route = m.routes[what.route];
			components = await Promise.all([...route.layouts.map(loadLayout), route.page().then((mod) => mod.default)]);
			break;
		}
		case "error": {
			const errors = what.route ? m.routes[what.route].errors : m.fallback.errors;
			components = [...await Promise.all(what.layouts.map(loadLayout)), (await errors[what.errorIndex].component()).default];
			break;
		}
		case "default-error":
			components = [DefaultError];
			break;
		case "not-a-page":
			p = {
				type: "error",
				status: 404,
				error: { message: "Not a page" }
			};
			components = [DefaultError];
			data = [{}];
	}
	await ready;
	s.url = url;
	s.payload = p;
	s.data = data;
	s.state = state;
	applyPayloadToPage(p, url, state, data);
	s.stale = p.cached != null || isUnreachable(p);
	s.props.components = components;
	s.props.data = data;
	s.props.form = page$1.form;
	s.props.cached = p.cached ?? null;
	if (!s.inst) {
		opening?.();
		s.inst = mount(Screen, {
			target: s.root,
			renderer,
			props: s.props
		});
		if (opening) return;
	}
	if (stackOf(s)) record([
		13,
		s.id,
		url.href
	]);
}
/**
* The host's back button or swipe took the user back to screen id: the
* screens above it are gone. Experimental.
*/
function back(id) {
	const s = stacks.flat().find((x) => x.id === id);
	const stack = s && stackOf(s);
	if (!s || !stack) return;
	const keep = modals.findIndex((m) => m.stack === stack) + 1;
	if (s === stack[stack.length - 1] && modals.length <= keep) return;
	const nav = {
		from: current(),
		to: target(s.url, s.payload),
		type: "popstate"
	};
	dismissTo(keep);
	popTo(s);
	runAfter(nav);
	if (s.stale) invalidateAll();
}
var MAX_REDIRECTS, PRELOAD_TTL, RETRY_STALE, manifest, routeTable, tabs, stacks, active, modals, nextScreen, token, banner, preloads, retry, opening;
var init_router_svelte = __esmMin((() => {
	init_each();
	init_index_client();
	init_DefaultError();
	init_Passthrough();
	init_Screen();
	init_base();
	init_i18n_svelte();
	init_navigation();
	init_state_svelte();
	init_renderer();
	init_web();
	init_forms();
	init_pages();
	init_links();
	init_match();
	MAX_REDIRECTS = 20;
	PRELOAD_TTL = 1e4;
	RETRY_STALE = 3e4;
	manifest = null;
	routeTable = null;
	tabs = [];
	stacks = [[]];
	active = 0;
	modals = [];
	nextScreen = 1;
	token = 0;
	banner = true;
	preloads = /* @__PURE__ */ new Map();
	retry = null;
	opening = null;
}));
// ../../packages/tern/dist/native/web.js
/** A select's value when nothing set it: its selected option's, else its first's. */
function selectedValue(sel) {
	const opts = sel.querySelectorAll("option");
	const o = opts.filter((x) => x.attrs.selected != null && x.attrs.selected !== false).pop() ?? opts[0];
	if (!o) return "";
	return o.attrs.value != null ? String(o.attrs.value) : o.textContent.trim();
}
function formValue(v, filename) {
	if (v instanceof Blob) {
		if (v instanceof File && filename === void 0) return v;
		const f = new File([], filename ?? (v instanceof File ? v.name : "blob"), {
			type: v.type,
			lastModified: v instanceof File ? v.lastModified : void 0
		});
		f._data = v._data;
		f._path = v._path;
		f._size = v._size;
		return f;
	}
	return String(v);
}
function wireBody(b, headers) {
	if (b == null) return { body: null };
	if (typeof b === "string") {
		if (!headers.has("content-type")) headers.set("content-type", "text/plain;charset=UTF-8");
		return { body: b };
	}
	if (b instanceof FormData$1 && b.hasFiles()) {
		const form = [];
		for (const [name, v] of b) if (typeof v === "string") form.push({
			name,
			value: v
		});
		else if (v._path && !v._data) form.push({
			name,
			filename: v.name,
			type: v.type,
			path: v._path
		});
		else form.push({
			name,
			filename: v.name,
			type: v.type,
			data: toBase64(v._bytes())
		});
		headers.delete("content-type");
		return { form };
	}
	if (b instanceof URLSearchParams || b instanceof FormData$1) {
		const pairs = b instanceof FormData$1 ? [...b].map(([k, v]) => [k, typeof v === "string" ? v : v.name]) : b;
		if (!headers.has("content-type")) headers.set("content-type", "application/x-www-form-urlencoded;charset=UTF-8");
		return { body: new URLSearchParams(pairs).toString() };
	}
	if (b instanceof Blob) {
		if (b.type && !headers.has("content-type")) headers.set("content-type", b.type);
		return b._path && !b._data ? { bodyPath: b._path } : { body64: toBase64(b._bytes()) };
	}
	if (b instanceof ArrayBuffer) return { body64: toBase64(new Uint8Array(b)) };
	if (ArrayBuffer.isView(b)) return { body64: toBase64(new Uint8Array(b.buffer, b.byteOffset, b.byteLength)) };
	return { body: String(b) };
}
/** Settles the fetch the host answered. Experimental. */
function settleFetch(e) {
	const p = pending.get(e.id);
	if (!p) return;
	pending.delete(e.id);
	if (e.error) p.reject(/* @__PURE__ */ new TypeError(`fetch failed: ${e.error}`));
	else p.resolve(new Response(e.body ?? "", {
		status: e.status ?? 0,
		headers: e.headers ?? [],
		url: e.url
	}));
}
function abortError() {
	const e = /* @__PURE__ */ new Error("The operation was aborted.");
	e.name = "AbortError";
	return e;
}
/** fetch, through the host. Relative URLs are relative to the page the app shows, on its server. */
function fetch$1(input, init = {}) {
	const req = new Request(input, init);
	return new Promise((resolve, reject) => {
		if (req.signal?.aborted) {
			reject(abortError());
			return;
		}
		const id = nextRequest$1++;
		const headers = req.headers;
		pending.set(id, {
			resolve,
			reject
		});
		req.signal?.addEventListener("abort", () => {
			if (pending.delete(id)) reject(abortError());
		});
		try {
			const body = wireBody(req.body, headers);
			host("http", JSON.stringify({
				id,
				method: req.method,
				url: req.url,
				headers: [...headers],
				...body,
				redirect: req.redirect
			}));
		} catch (err) {
			pending.delete(id);
			reject(err instanceof Error ? new TypeError(err.message) : err);
		}
	});
}
/** The app's server, from the host ('' when it has none). Experimental. */
function baseURL() {
	try {
		return String(host("base") ?? "");
	} catch {
		return "";
	}
}
/** Resolves a URL against the page the app shows. Experimental. */
function resolve$1(url) {
	const base = here || baseURL() || "http://localhost/";
	return new URL(url, base).href;
}
/** Sets the URL the app shows (the router does). Experimental. */
function setHere(url) {
	here = url;
}
function domClass(name, test, statics = {}) {
	const C = class {
		static [Symbol.hasInstance](v) {
			return v instanceof NativeNode && test(v);
		}
	};
	Object.defineProperty(C, "name", { value: name });
	Object.assign(C, statics);
	if (g$4[name] === void 0) g$4[name] = C;
}
function vibrate(pattern) {
	const list = (Array.isArray(pattern) ? pattern : [pattern]).map((n) => Math.max(0, Math.min(1e4, Math.floor(Number(n) || 0))));
	record([
		19,
		0,
		"vibrate:" + (list.some((n) => n > 0) ? list.join(",") : "")
	]);
	return true;
}
var Headers, FormData$1, Request, Response, pending, nextRequest$1, here, loc, g$4, wrapped, capturing, body, head, isElement, svgTags, NoObserver;
var init_web = __esmMin((() => {
	init_timers();
	init_renderer();
	init_blob();
	Headers = class Headers {
		#map = /* @__PURE__ */ new Map();
		constructor(init) {
			if (!init) return;
			if (init instanceof Headers) init.forEach((v, k) => this.append(k, v));
			else if (typeof init[Symbol.iterator] === "function") for (const [k, v] of init) this.append(k, v);
			else for (const [k, v] of Object.entries(init)) this.append(k, v);
		}
		append(k, v) {
			const key = String(k).toLowerCase();
			const old = this.#map.get(key);
			this.#map.set(key, old === void 0 ? String(v) : `${old}, ${v}`);
		}
		set(k, v) {
			this.#map.set(String(k).toLowerCase(), String(v));
		}
		get(k) {
			return this.#map.get(String(k).toLowerCase()) ?? null;
		}
		has(k) {
			return this.#map.has(String(k).toLowerCase());
		}
		delete(k) {
			this.#map.delete(String(k).toLowerCase());
		}
		forEach(fn) {
			for (const [k, v] of [...this.#map].sort()) fn(v, k, this);
		}
		*entries() {
			yield* [...this.#map].sort();
		}
		*keys() {
			for (const [k] of this.entries()) yield k;
		}
		*values() {
			for (const [, v] of this.entries()) yield v;
		}
		[Symbol.iterator]() {
			return this.entries();
		}
		getSetCookie() {
			return [];
		}
	};
	FormData$1 = class {
		#list = [];
		constructor(form, submitter) {
			if (!form) return;
			for (const el of form.querySelectorAll("input, textarea, select, button")) {
				const name = el.name;
				if (!name || el.disabled || el.closest("fieldset[disabled]")) continue;
				const tag = el.tag;
				const type = el.type;
				if (tag === "button" || type === "submit" || type === "image" || type === "reset" || type === "button") {
					if (el === submitter) this.#list.push([name, el.value || String(el.attrs.value ?? "")]);
					continue;
				}
				if (type === "checkbox" || type === "radio") {
					if (el.checked) this.#list.push([name, el.attrs.value != null && el.attrs.value !== "" ? String(el.attrs.value) : "on"]);
					continue;
				}
				if (type === "file") {
					const files = el.files ?? [];
					if (files.length === 0) this.#list.push([name, new File([], "", { type: "application/octet-stream" })]);
					for (const f of files) this.#list.push([name, f]);
					continue;
				}
				if (tag === "select" && el.hasAttribute("multiple")) {
					for (const o of el.selectedOptions) this.#list.push([name, o.value]);
					continue;
				}
				this.#list.push([name, tag === "select" && !el.value ? selectedValue(el) : el.value]);
			}
		}
		append(k, v, filename) {
			this.#list.push([String(k), formValue(v, filename)]);
		}
		set(k, v, filename) {
			this.delete(k);
			this.append(k, v, filename);
		}
		get(k) {
			return this.#list.find(([n]) => n === k)?.[1] ?? null;
		}
		getAll(k) {
			return this.#list.filter(([n]) => n === k).map(([, v]) => v);
		}
		has(k) {
			return this.#list.some(([n]) => n === k);
		}
		delete(k) {
			this.#list = this.#list.filter(([n]) => n !== k);
		}
		forEach(fn) {
			for (const [k, v] of this.#list) fn(v, k, this);
		}
		*entries() {
			yield* this.#list;
		}
		*keys() {
			for (const [k] of this.#list) yield k;
		}
		*values() {
			for (const [, v] of this.#list) yield v;
		}
		[Symbol.iterator]() {
			return this.entries();
		}
		/** Whether a value is a file with a name or content (it is sent as multipart/form-data). Experimental. */
		hasFiles() {
			return this.#list.some(([, v]) => v instanceof File && (v.name !== "" || v.size > 0));
		}
	};
	Request = class Request {
		url;
		method;
		headers;
		body;
		redirect;
		signal;
		constructor(input, init = {}) {
			const from = input instanceof Request ? input : null;
			this.url = from ? from.url : resolve$1(String(input));
			this.method = (init.method ?? from?.method ?? "GET").toUpperCase();
			this.headers = new Headers(init.headers ?? from?.headers);
			this.body = init.body ?? from?.body ?? null;
			this.redirect = init.redirect ?? from?.redirect ?? "follow";
			this.signal = init.signal ?? from?.signal ?? null;
		}
	};
	Response = class Response {
		status;
		statusText;
		headers;
		url;
		redirected = false;
		type = "basic";
		/** The body as a stream isn't supported: readers fall back to text(). */
		body = null;
		bodyUsed = false;
		#text;
		constructor(body, init = {}) {
			this.#text = body ?? "";
			this.status = init.status ?? 200;
			this.statusText = init.statusText ?? "";
			this.headers = new Headers(init.headers);
			this.url = init.url ?? "";
		}
		get ok() {
			return this.status >= 200 && this.status < 300;
		}
		async text() {
			this.bodyUsed = true;
			return this.#text;
		}
		async json() {
			return JSON.parse(await this.text());
		}
		async arrayBuffer() {
			return new TextEncoder().encode(await this.text()).buffer;
		}
		clone() {
			return new Response(this.#text, {
				status: this.status,
				statusText: this.statusText,
				headers: this.headers,
				url: this.url
			});
		}
		static json(data, init = {}) {
			const headers = new Headers(init.headers);
			if (!headers.has("content-type")) headers.set("content-type", "application/json");
			return new Response(JSON.stringify(data), {
				...init,
				headers
			});
		}
	};
	pending = /* @__PURE__ */ new Map();
	nextRequest$1 = 1;
	here = "";
	loc = {
		get href() {
			return here || baseURL() || "http://localhost/";
		},
		set href(v) {
			Promise.resolve().then(() => (init_router_svelte(), router_svelte_exports)).then((r) => r.goto(v));
		},
		get origin() {
			return new URL(loc.href).origin;
		},
		get protocol() {
			return new URL(loc.href).protocol;
		},
		get host() {
			return new URL(loc.href).host;
		},
		get hostname() {
			return new URL(loc.href).hostname;
		},
		get port() {
			return new URL(loc.href).port;
		},
		get pathname() {
			return new URL(loc.href).pathname;
		},
		get search() {
			return new URL(loc.href).search;
		},
		get hash() {
			return new URL(loc.href).hash;
		},
		assign(v) {
			loc.href = v;
		},
		replace(v) {
			Promise.resolve().then(() => (init_router_svelte(), router_svelte_exports)).then((r) => r.goto(v, { replaceState: true }));
		},
		reload() {
			Promise.resolve().then(() => (init_router_svelte(), router_svelte_exports)).then((r) => r.invalidateAll());
		},
		toString() {
			return loc.href;
		}
	};
	g$4 = globalThis;
	g$4.fetch = fetch$1;
	g$4.Headers = Headers;
	g$4.Request = Request;
	g$4.Response = Response;
	g$4.FormData = FormData$1;
	g$4.location = loc;
	wrapped = /* @__PURE__ */ new WeakMap();
	capturing = (o) => typeof o === "boolean" ? o : !!o?.capture;
	body = null;
	head = null;
	g$4.document ??= {
		getElementById: byId,
		get activeElement() {
			return activeElement();
		},
		get documentElement() {
			return documentNode();
		},
		/** The page's scrolling element: scrollTop and scrollTo are the page's. */
		get scrollingElement() {
			return documentNode();
		},
		get body() {
			return body ??= new NativeNode("element", "body");
		},
		get head() {
			return head ??= new NativeNode("element", "head");
		},
		createElement,
		createTextNode: (data) => Object.assign(new NativeNode("text"), { text: String(data) }),
		querySelector: () => null,
		querySelectorAll: () => [],
		addEventListener(type, fn, options) {
			if (!fn) return;
			let f = typeof fn === "function" ? fn : wrapped.get(fn);
			if (!f) {
				const obj = fn;
				f = (e) => obj.handleEvent(e);
				wrapped.set(fn, f);
			}
			const list = documentListeners.get(type) ?? [];
			const capture = capturing(options);
			if (!list.some((l) => l.fn === f && l.capture === capture)) list.push({
				fn: f,
				capture
			});
			documentListeners.set(type, list);
		},
		removeEventListener(type, fn, options) {
			if (!fn) return;
			const f = typeof fn === "function" ? fn : wrapped.get(fn);
			const capture = capturing(options);
			const list = documentListeners.get(type);
			if (list) documentListeners.set(type, list.filter((l) => !(l.fn === f && l.capture === capture)));
		},
		execCommand: () => false,
		hasFocus: () => true,
		visibilityState: "visible",
		hidden: false,
		get title() {
			return "";
		},
		set title(_v) {}
	};
	isElement = (n) => n.kind === "element";
	svgTags = /* @__PURE__ */ new Set([
		"svg",
		"path",
		"circle",
		"rect",
		"line",
		"polyline",
		"polygon",
		"ellipse",
		"g",
		"use",
		"text",
		"defs"
	]);
	domClass("Node", () => true, {
		ELEMENT_NODE: 1,
		TEXT_NODE: 3,
		COMMENT_NODE: 8,
		DOCUMENT_POSITION_PRECEDING: 2,
		DOCUMENT_POSITION_FOLLOWING: 4,
		DOCUMENT_POSITION_CONTAINS: 8,
		DOCUMENT_POSITION_CONTAINED_BY: 16
	});
	domClass("Element", isElement);
	domClass("HTMLElement", (n) => isElement(n) && !svgTags.has(n.tag));
	domClass("SVGElement", (n) => isElement(n) && svgTags.has(n.tag));
	domClass("SVGAElement", () => false);
	for (const [name, tag] of [
		["HTMLInputElement", "input"],
		["HTMLTextAreaElement", "textarea"],
		["HTMLSelectElement", "select"],
		["HTMLButtonElement", "button"],
		["HTMLAnchorElement", "a"],
		["HTMLFormElement", "form"],
		["HTMLDialogElement", "dialog"],
		["HTMLImageElement", "img"],
		["HTMLLabelElement", "label"]
	]) domClass(name, (n) => n.tag === tag);
	NoObserver = class {
		observe() {}
		unobserve() {}
		disconnect() {}
		takeRecords() {
			return [];
		}
	};
	g$4.MutationObserver ??= NoObserver;
	g$4.getComputedStyle ??= (el) => el.style;
	g$4.navigator ??= { userAgent: "TernNative" };
	g$4.navigator.vibrate ??= vibrate;
}));
// ../../packages/tern/dist/server/intl.js
var MONTHS = [
	"January",
	"February",
	"March",
	"April",
	"May",
	"June",
	"July",
	"August",
	"September",
	"October",
	"November",
	"December"
];
var DAYS = [
	"Sunday",
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday"
];
function group(int) {
	return int.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
}
var NumberFormat = class {
	#o;
	constructor(_locale, options = {}) {
		this.#o = options;
	}
	format(value) {
		let n = Number(value);
		const o = this.#o;
		const sign = String(o.signDisplay ?? "auto");
		if (!Number.isFinite(n)) {
			if (Number.isNaN(n)) return "NaN";
			return (n < 0 ? sign === "never" ? "" : "-" : sign === "always" || sign === "exceptZero" ? "+" : "") + "∞";
		}
		const negative = n < 0 || Object.is(n, -0);
		let suffix = "";
		if (o.style === "percent") {
			n *= 100;
			suffix = "%";
		}
		const isCurrency = o.style === "currency";
		const explicit = o.maximumFractionDigits !== void 0 || o.minimumFractionDigits !== void 0;
		let max = o.maximumFractionDigits ?? (isCurrency ? 2 : o.style === "percent" ? 0 : 3);
		const min = o.minimumFractionDigits ?? (isCurrency ? 2 : 0);
		let abs = Math.abs(n);
		if (o.notation === "compact") {
			const long = o.compactDisplay === "long";
			const units = [
				[
					1e12,
					"T",
					" trillion"
				],
				[
					1e9,
					"B",
					" billion"
				],
				[
					1e6,
					"M",
					" million"
				],
				[
					1e3,
					"K",
					" thousand"
				]
			];
			const digits = (x) => explicit ? Math.max(min, Math.min(max, 20)) : x >= 10 || x === 0 ? 0 : Math.max(0, 1 - Math.floor(Math.log10(x)));
			const rounded = (x) => Number(x.toFixed(digits(x)));
			let unit = "";
			for (let i = 0; i < units.length; i++) {
				const [limit, short, name] = units[i];
				if (rounded(abs) >= limit) {
					abs /= limit;
					unit = long ? name : short;
					if (rounded(abs) >= 1e3 && i > 0) {
						abs /= 1e3;
						unit = long ? units[i - 1][2] : units[i - 1][1];
					}
					break;
				}
			}
			suffix = unit + suffix;
			max = digits(abs);
		}
		let s = abs.toFixed(o.notation === "compact" && !explicit ? max : Math.max(min, Math.min(max, 20)));
		if (s.includes(".")) {
			let [int, frac = ""] = s.split(".");
			while (frac.length > min && frac.endsWith("0")) frac = frac.slice(0, -1);
			s = frac ? `${int}.${frac}` : int;
		}
		const zero = !/[1-9]/.test(s);
		const [int, frac] = s.split(".");
		s = (o.useGrouping === false ? int : group(int)) + (frac ? `.${frac}` : "");
		if (isCurrency) {
			const code = String(o.currency ?? "USD").toUpperCase();
			s = (code === "USD" ? "$" : code === "EUR" ? "€" : code === "GBP" ? "£" : `${code} `) + s;
		}
		let prefix = "";
		switch (sign) {
			case "never": break;
			case "always":
				prefix = negative ? "-" : "+";
				break;
			case "exceptZero":
				prefix = zero ? "" : negative ? "-" : "+";
				break;
			case "negative":
				prefix = negative && !zero ? "-" : "";
				break;
			default: prefix = negative ? "-" : "";
		}
		return prefix + s + suffix;
	}
	formatToParts(value) {
		return [{
			type: "literal",
			value: this.format(value)
		}];
	}
	resolvedOptions() {
		return {
			locale: "en-US",
			numberingSystem: "latn",
			...this.#o
		};
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var DateTimeFormat = class {
	#o;
	constructor(_locale, options = {}) {
		this.#o = options;
	}
	format(value) {
		const d = value === void 0 ? /* @__PURE__ */ new Date() : new Date(value);
		if (Number.isNaN(d.getTime())) return "Invalid Date";
		const o = this.#o;
		const utc = o.timeZone === "UTC";
		const get = {
			y: utc ? d.getUTCFullYear() : d.getFullYear(),
			m: utc ? d.getUTCMonth() : d.getMonth(),
			d: utc ? d.getUTCDate() : d.getDate(),
			w: utc ? d.getUTCDay() : d.getDay(),
			h: utc ? d.getUTCHours() : d.getHours(),
			min: utc ? d.getUTCMinutes() : d.getMinutes()
		};
		const hasDate = o.year || o.month || o.day || o.weekday || o.dateStyle;
		const hasTime = o.hour || o.minute || o.timeStyle;
		const parts = [];
		if (hasDate || !hasTime) {
			const all = !(o.year || o.month || o.day || o.weekday || o.dateStyle);
			const month = o.month ?? (o.dateStyle ? "short" : all ? "numeric" : void 0);
			const showDay = o.day !== void 0 || !!o.dateStyle || all;
			const showYear = o.year !== void 0 || !!o.dateStyle || all;
			let date;
			if (month === "numeric" || month === "2-digit") date = [
				get.m + 1,
				showDay ? get.d : null,
				showYear ? get.y : null
			].filter((x) => x !== null).join("/");
			else if (month) date = (month === "long" ? MONTHS[get.m] : month === "narrow" ? MONTHS[get.m][0] : MONTHS[get.m].slice(0, 3)) + (showDay ? ` ${get.d}` : "") + (showYear ? showDay ? `, ${get.y}` : ` ${get.y}` : "");
			else date = [showDay ? String(get.d) : "", showYear ? String(get.y) : ""].filter(Boolean).join(" ");
			if (o.weekday) {
				const w = DAYS[get.w];
				const name = o.weekday === "long" ? w : o.weekday === "narrow" ? w[0] : w.slice(0, 3);
				parts.push(date ? name + "," : name);
			}
			if (date) parts.push(date);
		}
		if (hasTime) {
			const h12 = o.hour12 !== false;
			const hour = h12 ? get.h % 12 || 12 : get.h;
			const mm = String(get.min).padStart(2, "0");
			parts.push(`${hour}:${mm}${h12 ? get.h < 12 ? " AM" : " PM" : ""}`);
		}
		return parts.join(" ");
	}
	formatToParts(value) {
		return [{
			type: "literal",
			value: this.format(value)
		}];
	}
	formatRange(a, b) {
		return `${this.format(a)} – ${this.format(b)}`;
	}
	resolvedOptions() {
		return {
			locale: "en-US",
			calendar: "gregory",
			numberingSystem: "latn",
			timeZone: "UTC",
			...this.#o
		};
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var PluralRules = class {
	select(n) {
		return n === 1 ? "one" : "other";
	}
	resolvedOptions() {
		return {
			locale: "en-US",
			pluralCategories: ["one", "other"]
		};
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var Collator = class {
	#numeric;
	constructor(_locale, options = {}) {
		this.#numeric = options.numeric === true;
	}
	compare = (a, b) => {
		if (this.#numeric) {
			const na = Number(a);
			const nb = Number(b);
			if (!Number.isNaN(na) && !Number.isNaN(nb)) return na - nb;
		}
		const x = String(a).toLowerCase();
		const y = String(b).toLowerCase();
		return x < y ? -1 : x > y ? 1 : 0;
	};
	resolvedOptions() {
		return {
			locale: "en-US",
			usage: "sort",
			sensitivity: "variant"
		};
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var RelativeTimeFormat = class {
	format(value, unit) {
		const u = unit.replace(/s$/, "");
		const n = Math.abs(value);
		const label = `${n} ${u}${n === 1 ? "" : "s"}`;
		return value < 0 ? `${label} ago` : `in ${label}`;
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var ListFormat = class {
	#type;
	constructor(_locale, options = {}) {
		this.#type = options.type === "disjunction" ? "or" : "and";
	}
	format(list) {
		const items = [...list];
		if (items.length < 3) return items.join(` ${this.#type} `);
		return `${items.slice(0, -1).join(", ")}, ${this.#type} ${items[items.length - 1]}`;
	}
	static supportedLocalesOf() {
		return ["en-US"];
	}
};
var Locale = class {
	baseName;
	language;
	region;
	constructor(tag = "en-US") {
		this.baseName = String(tag);
		const [language, region] = this.baseName.split(/[-_]/);
		this.language = language || "en";
		this.region = region;
	}
	get weekInfo() {
		return this.getWeekInfo();
	}
	getWeekInfo() {
		return {
			firstDay: 7,
			weekend: [6, 7],
			minimalDays: 1
		};
	}
	maximize() {
		return this;
	}
	minimize() {
		return this;
	}
	toString() {
		return this.baseName;
	}
};
var Segmenter = class {
	segment(input) {
		return [...input].map((segment, index) => ({
			segment,
			index,
			input
		}));
	}
};
var IntlShim = {
	NumberFormat,
	DateTimeFormat,
	PluralRules,
	Collator,
	RelativeTimeFormat,
	ListFormat,
	Locale,
	Segmenter,
	getCanonicalLocales: (l) => l === void 0 ? [] : Array.isArray(l) ? l : [l],
	supportedValuesOf: () => []
};
// ../../packages/tern/dist/server/url.js
var SPECIAL = {
	"http:": "80",
	"https:": "443",
	"ws:": "80",
	"wss:": "443",
	"ftp:": "21",
	"file:": ""
};
var C0 = (c) => c < 32 || c > 126;
var FRAGMENT = (c) => C0(c) || c === 32 || c === 34 || c === 60 || c === 62 || c === 96;
var QUERY = (c) => C0(c) || c === 32 || c === 34 || c === 35 || c === 60 || c === 62;
var SPECIAL_QUERY = (c) => QUERY(c) || c === 39;
var PATH = (c) => QUERY(c) || c === 63 || c === 96 || c === 123 || c === 125 || c === 94;
var USERINFO = (c) => PATH(c) || c === 47 || c === 58 || c === 59 || c === 61 || c === 64 || c >= 91 && c <= 93 || c === 124;
var FORM = (c) => !(c >= 48 && c <= 57 || c >= 65 && c <= 90 || c >= 97 && c <= 122 || c === 42 || c === 45 || c === 46 || c === 95);
var encoder = typeof TextEncoder === "function" ? new TextEncoder() : null;
function utf8(s) {
	if (encoder) return [...encoder.encode(s)];
	const out = [];
	for (const ch of s) {
		let c = ch.codePointAt(0);
		if (c >= 55296 && c <= 57343) c = 65533;
		if (c < 128) out.push(c);
		else if (c < 2048) out.push(192 | c >> 6, 128 | c & 63);
		else if (c < 65536) out.push(224 | c >> 12, 128 | c >> 6 & 63, 128 | c & 63);
		else out.push(240 | c >> 18, 128 | c >> 12 & 63, 128 | c >> 6 & 63, 128 | c & 63);
	}
	return out;
}
var HEX = "0123456789ABCDEF";
function encode(s, set, spaceAsPlus = false) {
	let out = "";
	for (const ch of s) {
		const c = ch.codePointAt(0);
		if (c < 128 && !set(c)) {
			out += ch;
			continue;
		}
		if (spaceAsPlus && c === 32) {
			out += "+";
			continue;
		}
		for (const b of utf8(ch)) out += "%" + HEX[b >> 4] + HEX[b & 15];
	}
	return out;
}
function decode(s) {
	const bytes = [];
	for (let i = 0; i < s.length; i++) {
		const c = s.charCodeAt(i);
		if (c === 37 && /^[0-9a-fA-F]{2}$/.test(s.slice(i + 1, i + 3))) {
			bytes.push(parseInt(s.slice(i + 1, i + 3), 16));
			i += 2;
		} else if (c < 128) bytes.push(c);
		else bytes.push(...utf8(s[i] + (c >= 55296 && c <= 56319 ? s[++i] ?? "" : "")));
	}
	return decodeUTF8(bytes);
}
function decodeUTF8(bytes) {
	let out = "";
	for (let i = 0; i < bytes.length;) {
		const b = bytes[i];
		let n = 0;
		let c = 0;
		if (b < 128) [n, c] = [0, b];
		else if (b >= 194 && b < 224) [n, c] = [1, b & 31];
		else if (b >= 224 && b < 240) [n, c] = [2, b & 15];
		else if (b >= 240 && b < 245) [n, c] = [3, b & 7];
		else {
			out += "�";
			i++;
			continue;
		}
		let ok = i + n < bytes.length + 0 || n === 0;
		for (let k = 1; k <= n && ok; k++) {
			const cb = bytes[i + k];
			if (cb === void 0 || (cb & 192) !== 128) ok = false;
			else c = c << 6 | cb & 63;
		}
		if (!ok) {
			out += "�";
			i++;
			continue;
		}
		out += String.fromCodePoint(c);
		i += n + 1;
	}
	return out;
}
function invalid(input) {
	return /* @__PURE__ */ new TypeError(`Invalid URL: ${input}`);
}
function normalizePath(segments) {
	const out = [];
	for (let i = 0; i < segments.length; i++) {
		const seg = segments[i];
		const lower = seg.toLowerCase();
		const last = i === segments.length - 1;
		if (lower === ".." || lower === ".%2e" || lower === "%2e." || lower === "%2e%2e") {
			out.pop();
			if (last) out.push("");
		} else if (lower === "." || lower === "%2e") {
			if (last) out.push("");
		} else out.push(encode(seg, PATH));
	}
	return out;
}
function parseHost(host, special, input) {
	if (host.startsWith("[")) {
		if (!host.endsWith("]")) throw invalid(input);
		return host.toLowerCase();
	}
	if (!special) return encode(host, C0);
	const h = decode(host).toLowerCase();
	if (h === "" || /[\0\t\n\r #/:<>?@[\\\]^|%]/.test(h)) throw invalid(input);
	return ipv4(h) ?? h;
}
/** Normalizes IPv4 hosts written in decimal, hex or octal parts, as browsers do. */
function ipv4(h) {
	const parts = h.split(".");
	if (parts[parts.length - 1] === "") parts.pop();
	if (parts.length === 0 || parts.length > 4) return null;
	const last = parts[parts.length - 1];
	if (!/^(0x[0-9a-f]*|[0-9]+)$/.test(last)) return null;
	const nums = [];
	for (const p of parts) {
		let n;
		if (/^0x[0-9a-f]*$/.test(p)) n = p.length === 2 ? 0 : parseInt(p.slice(2), 16);
		else if (/^0[0-7]+$/.test(p)) n = parseInt(p.slice(1), 8);
		else if (/^[0-9]+$/.test(p)) n = parseInt(p, 10);
		else return null;
		nums.push(n);
	}
	let value = nums.pop();
	if (nums.some((n) => n > 255) || value >= 256 ** (4 - nums.length)) return null;
	nums.forEach((n, i) => value += n * 256 ** (3 - i));
	return [
		value >>> 24,
		value >>> 16 & 255,
		value >>> 8 & 255,
		value & 255
	].join(".");
}
function parse(input, base) {
	let rest = input.replace(/^[\u0000- ]+|[\u0000- ]+$/g, "").replace(/[\t\n\r]/g, "");
	let fragment = null;
	const hashAt = rest.indexOf("#");
	if (hashAt >= 0) {
		fragment = encode(rest.slice(hashAt + 1), FRAGMENT);
		rest = rest.slice(0, hashAt);
	}
	const scheme = /^([a-zA-Z][a-zA-Z0-9+.-]*):/.exec(rest);
	if (!scheme) {
		if (!base) throw invalid(input);
		return resolve(rest, fragment, base, input);
	}
	const protocol = scheme[1].toLowerCase() + ":";
	rest = rest.slice(scheme[0].length);
	const special = protocol in SPECIAL;
	if (special && base && base.protocol === protocol && !rest.startsWith("/") && !rest.startsWith("\\")) return resolve(rest, fragment, base, input);
	if (protocol === "file:") {
		if (/^[/\\]{2}/.test(rest)) return withAuthority(protocol, rest.slice(2), fragment, input, true);
		return withAuthority(protocol, rest.replace(/^[/\\]?/, "/"), fragment, input, true);
	}
	if (special) return withAuthority(protocol, rest.replace(/^[/\\]*/, ""), fragment, input, false);
	if (rest.startsWith("//")) return withAuthority(protocol, rest.slice(2), fragment, input, false);
	if (rest.startsWith("/")) {
		const { path, query } = splitQuery(rest, false);
		return {
			protocol,
			username: "",
			password: "",
			hostname: "",
			hasHost: false,
			port: "",
			path: normalizePath(path.slice(1).split("/")),
			opaque: null,
			query,
			fragment
		};
	}
	const { path, query } = splitQuery(rest, false);
	return {
		protocol,
		username: "",
		password: "",
		hostname: "",
		hasHost: false,
		port: "",
		path: [],
		opaque: encode(path, C0),
		query,
		fragment
	};
}
function splitQuery(s, special) {
	const q = s.indexOf("?");
	if (q < 0) return {
		path: s,
		query: null
	};
	return {
		path: s.slice(0, q),
		query: encode(s.slice(q + 1), special ? SPECIAL_QUERY : QUERY)
	};
}
function withAuthority(protocol, rest, fragment, input, file) {
	const special = protocol in SPECIAL;
	const end = rest.search(special ? /[/\\?]/ : /[/?]/);
	const authority = end < 0 ? rest : rest.slice(0, end);
	let tail = end < 0 ? "" : rest.slice(end);
	if (special) tail = tail.replace(/^[^?]*/, (m) => m.replace(/\\/g, "/"));
	let username = "";
	let password = "";
	let hostport = authority;
	const at = authority.lastIndexOf("@");
	if (at >= 0) {
		const userinfo = authority.slice(0, at);
		hostport = authority.slice(at + 1);
		const colon = userinfo.indexOf(":");
		username = encode(colon < 0 ? userinfo : userinfo.slice(0, colon), USERINFO);
		password = colon < 0 ? "" : encode(userinfo.slice(colon + 1), USERINFO);
	}
	let host = hostport;
	let port = "";
	const portMatch = /:([0-9]*)$/.exec(hostport);
	if (portMatch && !hostport.endsWith("]")) {
		host = hostport.slice(0, portMatch.index);
		if (portMatch[1]) {
			const n = parseInt(portMatch[1], 10);
			if (n > 65535) throw invalid(input);
			port = String(n);
		}
	} else if (/:[^\]]*$/.test(hostport) && !hostport.startsWith("[")) throw invalid(input);
	if (SPECIAL[protocol] === port) port = "";
	if (file && host.toLowerCase() === "localhost") host = "";
	if (special && !file && host === "") throw invalid(input);
	const hostname = host === "" ? "" : parseHost(host, special, input);
	const { path, query } = splitQuery(tail, special);
	const segments = path === "" ? special ? [""] : [] : normalizePath(path.slice(1).split("/"));
	return {
		protocol,
		username,
		password,
		hostname,
		hasHost: true,
		port,
		path: segments,
		opaque: null,
		query,
		fragment
	};
}
function resolve(rest, fragment, base, input) {
	const special = base.protocol in SPECIAL;
	if (special) rest = rest.replace(/\\/g, "/");
	if (base.opaque !== null) {
		if (rest !== "" || fragment === null) throw invalid(input);
		return {
			...base,
			fragment
		};
	}
	if (rest.startsWith("//")) return withAuthority(base.protocol, rest.slice(2), fragment, input, base.protocol === "file:");
	if (rest === "") return {
		...base,
		path: [...base.path],
		fragment
	};
	if (rest.startsWith("?")) return {
		...base,
		path: [...base.path],
		query: encode(rest.slice(1), special ? SPECIAL_QUERY : QUERY),
		fragment
	};
	const { path, query } = splitQuery(rest, special);
	let segments;
	if (path.startsWith("/")) segments = path.slice(1).split("/");
	else segments = [...base.path.slice(0, -1), ...path.split("/")];
	return {
		...base,
		path: normalizePath(segments),
		query,
		fragment
	};
}
function serialize(p, excludeFragment = false) {
	let s = p.protocol;
	if (p.hasHost) {
		s += "//";
		if (p.username || p.password) s += p.username + (p.password ? ":" + p.password : "") + "@";
		s += p.hostname + (p.port ? ":" + p.port : "");
	} else if (p.opaque === null && p.path.length > 1 && p.path[0] === "") s += "/.";
	s += p.opaque ?? (p.path.length || p.hasHost ? "/" + p.path.join("/") : "");
	if (p.query !== null) s += "?" + p.query;
	if (!excludeFragment && p.fragment !== null) s += "#" + p.fragment;
	return s;
}
var URLSearchParams$1 = class {
	#list = [];
	#url = null;
	constructor(init) {
		if (init == null) return;
		if (typeof init === "string") this.#list = parseQuery(init.startsWith("?") ? init.slice(1) : init);
		else if (typeof init[Symbol.iterator] === "function") for (const pair of init) {
			const [k, v] = [...pair];
			if (pair.length !== 2 && [...pair].length !== 2) throw new TypeError("Each pair needs a name and a value");
			this.#list.push([String(k), String(v)]);
		}
		else for (const [k, v] of Object.entries(init)) this.#list.push([k, String(v)]);
	}
	/** @internal Links the params to their URL, so changes update it. */
	static _link(params, url, query) {
		params.#url = url;
		params.#list = query ? parseQuery(query) : [];
	}
	/** @internal */
	static _reset(params, query) {
		params.#list = query ? parseQuery(query) : [];
	}
	#update() {
		if (this.#url) URL$1._setQuery(this.#url, this.toString());
	}
	get size() {
		return this.#list.length;
	}
	append(name, value) {
		this.#list.push([String(name), String(value)]);
		this.#update();
	}
	delete(name, value) {
		this.#list = this.#list.filter(([k, v]) => !(k === name && (value === void 0 || v === String(value))));
		this.#update();
	}
	get(name) {
		return this.#list.find(([k]) => k === name)?.[1] ?? null;
	}
	getAll(name) {
		return this.#list.filter(([k]) => k === name).map(([, v]) => v);
	}
	has(name, value) {
		return this.#list.some(([k, v]) => k === name && (value === void 0 || v === String(value)));
	}
	set(name, value) {
		const i = this.#list.findIndex(([k]) => k === name);
		if (i < 0) this.#list.push([String(name), String(value)]);
		else {
			this.#list[i] = [String(name), String(value)];
			this.#list = this.#list.filter(([k], j) => j <= i || k !== name);
		}
		this.#update();
	}
	sort() {
		this.#list = this.#list.map((e, i) => [e, i]).sort(([a, i], [b, j]) => a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : i - j).map(([e]) => e);
		this.#update();
	}
	forEach(fn, thisArg) {
		for (const [k, v] of this.#list) fn.call(thisArg, v, k, this);
	}
	*entries() {
		for (const [k, v] of this.#list) yield [k, v];
	}
	*keys() {
		for (const [k] of this.#list) yield k;
	}
	*values() {
		for (const [, v] of this.#list) yield v;
	}
	[Symbol.iterator]() {
		return this.entries();
	}
	toString() {
		return this.#list.map(([k, v]) => encode(k, FORM, true) + "=" + encode(v, FORM, true)).join("&");
	}
	get [Symbol.toStringTag]() {
		return "URLSearchParams";
	}
};
function parseQuery(q) {
	const out = [];
	for (const part of q.split("&")) {
		if (!part) continue;
		const eq = part.indexOf("=");
		const k = eq < 0 ? part : part.slice(0, eq);
		const v = eq < 0 ? "" : part.slice(eq + 1);
		out.push([decode(k.replace(/\+/g, " ")), decode(v.replace(/\+/g, " "))]);
	}
	return out;
}
var URL$1 = class URL$1 {
	#p;
	#params = null;
	constructor(url, base) {
		const b = base === void 0 ? void 0 : parse(String(base));
		this.#p = parse(String(url), b);
	}
	static canParse(url, base) {
		try {
			new URL$1(url, base);
			return true;
		} catch {
			return false;
		}
	}
	static parse(url, base) {
		try {
			return new URL$1(url, base);
		} catch {
			return null;
		}
	}
	/** @internal */
	static _setQuery(url, query) {
		url.#p.query = query === "" ? null : query;
	}
	get href() {
		return serialize(this.#p);
	}
	set href(v) {
		this.#p = parse(v);
		if (this.#params) URLSearchParams$1._reset(this.#params, this.#p.query);
	}
	get origin() {
		const p = this.#p;
		if (p.protocol in SPECIAL && p.protocol !== "file:") return p.protocol + "//" + p.hostname + (p.port ? ":" + p.port : "");
		if (p.protocol === "blob:") try {
			return new URL$1(p.opaque ?? "").origin;
		} catch {
			return "null";
		}
		return "null";
	}
	get protocol() {
		return this.#p.protocol;
	}
	set protocol(v) {
		const m = /^([a-zA-Z][a-zA-Z0-9+.-]*)/.exec(v);
		if (!m) return;
		const next = m[1].toLowerCase() + ":";
		if (next in SPECIAL !== this.#p.protocol in SPECIAL) return;
		this.#p.protocol = next;
		if (SPECIAL[next] === this.#p.port) this.#p.port = "";
	}
	get username() {
		return this.#p.username;
	}
	set username(v) {
		if (this.#p.hasHost && this.#p.hostname) this.#p.username = encode(v, USERINFO);
	}
	get password() {
		return this.#p.password;
	}
	set password(v) {
		if (this.#p.hasHost && this.#p.hostname) this.#p.password = encode(v, USERINFO);
	}
	get host() {
		return this.#p.hostname + (this.#p.port ? ":" + this.#p.port : "");
	}
	set host(v) {
		if (this.#p.opaque !== null) return;
		try {
			const next = parse(this.#p.protocol + "//" + v);
			this.#p.hostname = next.hostname;
			this.#p.port = next.port;
			this.#p.hasHost = true;
		} catch {}
	}
	get hostname() {
		return this.#p.hostname;
	}
	set hostname(v) {
		if (this.#p.opaque !== null) return;
		try {
			this.#p.hostname = parse(this.#p.protocol + "//" + v).hostname;
			this.#p.hasHost = true;
		} catch {}
	}
	get port() {
		return this.#p.port;
	}
	set port(v) {
		if (!this.#p.hostname || this.#p.protocol === "file:") return;
		const m = /^[0-9]*/.exec(String(v))[0];
		if (m === "") {
			if (String(v) === "") this.#p.port = "";
			return;
		}
		const n = parseInt(m, 10);
		if (n > 65535) return;
		this.#p.port = SPECIAL[this.#p.protocol] === String(n) ? "" : String(n);
	}
	get pathname() {
		const p = this.#p;
		return p.opaque ?? (p.path.length || p.hasHost ? "/" + p.path.join("/") : "");
	}
	set pathname(v) {
		if (this.#p.opaque !== null) return;
		const special = this.#p.protocol in SPECIAL;
		let s = String(v);
		if (special) s = s.replace(/\\/g, "/");
		s = s.replace(/[?#]/g, (c) => c === "?" ? "%3F" : "%23");
		this.#p.path = normalizePath((s.startsWith("/") ? s.slice(1) : s).split("/"));
	}
	get search() {
		return this.#p.query ? "?" + this.#p.query : "";
	}
	set search(v) {
		const s = String(v);
		const q = s.startsWith("?") ? s.slice(1) : s;
		this.#p.query = s === "" ? null : encode(q, this.#p.protocol in SPECIAL ? SPECIAL_QUERY : QUERY);
		if (this.#params) URLSearchParams$1._reset(this.#params, this.#p.query);
	}
	get searchParams() {
		if (!this.#params) {
			this.#params = new URLSearchParams$1();
			URLSearchParams$1._link(this.#params, this, this.#p.query);
		}
		return this.#params;
	}
	get hash() {
		return this.#p.fragment ? "#" + this.#p.fragment : "";
	}
	set hash(v) {
		const s = String(v);
		this.#p.fragment = s === "" ? null : encode(s.startsWith("#") ? s.slice(1) : s, FRAGMENT);
	}
	toString() {
		return this.href;
	}
	toJSON() {
		return this.href;
	}
	get [Symbol.toStringTag]() {
		return "URL";
	}
};
// ../../packages/tern/dist/server/web.js
var TextEncoderPolyfill = class {
	encoding = "utf-8";
	encode(input = "") {
		const out = [];
		for (const ch of String(input)) {
			let c = ch.codePointAt(0);
			if (c >= 55296 && c <= 57343) c = 65533;
			if (c < 128) out.push(c);
			else if (c < 2048) out.push(192 | c >> 6, 128 | c & 63);
			else if (c < 65536) out.push(224 | c >> 12, 128 | c >> 6 & 63, 128 | c & 63);
			else out.push(240 | c >> 18, 128 | c >> 12 & 63, 128 | c >> 6 & 63, 128 | c & 63);
		}
		return new Uint8Array(out);
	}
	encodeInto(input, dest) {
		const bytes = this.encode(input);
		const n = Math.min(bytes.length, dest.length);
		dest.set(bytes.subarray(0, n));
		return {
			read: n === bytes.length ? input.length : new TextDecoderPolyfill().decode(bytes.subarray(0, n)).length,
			written: n
		};
	}
};
var TextDecoderPolyfill = class {
	encoding;
	fatal;
	ignoreBOM;
	constructor(label = "utf-8", options = {}) {
		const l = String(label).toLowerCase();
		if (l !== "utf-8" && l !== "utf8" && l !== "unicode-1-1-utf-8") throw new RangeError(`TextDecoder: unsupported encoding "${label}"`);
		this.encoding = "utf-8";
		this.fatal = !!options.fatal;
		this.ignoreBOM = !!options.ignoreBOM;
	}
	decode(input) {
		if (input === void 0) return "";
		const b = input instanceof ArrayBuffer ? new Uint8Array(input) : new Uint8Array(input.buffer, input.byteOffset, input.byteLength);
		let out = "";
		let i = !this.ignoreBOM && b[0] === 239 && b[1] === 187 && b[2] === 191 ? 3 : 0;
		const bad = () => {
			if (this.fatal) throw new TypeError("TextDecoder: invalid UTF-8");
			out += "�";
		};
		while (i < b.length) {
			const x = b[i];
			let n;
			let c;
			if (x < 128) [n, c] = [0, x];
			else if (x >= 194 && x < 224) [n, c] = [1, x & 31];
			else if (x >= 224 && x < 240) [n, c] = [2, x & 15];
			else if (x >= 240 && x < 245) [n, c] = [3, x & 7];
			else {
				bad();
				i++;
				continue;
			}
			let k = 1;
			for (; k <= n; k++) {
				const y = b[i + k];
				if (y === void 0 || y < (k === 1 ? x === 224 ? 160 : x === 240 ? 144 : 128 : 128) || y > (k === 1 ? x === 237 ? 159 : x === 244 ? 143 : 191 : 191)) break;
				c = c << 6 | y & 63;
			}
			if (k <= n) {
				bad();
				i += k;
				continue;
			}
			out += String.fromCodePoint(c);
			i += n + 1;
		}
		return out;
	}
};
var EventPolyfill = class {
	type;
	bubbles;
	cancelable;
	composed;
	timeStamp = Date.now();
	defaultPrevented = false;
	target = null;
	currentTarget = null;
	/** @internal */
	_stop = false;
	constructor(type, init = {}) {
		this.type = String(type);
		this.bubbles = !!init.bubbles;
		this.cancelable = !!init.cancelable;
		this.composed = !!init.composed;
	}
	preventDefault() {
		if (this.cancelable) this.defaultPrevented = true;
	}
	stopPropagation() {}
	stopImmediatePropagation() {
		this._stop = true;
	}
};
var CustomEventPolyfill = class extends EventPolyfill {
	detail;
	constructor(type, init = {}) {
		super(type, init);
		this.detail = init.detail ?? null;
	}
};
var EventTargetPolyfill = class {
	#listeners = /* @__PURE__ */ new Map();
	addEventListener(type, fn, options) {
		if (!fn) return;
		const opts = typeof options === "object" ? options : {};
		if (opts.signal?.aborted) return;
		const list = this.#listeners.get(type) ?? [];
		if (list.some((l) => l.fn === fn)) return;
		list.push({
			fn,
			once: !!opts.once
		});
		this.#listeners.set(type, list);
		opts.signal?.addEventListener("abort", () => this.removeEventListener(type, fn));
	}
	removeEventListener(type, fn) {
		const list = this.#listeners.get(type);
		if (list) this.#listeners.set(type, list.filter((l) => l.fn !== fn));
	}
	dispatchEvent(event) {
		event.target = this;
		event.currentTarget = this;
		for (const l of [...this.#listeners.get(event.type) ?? []]) {
			if (l.once) this.removeEventListener(event.type, l.fn);
			if (typeof l.fn === "function") l.fn.call(this, event);
			else l.fn.handleEvent(event);
			if (event._stop) break;
		}
		event.currentTarget = null;
		return !event.defaultPrevented;
	}
};
var AbortSignalPolyfill = class AbortSignalPolyfill extends EventTargetPolyfill {
	aborted = false;
	reason = void 0;
	onabort = null;
	throwIfAborted() {
		if (this.aborted) throw this.reason;
	}
	static abort(reason) {
		const c = new AbortControllerPolyfill();
		c.abort(reason);
		return c.signal;
	}
	static timeout() {
		return new AbortSignalPolyfill();
	}
	static any(signals) {
		const c = new AbortControllerPolyfill();
		for (const s of signals) {
			if (s.aborted) {
				c.abort(s.reason);
				break;
			}
			s.addEventListener("abort", () => c.abort(s.reason), { once: true });
		}
		return c.signal;
	}
};
var AbortControllerPolyfill = class {
	signal = new AbortSignalPolyfill();
	abort(reason) {
		const s = this.signal;
		if (s.aborted) return;
		s.aborted = true;
		s.reason = reason ?? Object.assign(/* @__PURE__ */ new Error("This operation was aborted"), { name: "AbortError" });
		const e = new EventPolyfill("abort");
		s.onabort?.(e);
		s.dispatchEvent(e);
	}
};
/** An error as browsers' DOMException has it: name says what went wrong. */
function domError$2(name, message) {
	const D = globalThis.DOMException;
	if (typeof D === "function") return new D(message, name);
	return Object.assign(new Error(message), { name });
}
/** Whether array is a typed array of integers, which getRandomValues fills. */
function integerArray(array) {
	const g = globalThis;
	for (const name of [
		"Int8Array",
		"Uint8Array",
		"Uint8ClampedArray",
		"Int16Array",
		"Uint16Array",
		"Int32Array",
		"Uint32Array",
		"BigInt64Array",
		"BigUint64Array"
	]) {
		const C = g[name];
		if (typeof C === "function" && array instanceof C) return true;
	}
	return false;
}
/**
* crypto.getRandomValues: fills an integer typed array with random bytes
* from Go's crypto/rand, as browsers do from the system's source. Throws
* TypeMismatchError for other arrays and QuotaExceededError above 65536
* bytes; returns the same array.
*/
function getRandomValues(array) {
	if (!integerArray(array)) throw domError$2("TypeMismatchError", "Failed to execute 'getRandomValues' on 'Crypto': The provided ArrayBufferView is not an integer array type.");
	const view = array;
	if (view.byteLength > 65536) throw domError$2("QuotaExceededError", `Failed to execute 'getRandomValues' on 'Crypto': The ArrayBufferView's byte length (${view.byteLength}) exceeds the number of bytes of entropy available via this API (65536).`);
	if (typeof __tern_random !== "function") throw new Error("crypto.getRandomValues: no secure random source (__tern_random) in this engine");
	const bytes = new Uint8Array(view.buffer, view.byteOffset, view.byteLength);
	const hex = __tern_random(bytes.length);
	for (let i = 0; i < bytes.length; i++) bytes[i] = parseInt(hex.slice(i * 2, i * 2 + 2), 16);
	return array;
}
/** crypto.randomUUID: a version 4 UUID from getRandomValues, in lower case. */
function randomUUID() {
	const b = getRandomValues(/* @__PURE__ */ new Uint8Array(16));
	b[6] = b[6] & 15 | 64;
	b[8] = b[8] & 63 | 128;
	let h = "";
	for (let i = 0; i < 16; i++) h += (b[i] < 16 ? "0" : "") + b[i].toString(16);
	return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}
/** Installs every missing API on g (globalThis in the renderer). */
function install$1(g) {
	const define = (name, value) => {
		if (typeof g[name] === "undefined") Object.defineProperty(g, name, {
			value,
			writable: true,
			configurable: true,
			enumerable: false
		});
	};
	{
		let next = 1;
		const set = () => next++;
		const clear = () => {};
		define("setTimeout", set);
		define("setInterval", set);
		define("setImmediate", set);
		define("clearTimeout", clear);
		define("clearInterval", clear);
		define("clearImmediate", clear);
		define("requestAnimationFrame", void 0);
	}
	{
		const origin = Date.now();
		define("performance", {
			timeOrigin: origin,
			now: () => Date.now() - origin,
			mark: () => void 0,
			measure: () => void 0,
			getEntriesByName: () => [],
			getEntriesByType: () => [],
			clearMarks: () => {},
			clearMeasures: () => {}
		});
	}
	{
		const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
		define("btoa", (input) => {
			const s = String(input);
			let out = "";
			for (let i = 0; i < s.length; i += 3) {
				const codes = [
					s.charCodeAt(i),
					s.charCodeAt(i + 1),
					s.charCodeAt(i + 2)
				];
				for (const c of codes) if (c > 255) throw new Error("btoa: the string contains characters outside of Latin1");
				const [a, b, c] = codes;
				const n = a << 16 | (b || 0) << 8 | (c || 0);
				out += chars[n >> 18] + chars[n >> 12 & 63] + (i + 1 < s.length ? chars[n >> 6 & 63] : "=") + (i + 2 < s.length ? chars[n & 63] : "=");
			}
			return out;
		});
		define("atob", (input) => {
			let s = String(input).replace(/[\t\n\f\r ]/g, "");
			if (s.length % 4 === 0) s = s.replace(/==?$/, "");
			if (s.length % 4 === 1 || /[^A-Za-z0-9+/]/.test(s)) throw new Error("atob: the string is not correctly encoded");
			let out = "";
			let bits = 0;
			let acc = 0;
			for (const ch of s) {
				acc = acc << 6 | chars.indexOf(ch);
				bits += 6;
				if (bits >= 8) {
					bits -= 8;
					out += String.fromCharCode(acc >> bits & 255);
				}
			}
			return out;
		});
	}
	define("crypto", {
		getRandomValues,
		randomUUID
	});
	{
		const clone = (value, seen) => {
			if (typeof value !== "object" || value === null) {
				if (typeof value === "function" || typeof value === "symbol") throw new Error(`structuredClone: ${typeof value} could not be cloned`);
				return value;
			}
			if (seen.has(value)) return seen.get(value);
			let out;
			if (value instanceof Date) out = new Date(value.getTime());
			else if (value instanceof RegExp) out = new RegExp(value.source, value.flags);
			else if (value instanceof ArrayBuffer) out = value.slice(0);
			else if (ArrayBuffer.isView(value)) {
				const C = value.constructor;
				const buf = value.buffer.slice(value.byteOffset, value.byteOffset + value.byteLength);
				out = value instanceof DataView ? new DataView(buf) : new C(buf, 0, value.length);
			} else if (value instanceof Map) {
				const m = /* @__PURE__ */ new Map();
				seen.set(value, m);
				for (const [k, v] of value) m.set(clone(k, seen), clone(v, seen));
				return m;
			} else if (value instanceof Set) {
				const s = /* @__PURE__ */ new Set();
				seen.set(value, s);
				for (const v of value) s.add(clone(v, seen));
				return s;
			} else if (value instanceof Error) {
				const e = new value.constructor(value.message);
				if (value.stack) e.stack = value.stack;
				out = e;
			} else if (Array.isArray(value)) {
				const a = [];
				seen.set(value, a);
				value.forEach((v, i) => a[i] = clone(v, seen));
				return a;
			} else {
				const o = {};
				seen.set(value, o);
				for (const k of Object.keys(value)) o[k] = clone(value[k], seen);
				return o;
			}
			seen.set(value, out);
			return out;
		};
		define("structuredClone", (value) => clone(value, /* @__PURE__ */ new Map()));
	}
	define("TextEncoder", TextEncoderPolyfill);
	define("TextDecoder", TextDecoderPolyfill);
	define("Event", EventPolyfill);
	define("CustomEvent", CustomEventPolyfill);
	define("EventTarget", EventTargetPolyfill);
	define("AbortSignal", AbortSignalPolyfill);
	define("AbortController", AbortControllerPolyfill);
	define("fetch", () => Promise.reject(/* @__PURE__ */ new Error("fetch is not available during server rendering. Load data in a Go Load function, or fetch in onMount.")));
}
// ../../packages/tern/dist/server/polyfills.js
var g$3 = globalThis;
install$1(g$3);
if (typeof g$3.process === "undefined") g$3.process = {
	env: { NODE_ENV: "production" },
	browser: false,
	version: "",
	versions: {}
};
if (typeof g$3.URL === "undefined") {
	g$3.URL = URL$1;
	g$3.URLSearchParams = URLSearchParams$1;
}
if (typeof g$3.Intl === "undefined") {
	g$3.Intl = IntlShim;
	const NF = IntlShim.NumberFormat;
	const DF = IntlShim.DateTimeFormat;
	Object.defineProperty(Number.prototype, "toLocaleString", {
		value(locales, options) {
			return new NF(locales, options).format(Number(this));
		},
		configurable: true,
		writable: true
	});
	const dateMethod = (defaults) => function(locales, options) {
		return new DF(locales, {
			...defaults,
			...options
		}).format(this);
	};
	for (const [name, defaults] of [
		["toLocaleString", {
			dateStyle: "short",
			timeStyle: "medium"
		}],
		["toLocaleDateString", { dateStyle: "short" }],
		["toLocaleTimeString", { timeStyle: "medium" }]
	]) Object.defineProperty(Date.prototype, name, {
		value: dateMethod(defaults),
		configurable: true,
		writable: true
	});
}
if (typeof g$3.queueMicrotask !== "function") g$3.queueMicrotask = (fn) => void Promise.resolve().then(fn);
if (typeof g$3.console === "undefined") {
	const format = (args) => args.map((a) => {
		if (typeof a === "string") return a;
		if (a instanceof Error) {
			const head = `${a.name}: ${a.message}`;
			return a.stack ? a.stack.startsWith(head) ? a.stack : `${head}\n${a.stack}` : head;
		}
		try {
			return JSON.stringify(a);
		} catch {
			return String(a);
		}
	}).join(" ");
	const log = (level) => (...args) => {
		if (typeof __tern_log === "function") __tern_log(level, format(args));
	};
	g$3.console = {
		log: log("info"),
		info: log("info"),
		debug: log("debug"),
		warn: log("warn"),
		error: log("error"),
		trace: log("debug")
	};
}
// ../../packages/tern/dist/native/requests.js
init_renderer();
var requests = /* @__PURE__ */ new Map();
var nextRequest = 1;
/** The id the next request gets (ask's, watch's, request's). Experimental. */
function nextRequestId() {
	return nextRequest;
}
/** Asks the host for something (a device patch) and returns its answer. Experimental. */
function ask(api, args = {}) {
	return new Promise((answer) => {
		const id = nextRequest++;
		requests.set(id, {
			answer,
			keep: false
		});
		record([
			21,
			id,
			api,
			JSON.stringify(args)
		]);
	});
}
/**
* Asks Go for something answered like a device request (a native module's
* call): send makes the call with the request's id. Experimental.
*/
function request(send) {
	return new Promise((answer) => {
		const id = nextRequest++;
		requests.set(id, {
			answer,
			keep: false
		});
		try {
			send(id);
		} catch (e) {
			requests.delete(id);
			answer({
				error: "Error",
				message: e instanceof Error ? e.message : String(e)
			});
		}
	});
}
/** The error a device answer describes, as a DOMException. Experimental. */
function answerError(a) {
	const name = a.error ?? "UnknownError";
	const message = a.message ?? a.error ?? "failed";
	const D = globalThis.DOMException;
	if (D) return new D(message, name);
	const e = new Error(message);
	e.name = name;
	return e;
}
/** Asks the host for answers until stopped (a watch); returns its id. Experimental. */
function watch(api, args, answer) {
	const id = nextRequest++;
	requests.set(id, {
		answer,
		keep: true
	});
	record([
		21,
		id,
		api,
		JSON.stringify(args)
	]);
	return id;
}
/** Stops a watch, or forgets a request (stop is the host's API that ends it). Experimental. */
function stop(id, api) {
	if (!requests.delete(id) || !api) return;
	record([
		21,
		id,
		api,
		""
	]);
}
/** Delivers the host's answer to request id (JSON). Experimental. */
function settleDevice(id, body) {
	const r = requests.get(id);
	if (!r) return;
	if (!r.keep) requests.delete(id);
	let a;
	try {
		a = JSON.parse(body);
	} catch {
		a = {
			error: "UnknownError",
			message: `bad answer: ${body}`
		};
	}
	r.answer(a);
}
// ../../packages/tern/dist/native/webapis.js
init_blob();
init_timers();
init_renderer();
init_web();
var g$2 = globalThis;
/** A DOMException, as browsers reject with: name says what went wrong. */
var DOMExceptionShim = class extends Error {
	constructor(message = "", name = "Error") {
		super(message);
		this.name = name;
	}
};
g$2.DOMException ??= DOMExceptionShim;
function domError$1(name, message) {
	return new g$2.DOMException(message, name);
}
function failure$1(a) {
	return domError$1(a.error ?? "UnknownError", a.message ?? a.error ?? "failed");
}
var windowListeners = /* @__PURE__ */ new Map();
function fireWindow(type, extra = {}) {
	const e = {
		type,
		target: g$2,
		currentTarget: g$2,
		defaultPrevented: false,
		preventDefault() {},
		stopPropagation() {},
		...extra
	};
	const on = g$2["on" + type];
	if (typeof on === "function") on(e);
	for (const f of [...windowListeners.get(type) ?? []]) f(e);
}
g$2.window ??= g$2;
g$2.self ??= g$2;
g$2.addEventListener = (type, fn) => {
	if (!fn) return;
	const f = typeof fn === "function" ? fn : (e) => fn.handleEvent(e);
	const list = windowListeners.get(type) ?? [];
	list.push(f);
	windowListeners.set(type, list);
	if (type === "scroll" && list.length === 1) record([
		9,
		documentNode().id,
		"scroll"
	]);
};
g$2.removeEventListener = (type, fn) => {
	const list = windowListeners.get(type);
	if (list) windowListeners.set(type, list.filter((f) => f !== fn));
};
g$2.dispatchEvent = (e) => {
	fireWindow(e.type, e);
	return true;
};
var page = () => measure(null);
g$2.scrollTo = (x, y) => documentNode().scrollTo(x, y);
g$2.scroll = g$2.scrollTo;
g$2.scrollBy = (x, y) => documentNode().scrollBy(x, y);
for (const [name, get] of [
	["scrollX", () => page()?.sl ?? 0],
	["scrollY", () => page()?.st ?? 0],
	["pageXOffset", () => page()?.sl ?? 0],
	["pageYOffset", () => page()?.st ?? 0],
	["innerWidth", () => page()?.cw ?? 0],
	["innerHeight", () => page()?.ch ?? 0]
]) Object.defineProperty(g$2, name, {
	get,
	configurable: true
});
/** The page scrolled (the host told Go): window's scroll listeners hear it. Experimental. */
function windowScrolled() {
	fireWindow("scroll");
	for (const l of [...documentListeners.get("scroll") ?? []]) l.fn({
		type: "scroll",
		target: documentNode(),
		currentTarget: documentNode(),
		defaultPrevented: false,
		preventDefault() {},
		stopPropagation() {},
		waitUntil() {}
	});
}
var env = null;
function phone() {
	if (env) return env;
	try {
		env = JSON.parse(String(host("env")));
		Object.freeze(env.languages);
		return env;
	} catch {
		return {
			languages: ["en-US"],
			online: true
		};
	}
}
/** The phone's network changed (the host told Go). Experimental. */
function setOnline(online) {
	phone().online = online;
	fireWindow(online ? "online" : "offline");
}
g$2.navigator ??= { userAgent: "TernNative" };
var nav = g$2.navigator;
var getter = (name, get) => Object.defineProperty(nav, name, {
	get,
	configurable: true,
	enumerable: true
});
getter("language", () => phone().languages[0] ?? "en-US");
getter("languages", () => phone().languages);
getter("onLine", () => phone().online);
var watched = /* @__PURE__ */ new Set();
/** The web's MediaQueryList. Experimental. */
var MediaQueryList = class {
	media;
	onchange = null;
	/** @internal */
	_last;
	/** @internal */
	_listeners = [];
	constructor(media) {
		this.media = media;
		this._last = this.matches;
	}
	get matches() {
		try {
			return host("media", this.media) === true;
		} catch {
			return false;
		}
	}
	addEventListener(_type, fn) {
		this._listeners.push(fn);
		watched.add(this);
	}
	removeEventListener(_type, fn) {
		this._listeners = this._listeners.filter((f) => f !== fn);
	}
	addListener(fn) {
		this.addEventListener("change", fn);
	}
	removeListener(fn) {
		this.removeEventListener("change", fn);
	}
};
/** Media queries may match otherwise (dark mode changed). Experimental. */
function mediaChanged() {
	for (const q of watched) {
		const now = q.matches;
		if (now === q._last) continue;
		q._last = now;
		const e = {
			matches: now,
			media: q.media
		};
		q.onchange?.(e);
		for (const f of [...q._listeners]) f(e);
	}
}
g$2.matchMedia = (q) => {
	const l = new MediaQueryList(String(q));
	watched.add(l);
	return l;
};
var Storage = class {
	/** @internal */
	_area;
	constructor(area) {
		this._area = area;
	}
	get length() {
		return Number(host("storage", this._area, "length"));
	}
	key(i) {
		return host("storage", this._area, "key", Math.floor(Number(i) || 0)) ?? null;
	}
	getItem(k) {
		return host("storage", this._area, "get", String(k)) ?? null;
	}
	setItem(k, v) {
		if (host("storage", this._area, "set", String(k), String(v)) === false) throw domError$1("QuotaExceededError", `Setting the value of '${k}' exceeded the quota.`);
	}
	removeItem(k) {
		host("storage", this._area, "remove", String(k));
	}
	clear() {
		host("storage", this._area, "clear");
	}
};
function storage(area) {
	const s = new Storage(area);
	if (typeof Proxy !== "function") return s;
	return new Proxy(s, {
		get(t, k, r) {
			if (typeof k === "symbol" || k in t) return Reflect.get(t, k, r);
			return t.getItem(k) ?? void 0;
		},
		set(t, k, v) {
			if (typeof k === "symbol" || k in t) return Reflect.set(t, k, v);
			t.setItem(k, v);
			return true;
		},
		deleteProperty(t, k) {
			if (typeof k !== "symbol") t.removeItem(k);
			return true;
		},
		has(t, k) {
			return typeof k === "symbol" || k in t || t.getItem(k) !== null;
		},
		ownKeys(t) {
			return JSON.parse(String(host("storage", t._area, "keys")));
		},
		getOwnPropertyDescriptor(t, k) {
			if (typeof k === "symbol") return void 0;
			const v = t.getItem(k);
			return v === null ? void 0 : {
				value: v,
				writable: true,
				enumerable: true,
				configurable: true
			};
		}
	});
}
var local;
var session;
Object.defineProperty(g$2, "localStorage", {
	get: () => local ??= storage("local"),
	configurable: true
});
Object.defineProperty(g$2, "sessionStorage", {
	get: () => session ??= storage("session"),
	configurable: true
});
g$2.Storage ??= Storage;
/** The web's GeolocationPositionError. Experimental. */
var GeolocationPositionError = class {
	code;
	message;
	static PERMISSION_DENIED = 1;
	static POSITION_UNAVAILABLE = 2;
	static TIMEOUT = 3;
	PERMISSION_DENIED = 1;
	POSITION_UNAVAILABLE = 2;
	TIMEOUT = 3;
	constructor(code, message) {
		this.code = code;
		this.message = message;
	}
};
g$2.GeolocationPositionError ??= GeolocationPositionError;
var lastPosition = null;
function position(v) {
	const p = v;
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
			}
		},
		timestamp: p.timestamp,
		toJSON() {
			return {
				coords: pos.coords.toJSON(),
				timestamp: pos.timestamp
			};
		}
	};
	lastPosition = pos;
	return pos;
}
function positionError(a) {
	const code = a.code === 1 || a.code === 3 ? a.code : 2;
	return new GeolocationPositionError(code, a.message ?? (code === 1 ? "User denied Geolocation" : "Position unavailable"));
}
var watches$1 = /* @__PURE__ */ new Map();
var geolocation = {
	getCurrentPosition(success, error, options = {}) {
		const maxAge = Math.max(0, Number(options.maximumAge) || 0);
		const timeout = options.timeout === void 0 ? 1e400 : Math.max(0, Number(options.timeout) || 0);
		if (lastPosition && maxAge > 0 && Date.now() - lastPosition.timestamp <= maxAge) {
			const p = lastPosition;
			setTimeout(() => success(p), 0);
			return;
		}
		if (timeout === 0) {
			setTimeout(() => error?.(new GeolocationPositionError(3, "Timeout expired")), 0);
			return;
		}
		const id = nextRequestId();
		let timer = 0;
		ask("geo.get", {
			high: !!options.enableHighAccuracy,
			maxAge
		}).then((a) => {
			clearTimeout(timer);
			if (a.error) error?.(positionError(a));
			else success(position(a.value));
		});
		if (timeout !== 1e400) timer = setTimeout(() => {
			stop(id, "geo.stop");
			error?.(new GeolocationPositionError(3, "Timeout expired"));
		}, timeout);
	},
	watchPosition(success, error, options = {}) {
		const timeout = options.timeout === void 0 ? 1e400 : Math.max(0, Number(options.timeout) || 0);
		let timer = 0;
		const arm = () => {
			clearTimeout(timer);
			if (timeout !== 1e400) timer = setTimeout(() => error?.(new GeolocationPositionError(3, "Timeout expired")), timeout);
		};
		const id = watch("geo.watch", { high: !!options.enableHighAccuracy }, (a) => {
			if (a.error) {
				const e = positionError(a);
				if (e.code === 1) geolocation.clearWatch(id);
				error?.(e);
				return;
			}
			arm();
			success(position(a.value));
		});
		watches$1.set(id, { stopTimer: () => clearTimeout(timer) });
		arm();
		return id;
	},
	clearWatch(id) {
		const w = watches$1.get(id);
		if (!w) return;
		watches$1.delete(id);
		w.stopTimer();
		stop(id, "geo.stop");
	}
};
var clipboard = {
	async writeText(text) {
		const a = await ask("clip.write", { text: String(text) });
		if (a.error) throw failure$1(a);
	},
	async readText() {
		const a = await ask("clip.read");
		if (a.error) throw failure$1(a);
		return String(a.value ?? "");
	}
};
var sharing = false;
/** The most files one share takes, and their total size: a share sheet isn't a backup tool. */
var maxShareFiles = 64;
var maxShareBytes = 256 << 20;
function shareableFiles(files) {
	if (files === void 0) return true;
	if (!Array.isArray(files) && !(files && typeof files.length === "number")) return false;
	const list = Array.from(files);
	if (list.length > maxShareFiles) return false;
	let total = 0;
	for (const f of list) {
		if (!(f instanceof File) || !f.name) return false;
		total += f.size;
	}
	return total <= maxShareBytes;
}
function shareable(d) {
	if (!d || typeof d !== "object") return false;
	if (!shareableFiles(d.files)) return false;
	if (d.url !== void 0) try {
		resolve$1(String(d.url));
	} catch {
		return false;
	}
	return d.title !== void 0 || d.text !== void 0 || d.url !== void 0 || (d.files?.length ?? 0) > 0;
}
/** A shared file on disk: Go copies or writes it under its own name. */
function shareFile(f) {
	const src = !f._data && f._path ? f._path : "";
	return {
		path: String(host("file", "share", f.name, src, src ? "" : toBase64(f._bytes()))),
		name: f.name,
		type: f.type || "application/octet-stream"
	};
}
async function share(d) {
	if (!shareable(d)) {
		if (d?.files !== void 0 && !shareableFiles(d.files)) throw domError$1("NotAllowedError", "These files can't be shared");
		throw new TypeError("navigator.share: give a title, text, url or files");
	}
	if (sharing) throw domError$1("InvalidStateError", "A share is already in progress");
	sharing = true;
	try {
		const files = Array.from(d.files ?? []).map(shareFile);
		const a = await ask("share", {
			title: d.title === void 0 ? "" : String(d.title),
			text: d.text === void 0 ? "" : String(d.text),
			url: d.url === void 0 ? "" : resolve$1(String(d.url)),
			files
		});
		if (a.error) throw failure$1(a);
	} finally {
		sharing = false;
	}
}
nav.geolocation = geolocation;
nav.clipboard = clipboard;
nav.share = share;
nav.canShare = (d) => shareable(d);
var b64url$1 = (b) => toBase64(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
function unb64url(s) {
	const t = String(s ?? "").replace(/-/g, "+").replace(/_/g, "/");
	const u = fromBase64(t + "=".repeat((4 - t.length % 4) % 4));
	return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
}
function bytesOf(v) {
	if (v instanceof ArrayBuffer) return new Uint8Array(v);
	if (ArrayBuffer.isView(v)) return new Uint8Array(v.buffer, v.byteOffset, v.byteLength);
	throw new TypeError("expected an ArrayBuffer or a view of one");
}
var descriptors = (ds) => (ds ?? []).map((d) => ({
	type: d.type ?? "public-key",
	id: b64url$1(bytesOf(d.id)),
	...d.transports ? { transports: d.transports } : {}
}));
/** The relying party when the options name none: the server's host, as a browser uses the page's. */
function serverHost() {
	try {
		return new URL(resolve$1("/")).hostname;
	} catch {
		return "";
	}
}
/** PublicKeyCredentialCreationOptions as JSON (WebAuthn's PublicKeyCredentialCreationOptionsJSON). */
function creationJSON(o) {
	const rp = { ...o.rp };
	if (!rp.id) rp.id = serverHost();
	const user = o.user;
	const out = {
		rp,
		user: {
			id: b64url$1(bytesOf(user.id)),
			name: String(user.name ?? ""),
			displayName: String(user.displayName ?? "")
		},
		challenge: b64url$1(bytesOf(o.challenge)),
		pubKeyCredParams: o.pubKeyCredParams ?? [],
		excludeCredentials: descriptors(o.excludeCredentials),
		authenticatorSelection: o.authenticatorSelection ?? {},
		attestation: o.attestation ?? "none"
	};
	if (o.timeout !== void 0) out.timeout = Number(o.timeout);
	return out;
}
/** PublicKeyCredentialRequestOptions as JSON (WebAuthn's PublicKeyCredentialRequestOptionsJSON). */
function requestJSON(o) {
	const out = {
		challenge: b64url$1(bytesOf(o.challenge)),
		rpId: o.rpId ? String(o.rpId) : serverHost(),
		allowCredentials: descriptors(o.allowCredentials),
		userVerification: o.userVerification ?? "preferred"
	};
	if (o.timeout !== void 0) out.timeout = Number(o.timeout);
	return out;
}
/** A passkey the host made or used, as WebAuthn's PublicKeyCredential. */
var PublicKeyCredential = class {
	id;
	rawId;
	type = "public-key";
	authenticatorAttachment;
	response;
	#json;
	constructor(json) {
		this.#json = json;
		this.id = String(json.id ?? "");
		this.rawId = unb64url(json.rawId ?? json.id);
		this.authenticatorAttachment = json.authenticatorAttachment ?? "platform";
		const r = json.response ?? {};
		const clientDataJSON = unb64url(r.clientDataJSON);
		if (r.attestationObject !== void 0) {
			const authData = r.authenticatorData === void 0 ? null : unb64url(r.authenticatorData);
			this.response = {
				clientDataJSON,
				attestationObject: unb64url(r.attestationObject),
				getTransports: () => r.transports ?? ["internal", "hybrid"],
				getAuthenticatorData: () => authData,
				getPublicKey: () => r.publicKey === void 0 ? null : unb64url(r.publicKey),
				getPublicKeyAlgorithm: () => r.publicKeyAlgorithm ?? -7
			};
		} else this.response = {
			clientDataJSON,
			authenticatorData: unb64url(r.authenticatorData),
			signature: unb64url(r.signature),
			userHandle: r.userHandle ? unb64url(r.userHandle) : null
		};
	}
	getClientExtensionResults() {
		return this.#json.clientExtensionResults ?? {};
	}
	toJSON() {
		return this.#json;
	}
	static isUserVerifyingPlatformAuthenticatorAvailable() {
		return Promise.resolve(!!phone().passkeys);
	}
	static isConditionalMediationAvailable() {
		return Promise.resolve(false);
	}
	static async getClientCapabilities() {
		const on = !!phone().passkeys;
		return {
			passkeyPlatformAuthenticator: on,
			userVerifyingPlatformAuthenticator: on,
			conditionalGet: false,
			conditionalCreate: false,
			hybridTransport: on
		};
	}
};
var asking = false;
async function passkey(api, options) {
	if (!options?.publicKey) throw domError$1("NotSupportedError", "Only publicKey credentials are supported");
	if (options.signal?.aborted) throw domError$1("AbortError", "The operation was aborted");
	if (options.mediation === "conditional") throw domError$1("NotSupportedError", "Conditional mediation is not supported");
	if (!phone().passkeys) throw domError$1("NotSupportedError", "Passkeys need iOS 16 or Android 14");
	if (asking) throw domError$1("InvalidStateError", "A passkey request is already in progress");
	const json = api === "passkey.create" ? creationJSON(options.publicKey) : requestJSON(options.publicKey);
	asking = true;
	try {
		const a = await ask(api, json);
		if (a.error) throw failure$1(a);
		return new PublicKeyCredential(a.value);
	} finally {
		asking = false;
	}
}
var credentials = {
	create: (o) => passkey("passkey.create", o),
	get: (o) => passkey("passkey.get", o),
	store: () => Promise.reject(domError$1("NotSupportedError", "Only passkeys are supported")),
	preventSilentAccess: () => Promise.resolve()
};
getter("credentials", () => phone().passkeys ? credentials : void 0);
g$2.PublicKeyCredential ??= PublicKeyCredential;
async function pick(input) {
	const capture = input.getAttribute("capture");
	const a = await ask("file.pick", {
		accept: input.getAttribute("accept") ?? "",
		multiple: input.hasAttribute("multiple"),
		capture: capture === null ? null : capture || "environment"
	});
	if (a.error) {
		console.error(`file picker: ${a.message ?? a.error}`);
		return;
	}
	const picked = a.value ?? [];
	if (picked.length === 0) {
		dispatch(input.id, "cancel");
		return;
	}
	input.files = fileList(picked.map(pickedFile));
	input.setAttribute("value", "C:\\fakepath\\" + picked[0].name);
	dispatch(input.id, "input");
	dispatch(input.id, "change");
}
setFilePicker((input) => void pick(input).catch((err) => console.error(err)));
g$2.Blob ??= Blob;
g$2.File ??= File;
g$2.FileReader ??= FileReader;
var U = g$2.URL;
if (U) {
	U.createObjectURL ??= createObjectURL;
	U.revokeObjectURL ??= () => {};
}
// ../../packages/tern/dist/native/observers.js
init_timers();
var watches = /* @__PURE__ */ new Map();
var nextKey = 1;
function hostObserve(key, target, kind, options = "") {
	try {
		host("observe", key, target.id, kind, options);
		return true;
	} catch {
		return false;
	}
}
var rect = (x, y, width, height) => ({
	x,
	y,
	width,
	height,
	top: y,
	left: x,
	right: x + width,
	bottom: y + height
});
var NativeResizeObserver = class {
	#cb;
	#keys = /* @__PURE__ */ new Map();
	constructor(cb) {
		this.#cb = cb;
	}
	observe(target) {
		if (!target || this.#keys.has(target)) return;
		const key = nextKey++;
		this.#keys.set(target, key);
		watches.set(key, {
			observer: this,
			target
		});
		hostObserve(key, target, "resize");
	}
	unobserve(target) {
		const key = this.#keys.get(target);
		if (key === void 0) return;
		this.#keys.delete(target);
		watches.delete(key);
		hostObserve(key, target, "");
	}
	disconnect() {
		for (const t of [...this.#keys.keys()]) this.unobserve(t);
	}
	takeRecords() {
		return [];
	}
	/** @internal */
	_deliver(target, b) {
		const cw = b.cw ?? b.w, ch = b.ch ?? b.h;
		const entry = {
			target,
			contentRect: rect(0, 0, cw, ch),
			contentBoxSize: [{
				inlineSize: cw,
				blockSize: ch
			}],
			borderBoxSize: [{
				inlineSize: b.w,
				blockSize: b.h
			}],
			devicePixelContentBoxSize: [{
				inlineSize: cw,
				blockSize: ch
			}]
		};
		this.#cb([entry], this);
	}
};
var NativeIntersectionObserver = class {
	#cb;
	#keys = /* @__PURE__ */ new Map();
	#options;
	root;
	rootMargin;
	thresholds;
	constructor(cb, o = {}) {
		this.#cb = cb;
		this.root = o.root ?? null;
		this.rootMargin = o.rootMargin ?? "0px";
		const t = o.threshold ?? 0;
		this.thresholds = (Array.isArray(t) ? t : [t]).map(Number).sort((a, b) => a - b);
		const margin = this.rootMargin.trim().split(/\s+/).map((m) => parseFloat(m) || 0);
		this.#options = JSON.stringify({
			root: this.root?.id ?? 0,
			margin,
			thresholds: this.thresholds
		});
	}
	observe(target) {
		if (!target || this.#keys.has(target)) return;
		const key = nextKey++;
		this.#keys.set(target, key);
		watches.set(key, {
			observer: this,
			target
		});
		if (!hostObserve(key, target, "intersect", this.#options)) Promise.resolve().then(() => this._deliver(target, {
			w: 0,
			h: 0,
			in: true,
			ratio: 1
		}));
	}
	unobserve(target) {
		const key = this.#keys.get(target);
		if (key === void 0) return;
		this.#keys.delete(target);
		watches.delete(key);
		hostObserve(key, target, "");
	}
	disconnect() {
		for (const t of [...this.#keys.keys()]) this.unobserve(t);
	}
	takeRecords() {
		return [];
	}
	/** @internal */
	_deliver(target, b) {
		const r = b.root ?? [
			0,
			0,
			0,
			0
		];
		const box = rect(b.x ?? 0, b.y ?? 0, b.w, b.h);
		const root = rect(r[0], r[1], r[2], r[3]);
		const ix = Math.max(box.left, root.left), iy = Math.max(box.top, root.top);
		const inter = b.in ? rect(ix, iy, Math.max(0, Math.min(box.right, root.right) - ix), Math.max(0, Math.min(box.bottom, root.bottom) - iy)) : rect(0, 0, 0, 0);
		const entry = {
			target,
			isIntersecting: !!b.in,
			intersectionRatio: b.ratio ?? 0,
			boundingClientRect: box,
			rootBounds: root,
			intersectionRect: inter,
			time: Date.now()
		};
		this.#cb([entry], this);
	}
};
/** Delivers what Go observed ({k, id, body}, from the host's tick). Experimental. */
function observed(key, body) {
	const w = watches.get(key);
	if (!w) return;
	w.observer._deliver(w.target, JSON.parse(body));
}
var g$1 = globalThis;
g$1.ResizeObserver = NativeResizeObserver;
g$1.IntersectionObserver = NativeIntersectionObserver;
// ../../packages/tern/dist/native/notifications.js
init_blob();
init_renderer();
init_timers();
var g = globalThis;
function domError(name, message) {
	return answerError({
		error: name,
		message
	});
}
function failure(a) {
	return answerError(a);
}
function permission() {
	try {
		const p = host("notify", "permission");
		return p === "granted" || p === "denied" ? p : "default";
	} catch {
		return "default";
	}
}
function makeEvent(type, target, extra = {}) {
	const e = {
		type,
		target,
		currentTarget: target,
		defaultPrevented: false,
		preventDefault() {
			e.defaultPrevented = true;
		},
		stopPropagation() {},
		...extra
	};
	return e;
}
var shown = /* @__PURE__ */ new Map();
var nextNotification = 1;
function dataJSON(data) {
	if (data === void 0 || data === null) return "";
	try {
		return JSON.stringify(data) ?? "";
	} catch {
		throw domError("DataCloneError", "Notification: data must be something JSON can hold");
	}
}
function dataURL(data) {
	const u = data && typeof data === "object" ? data.url : void 0;
	return typeof u === "string" ? u : null;
}
/**
* imageURL makes an image's URL absolute: a path is the app's server's,
* as an img's src is. data: URLs and absolute URLs stay as they are.
* Experimental.
*/
function imageURL(u) {
	if (u === void 0 || u === null || u === "") return "";
	const s = String(u);
	if (/^[a-z][a-z0-9+.-]*:/i.test(s)) return s;
	try {
		return new URL(s, String(g.location?.href ?? "http://localhost/")).href;
	} catch {
		return s;
	}
}
/** The most actions a notification shows (Android's limit; iOS's too, in Tern). */
var maxActions = 3;
/**
* actions checks and normalizes a notification's actions, as browsers do
* for showNotification: each needs an action and a title; past maxActions
* they are dropped. Experimental.
*/
function normalizeActions(list) {
	if (list === void 0 || list === null) return [];
	if (typeof list !== "object" || typeof list.length !== "number") throw new TypeError("Notification: actions must be a list");
	const out = [];
	for (const a of Array.from(list)) {
		if (!a || typeof a !== "object" || a.action === void 0 || a.title === void 0) throw new TypeError("Notification: each action needs an action and a title");
		const type = a.type === void 0 ? "button" : a.type;
		if (type !== "button" && type !== "text") throw new TypeError(`Notification: action type ${String(type)}: use button or text`);
		out.push({
			action: String(a.action),
			title: String(a.title),
			type,
			placeholder: a.placeholder === void 0 ? "" : String(a.placeholder),
			foreground: !!a.foreground,
			destructive: !!a.destructive
		});
	}
	return out.slice(0, maxActions);
}
/** The web's Notification. Experimental. */
var TernNotification = class {
	static get permission() {
		return permission();
	}
	/** Asks for the permission the first time; afterwards answers at once. */
	static async requestPermission(callback) {
		let p = permission();
		if (p === "default") {
			const a = await ask("notify.request");
			p = a.value === "granted" || a.value === "denied" ? a.value : permission();
		}
		callback?.(p);
		return p;
	}
	static maxActions = maxActions;
	title;
	body;
	tag;
	data;
	icon;
	image;
	silent;
	lang;
	dir;
	badge;
	requireInteraction;
	renotify;
	timestamp;
	actions;
	onclick = null;
	onshow = null;
	onerror = null;
	onclose = null;
	/** @internal */
	_id;
	/** @internal */
	_listeners = /* @__PURE__ */ new Map();
	/** @internal */
	_closed = false;
	constructor(title, options = {}) {
		if (title === void 0) throw new TypeError("Notification: 1 argument required, but only 0 present.");
		const o = options ?? {};
		this.title = String(title);
		this.body = o.body === void 0 ? "" : String(o.body);
		this.tag = o.tag === void 0 ? "" : String(o.tag);
		this.data = o.data === void 0 ? null : o.data;
		this.icon = o.icon === void 0 ? "" : String(o.icon);
		this.image = o.image === void 0 ? "" : String(o.image);
		this.silent = o.silent ?? null;
		this.lang = o.lang ?? "";
		this.dir = o.dir ?? "auto";
		this.badge = o.badge ?? "";
		this.requireInteraction = !!o.requireInteraction;
		this.renotify = !!o.renotify;
		this.timestamp = o.timestamp ?? Date.now();
		if (this.renotify && !this.tag) throw new TypeError("Notification: renotify needs a tag");
		const actions = normalizeActions(o.actions);
		this.actions = Object.freeze(actions.map((a) => Object.freeze({ ...a })));
		const data = dataJSON(this.data);
		this._id = nextNotification++;
		if (permission() !== "granted") {
			setTimeout(() => this._fire("error"), 0);
			return;
		}
		shown.set(this._id, this);
		ask("notify.show", {
			id: this._id,
			title: this.title,
			body: this.body,
			tag: this.tag,
			icon: imageURL(this.icon),
			image: imageURL(this.image),
			silent: this.silent === true,
			data,
			url: dataURL(this.data) ?? "",
			actions
		}).then((a) => {
			if (a.error) {
				shown.delete(this._id);
				this._fire("error");
			} else if (!this._closed) this._fire("show");
		});
	}
	/** Takes the notification away (from the screen and the notification center). */
	close() {
		if (this._closed) return;
		this._closed = true;
		if (shown.delete(this._id)) record([
			21,
			0,
			"notify.close",
			JSON.stringify({
				id: this._id,
				tag: this.tag
			})
		]);
		this._fire("close");
	}
	addEventListener(type, fn) {
		if (!fn) return;
		const f = typeof fn === "function" ? fn : (e) => fn.handleEvent(e);
		const list = this._listeners.get(type) ?? [];
		list.push(f);
		this._listeners.set(type, list);
	}
	removeEventListener(type, fn) {
		const list = this._listeners.get(type);
		if (list) this._listeners.set(type, list.filter((f) => f !== fn));
	}
	dispatchEvent(e) {
		const on = this["on" + e.type];
		if (typeof on === "function") on.call(this, e);
		for (const f of [...this._listeners.get(e.type) ?? []]) f(e);
		return !e.defaultPrevented;
	}
	/** @internal */
	_fire(type) {
		const e = makeEvent(type, this);
		try {
			this.dispatchEvent(e);
		} catch (err) {
			console.error(err);
		}
		return e;
	}
};
g.Notification = TernNotification;
/**
* badgeCount checks setAppBadge's contents as the Badging API does
* ([EnforceRange] unsigned long long): undefined is a flag (-1), a
* fraction is cut off, and NaN, infinities and negative numbers are a
* TypeError. 0 clears the badge. Experimental.
*/
function badgeCount(contents) {
	if (contents === void 0) return -1;
	const n = Number(contents);
	if (!Number.isFinite(n) || n < 0 || n > Number.MAX_SAFE_INTEGER) throw new TypeError(`setAppBadge: ${String(contents)} is not a count (a whole number from 0)`);
	return Math.trunc(n);
}
async function setAppBadge(contents) {
	const count = badgeCount(contents);
	if (permission() !== "granted") throw domError("NotAllowedError", "The badge needs the notification permission: ask with Notification.requestPermission()");
	const a = await ask("notify.badge", { count });
	if (a.error) throw failure(a);
}
{
	const nav = g.navigator ??= {};
	nav.setAppBadge = setAppBadge;
	nav.clearAppBadge = () => setAppBadge(0);
}
var listeners$1 = /* @__PURE__ */ new Map();
var unclaimed = [];
var opener = null;
function emit(type, e) {
	const set = listeners$1.get(type);
	if (!set || set.size === 0) return false;
	for (const f of [...set]) try {
		f(e);
	} catch (err) {
		console.error(err);
	}
	return true;
}
function messageData(text) {
	return {
		text: () => text,
		json: () => JSON.parse(text),
		arrayBuffer: () => {
			const b = new TextEncoder().encode(text);
			return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength);
		}
	};
}
/** A waitUntil that collects the promises the host waits for. */
function waiter() {
	const waits = [];
	return {
		waitUntil(p) {
			waits.push(p);
		},
		settled: () => Promise.allSettled(waits)
	};
}
/** done tells the host that the listeners it waits for (wait) are done. */
function done(wait, w) {
	if (!wait) return;
	w.settled().then(() => record([
		21,
		0,
		"notify.done",
		JSON.stringify({ wait })
	]));
}
var unclaimedPushes = [];
var unclaimedChanges = [];
/** Delivers what happened to a notification (JSON, from the host's tick). Experimental. */
function notify(body) {
	const n = JSON.parse(body);
	if (n.kind === "push") {
		const w = waiter();
		const e = {
			type: "push",
			data: n.payload ? messageData(n.payload) : null,
			shown: !!n.shown,
			waitUntil: w.waitUntil
		};
		if (!emit("push", e) && n.wait) {
			unclaimedPushes = [...unclaimedPushes.slice(-4), {
				e,
				wait: n.wait,
				w
			}];
			return;
		}
		done(n.wait, w);
		return;
	}
	if (n.kind === "pushsubscriptionchange") {
		const w = waiter();
		const e = {
			type: "pushsubscriptionchange",
			oldSubscription: n.oldSubscription ?? null,
			newSubscription: n.newSubscription ?? null,
			waitUntil: w.waitUntil
		};
		if (!emit("pushsubscriptionchange", e) && n.wait) {
			unclaimedChanges = [...unclaimedChanges.slice(-4), {
				e,
				wait: n.wait,
				w
			}];
			return;
		}
		done(n.wait, w);
		return;
	}
	if (n.kind !== "click") return;
	const data = n.data === void 0 ? null : n.data;
	let prevented = false;
	const mine = n.id ? shown.get(n.id) : void 0;
	if (mine) {
		if (!n.action) {
			if (mine._fire("click").defaultPrevented) prevented = true;
		}
		shown.delete(mine._id);
	}
	const w = waiter();
	const e = {
		type: "notificationclick",
		notification: {
			title: n.title ?? "",
			body: n.body ?? "",
			tag: n.tag ?? "",
			data
		},
		action: n.action ?? "",
		reply: typeof n.reply === "string" ? n.reply : null,
		url: n.url || dataURL(data),
		get defaultPrevented() {
			return prevented;
		},
		preventDefault() {
			prevented = true;
		},
		waitUntil: w.waitUntil
	};
	if (!emit("notificationclick", e)) unclaimed = [...unclaimed.slice(-4), {
		e,
		wait: n.wait,
		w
	}];
	else done(n.wait, w);
	if (!prevented && e.url && opener && !n.wait) try {
		opener(e.url);
	} catch (err) {
		console.error(err);
	}
}
function on(type, listener) {
	let set = listeners$1.get(type);
	if (!set) {
		set = /* @__PURE__ */ new Set();
		listeners$1.set(type, set);
	}
	const wrapped = (e) => listener(e);
	set.add(wrapped);
	if (type === "notificationclick" && unclaimed.length) {
		const taps = unclaimed;
		unclaimed = [];
		setTimeout(() => {
			for (const t of taps) {
				try {
					wrapped(t.e);
				} catch (err) {
					console.error(err);
				}
				done(t.wait, t.w);
			}
		}, 0);
	}
	if (type === "pushsubscriptionchange" && unclaimedChanges.length) {
		const changes = unclaimedChanges;
		unclaimedChanges = [];
		setTimeout(() => {
			for (const c of changes) {
				try {
					wrapped(c.e);
				} catch (err) {
					console.error(err);
				}
				done(c.wait, c.w);
			}
		}, 0);
	}
	if (type === "push" && unclaimedPushes.length) {
		const pushes = unclaimedPushes;
		unclaimedPushes = [];
		setTimeout(() => {
			for (const p of pushes) {
				try {
					wrapped(p.e);
				} catch (err) {
					console.error(err);
				}
				done(p.wait, p.w);
			}
		}, 0);
	}
	return () => {
		listeners$1.get(type)?.delete(wrapped);
	};
}
function time(at) {
	const t = at instanceof Date ? at.getTime() : Number(at);
	if (!Number.isFinite(t)) throw new TypeError("notifications.schedule: give at as a Date or milliseconds");
	return t;
}
/** The service worker's events and scheduled notifications (see @ternkit/tern/device). */
var notifications = {
	available: true,
	on(type, listener) {
		return on(type, listener);
	},
	async schedule(n) {
		if (!n || typeof n !== "object" || n.title === void 0) throw new TypeError("notifications.schedule: give at and a title");
		const at = time(n.at);
		if (permission() !== "granted") throw domError("NotAllowedError", "Notifications are not allowed: ask with Notification.requestPermission()");
		const data = dataJSON(n.data);
		const a = await ask("notify.show", {
			id: 0,
			title: String(n.title),
			body: n.body === void 0 ? "" : String(n.body),
			tag: n.tag === void 0 ? "" : String(n.tag),
			data,
			url: dataURL(n.data) ?? "",
			actions: normalizeActions(n.actions),
			image: imageURL(n.image),
			icon: imageURL(n.icon),
			at
		});
		if (a.error) throw failure(a);
	},
	async scheduled() {
		const a = await ask("notify.pending");
		if (a.error) throw failure(a);
		return a.value ?? [];
	},
	async cancel(tag) {
		const a = await ask("notify.cancel", { tag: tag === void 0 ? "" : String(tag) });
		if (a.error) throw failure(a);
	},
	async canScheduleExact() {
		const a = await ask("notify.exact");
		if (a.error) throw failure(a);
		return a.value === true;
	},
	async requestScheduleExact() {
		const a = await ask("notify.requestExact");
		if (a.error) throw failure(a);
		return a.value === true;
	}
};
function b64url(bytes) {
	return toBase64(bytes).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}
function fromB64url(s) {
	let t = s.replace(/-/g, "+").replace(/_/g, "/");
	while (t.length % 4) t += "=";
	return fromBase64(t);
}
function buffer(b) {
	return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength);
}
/** The application server key as base64url ('' for none). */
function serverKey(k) {
	if (k === void 0 || k === null) return "";
	if (typeof k === "string") {
		if (!/^[A-Za-z0-9_-]+=*$/.test(k)) throw domError("InvalidCharacterError", "applicationServerKey: not base64url");
		return k.replace(/=+$/, "");
	}
	return b64url(k instanceof ArrayBuffer ? new Uint8Array(k) : new Uint8Array(k.buffer, k.byteOffset, k.byteLength));
}
var Subscription = class {
	endpoint;
	expirationTime;
	options;
	/** @internal */
	_keys;
	constructor(j) {
		this.endpoint = j.endpoint;
		this.expirationTime = j.expirationTime ?? null;
		this._keys = j.keys ?? {};
		this.options = {
			userVisibleOnly: true,
			applicationServerKey: j.applicationServerKey ? buffer(fromB64url(j.applicationServerKey)) : null
		};
	}
	getKey(name) {
		const k = this._keys[name];
		return k ? buffer(fromB64url(k)) : null;
	}
	toJSON() {
		const keys = {};
		if (this._keys.p256dh) keys.p256dh = this._keys.p256dh;
		if (this._keys.auth) keys.auth = this._keys.auth;
		return {
			endpoint: this.endpoint,
			expirationTime: this.expirationTime,
			keys
		};
	}
	async unsubscribe() {
		const a = await ask("push.unsubscribe");
		if (a.error) throw failure(a);
		return a.value === true;
	}
};
/** The Push API's PushManager, natively (see @ternkit/tern/device). */
var pushManager = {
	async subscribe(options = {}) {
		if (options.userVisibleOnly !== true) throw domError("NotAllowedError", "pushManager.subscribe: userVisibleOnly must be true");
		const key = serverKey(options.applicationServerKey);
		if (permission() === "default") await TernNotification.requestPermission();
		if (permission() !== "granted") throw domError("NotAllowedError", "Notifications are not allowed");
		const a = await ask("push.subscribe", {
			applicationServerKey: key,
			userVisibleOnly: true
		});
		if (a.error) throw failure(a);
		return new Subscription(a.value);
	},
	async getSubscription() {
		const a = await ask("push.get");
		if (a.error) throw failure(a);
		return a.value ? new Subscription(a.value) : null;
	},
	async permissionState() {
		const p = permission();
		return p === "default" ? "prompt" : p;
	}
};
// ../../packages/tern/dist/device/modules.js
/** A module object: its functions through callFn, on through listen. */
function moduleProxy(name, available, callFn, listen) {
	const fns = /* @__PURE__ */ new Map();
	return new Proxy({}, {
		get(_, prop) {
			if (prop === "on") return listen;
			if (prop === "available") return available;
			if (typeof prop !== "string" || prop === "then" || prop === "toJSON") return void 0;
			let f = fns.get(prop);
			if (!f) {
				f = (...args) => callFn(prop, args);
				fns.set(prop, f);
			}
			return f;
		},
		has(_, prop) {
			return prop === "on" || prop === "available" || typeof prop === "string";
		},
		set() {
			throw new TypeError(`native module ${name} is read-only`);
		}
	});
}
// ../../packages/tern/dist/native/modules.js
init_timers();
/** Calls function fn of native module name with args (see @ternkit/tern/device). */
async function call(name, fn, ...args) {
	const json = JSON.stringify(args.map((a) => a === void 0 ? null : a));
	const a = await request((id) => host("module", id, name, fn, json));
	if (a.error) throw answerError(a);
	return "value" in a ? a.value : void 0;
}
var listeners = /* @__PURE__ */ new Map();
function listen(name, event, fn) {
	const key = `${name}\u0000${event}`;
	let set = listeners.get(key);
	if (!set) {
		set = /* @__PURE__ */ new Set();
		listeners.set(key, set);
	}
	const wrapped = (v) => fn(v);
	set.add(wrapped);
	if (set.size === 1) host("module.listen", name, event, true);
	let done = false;
	return () => {
		if (done) return;
		done = true;
		const s = listeners.get(key);
		if (!s?.delete(wrapped)) return;
		if (s.size === 0) {
			listeners.delete(key);
			host("module.listen", name, event, false);
		}
	};
}
/** Delivers a module's event (JSON: {module, event, value}) from the host's tick. Experimental. */
function moduleEvent(body) {
	const e = JSON.parse(body);
	const set = listeners.get(`${e.module}\u0000${e.event}`);
	if (!set) return;
	for (const f of [...set]) try {
		f(e.value);
	} catch (err) {
		console.error(err);
	}
}
function nativeModule(name) {
	return moduleProxy(name, true, (fn, args) => call(name, fn, ...args), (event, fn) => listen(name, event, fn));
}
// ../../packages/tern/dist/native/index.js
init_timers();
init_web();
init_links();
init_index_client();
init_renderer();
init_pages();
init_router_svelte();
function deliver(events) {
	for (const e of JSON.parse(events)) try {
		if (e.k === "timer") fireTimer(e.id);
		else if (e.k === "http") settleFetch(e);
		else if (e.k === "page") settlePage(e);
		else if (e.k === "device") settleDevice(e.id, e.body);
		else if (e.k === "online") setOnline(e.body === "true");
		else if (e.k === "media") mediaChanged();
		else if (e.k === "module.event") moduleEvent(e.body);
		else if (e.k === "notify") notify(e.body);
		else if (e.k === "open") opened(e.body);
		else if (e.k === "resize" || e.k === "intersect") observed(e.id, e.body);
		else if (e.k === "scroll") {
			if (e.id) scrolled(e.id);
			else windowScrolled();
		}
	} catch (err) {
		console.error(err);
	}
}
function flush() {
	flushSync();
	return JSON.stringify(drain());
}
function install(app, options) {
	globalThis[options.global ?? "__tern_app"] = app;
	return app;
}
/**
* Installs the functions the native host calls (globalThis.__tern_app by default)
* for the component and returns them. The component is the app's one
* screen. Experimental.
*/
function createNativeApp(App, options = {}) {
	let inst;
	return install({
		mount(props) {
			const root = renderer.createElement(options.root ?? "body");
			screenRoot(root, true);
			record([
				11,
				1,
				root.id,
				""
			]);
			inst = mount(App, {
				target: root,
				renderer,
				props: props ? JSON.parse(props) : {}
			});
			flushSync();
			return JSON.stringify({
				root: root.id,
				ops: drain()
			});
		},
		event(id, type, detail) {
			dispatch(id, type, detail ? JSON.parse(detail) : void 0);
			flushSync();
			return JSON.stringify(drain());
		},
		tick(events) {
			deliver(events);
			flushSync();
			return JSON.stringify(drain());
		},
		back() {
			return "[]";
		},
		flush,
		unmount() {
			if (inst) unmount(inst);
			inst = void 0;
			flushSync();
			return JSON.stringify(drain());
		}
	}, options);
}
// ../../packages/tern/dist/device/pan.js
/**
* A Svelte action that reports drags of an element, with their
* translation and velocity, from Pointer Events: in a browser and, as
* the same events from the platform's pan recognizer, in Tern Native.
* The element takes the drag: in a browser it gets `touch-action: none`.
*
* ```svelte
* <div use:pan={(e) => (offset = e.phase === 'end' ? 0 : e.dx)}>…</div>
* ```
*/
function pan(node, handler) {
	let fn = handler;
	let id;
	let x0 = 0;
	let y0 = 0;
	let samples = [];
	const style = node.style;
	if (style) style.touchAction = "none";
	function velocity() {
		const last = samples[samples.length - 1];
		if (!last) return [0, 0];
		let first = last;
		for (let i = samples.length - 1; i >= 0 && last[0] - samples[i][0] <= 100; i--) first = samples[i];
		const dt = (last[0] - first[0]) / 1e3;
		return dt > 0 ? [(last[1] - first[1]) / dt, (last[2] - first[2]) / dt] : [0, 0];
	}
	function emit(phase, e) {
		samples.push([
			e.timeStamp,
			e.clientX,
			e.clientY
		]);
		if (samples.length > 8) samples = samples.slice(-8);
		const [vx, vy] = phase === "start" ? [0, 0] : velocity();
		fn({
			phase,
			x: e.clientX,
			y: e.clientY,
			dx: e.clientX - x0,
			dy: e.clientY - y0,
			vx,
			vy
		});
	}
	const down = (e) => {
		if (id !== void 0 || e.button !== void 0 && e.button !== 0) return;
		id = e.pointerId ?? 1;
		x0 = e.clientX;
		y0 = e.clientY;
		samples = [];
		node.setPointerCapture?.(id);
		emit("start", e);
	};
	const move = (e) => {
		if (id === void 0 || (e.pointerId ?? 1) !== id) return;
		emit("move", e);
	};
	const up = (e) => {
		if (id === void 0 || (e.pointerId ?? 1) !== id) return;
		id = void 0;
		emit("end", e);
	};
	const cancel = (e) => {
		if (id === void 0 || (e.pointerId ?? 1) !== id) return;
		id = void 0;
		emit("cancel", e);
	};
	node.addEventListener("pointerdown", down);
	node.addEventListener("pointermove", move);
	node.addEventListener("pointerup", up);
	node.addEventListener("pointercancel", cancel);
	return {
		update(h) {
			fn = h;
		},
		destroy() {
			node.removeEventListener("pointerdown", down);
			node.removeEventListener("pointermove", move);
			node.removeEventListener("pointerup", up);
			node.removeEventListener("pointercancel", cancel);
		}
	};
}
// ../../packages/tern/dist/native/device.js
init_renderer();
init_timers();
/** Haptic feedback, played by the host (see @ternkit/tern/device). */
var haptics = {
	impact(style = "medium") {
		record([
			19,
			0,
			style === "light" || style === "heavy" ? style : "medium"
		]);
	},
	selection() {
		record([
			19,
			0,
			"selection"
		]);
	},
	notification(type = "success") {
		record([
			19,
			0,
			type === "warning" || type === "error" ? type : "success"
		]);
	}
};
/** Secure storage: the Keychain, the Android Keystore (see @ternkit/tern/device). */
var secureStorage = nativeModule("secureStorage");
nativeModule("biometrics");
/** Crash reports of earlier runs: Go keeps them in the app's data directory (see @ternkit/tern/device). */
var crashes = {
	async pending() {
		const json = host("crash", "list");
		return typeof json === "string" ? JSON.parse(json) : [];
	},
	async remove(id) {
		host("crash", "remove", String(id));
	}
};
// src/photo.js
var photo = "data:image/jpeg;base64,/9j/2wCEAAoHBwgHBgoICAgLCgoLDhgQDg0NDh0VFhEYIx8lJCIfIiEmKzcvJik0KSEiMEExNDk7Pj4+JS5ESUM8SDc9PjsBCgsLDg0OHBAQHDsoIig7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7O//AABEIAWgC0AMBIgACEQEDEQH/xAGiAAABBQEBAQEBAQAAAAAAAAAAAQIDBAUGBwgJCgsQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+gEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoLEQACAQIEBAMEBwUEBAABAncAAQIDEQQFITEGEkFRB2FxEyIygQgUQpGhscEJIzNS8BVictEKFiQ04SXxFxgZGiYnKCkqNTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqCg4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2dri4+Tl5ufo6ery8/T19vf4+fr/2gAMAwEAAhEDEQA/AOfoopa+8uecJS0UtFxiUUtFFxhRiilpXGJS0UUXGFFLRRcoKKKWlcYlFLRRcYUUtFK4woopaLjEopaKLjDFFFLSuMSlooouMKKWjFFxhRRS0rjEpaKKLjCiloouMKKKXFK4xKKWii4wopaKVxhRRS0XKEopcUUXGFFLRSuMSlooouMKKWii4wooxS0rjEpaKKLjCiloouMKKKXFK4xKKWii4wopaKLjEpaKWlcYlFLRii4wopaKVxiUtFFFxhRS0UXKDFFFLSuMSlooouMKKWii4woopaVxiYpaKKLjCiloouMSlopaVxiUuKKKLjCilopXGYdLRRXdc+PCiloouMKMUUuKVxiUtFFFxhRS0UrjCiilouMTFFLiii4woopaVxiUtFFFygopaKLjDFFGKWlcYlLRRRcYUUtGKVxhRiilxRcYlLRRRcYUUtFK4xKWiii4wopaMUXGFFLRSuMSlooouMKKXFFFxhRS4opXGJS0UUXKCiloouMKKKWlcYlLRiii4wopaKVxiUtFLii4xKWijFFxhRS0UXGJS0UtK4xKKWii4wopaMUrjEpaKKLjCiloouMMUUYpaVxiUtGKKLjCiloouUFFFLSuMSlooouMKKKWlcYlLRS0XGJRiloxRcYUUUtK4xKWiii4zEopaK7bnx4lLRS0XGJRiloouMKKWilcYlLRRRcYYopaKLjDFFFLSuMSlooouMKKWii4xKWilpXKExS0UUXGFFLRSuMSlxRS4ouMSlxRRRcYUUtFK4xKWiii4wopaKLjCjFFLSuMSlooouMKKWii4wxRRilpXGJS0UUXGFFLRSuMKKKWi4xKKWii5QUUtFK4xKWiii4woxS0YouMKKKWlcYlLRRRcYYopaKLjCiilpXGJS0UUXGFFLRSuMTFLRS0XGJiiloouMKKWilcYlLiilouMSiloouMKKKWlcoSlopaLjEoxS0UXGFGKKWlcYlLRRRcYUUtFK4zDpaKWu658eJRS0UrjCiilouMSlooouMKKWilcYYooxS0XGJS0UUXGFFLRSuMSlopaLjEpaKKLjCiilpXGJS0UYouUFGKWjFFxhRRS0rjEpaKKLjCilxRSuMKKKWi4xKWiii4wopaKVxhRRilouMSilxRRcYUUUtK4xKWilxRcYlFLRRcYUUUtK4xKWilouUJRS0YouMKKKXFK4xKKWii4wopaKLjDFFGKWlcYlFPjikmcRxIzueiqMk/hWlB4c1OYrmARKwzukYDHHcdf0rCriaNH+JJL1ZSTexl0Vu/8Inf/wDPa3/76b/Cj/hEr/8A57W//fTf4Vyf2rgv+fiK5WYVLWtL4Z1ONwEjSUYzuRwB9OcVmywTQOEmieJiMgOpBx+NdNLFUK38Oafows0R4opcUV0XAKKXFFK4xKWilouMSjFLRii4woopaVxiUtFFFxhRS0UXKCjFFLilcYlLRRRcYUUtFK4woopaLjMPFFLRXbc+PCiilouMSiloouMKKWilcYmKWilouMTFFLRRcYUUUtK4xKXFFLRcYlFLRRcYUUUtK4xKWiii4woxS0UrjCjFFLRcYlFLRRcYUUtFK5QYooxS0XGJRS0UXGFFLRSuMKKKWi4xMUUuKKLjCiilpXGJS0UUXGFGKWjFK4woopaLjEpaKKLjCilopXGFGKKXFFxiUUtFFxhRS0UrlCYpaKsWdnPfXKwQLuY9Seij1PtUznGEXKTskNEcEEtzMsMKF5HOFUd66TTfCyKPM1A7mPSJG4HHc+v09O9a2m6Xb6bCFjUNJj5pSPmb/Ae1Xa+LzDPalVuGH92Pfq/8vzOmNNLcit7aG1iEUESxoOyjr7n1PvUtFFfOSk5O8ndmoUUUUgCmyRRzRmOVFdD1VhkH8KdRQm07oDBv/C9vKm6xPkyDHysxKn+ZB/wrm7q1ns5vJuIzG+M4PcfWvQqr3ljb38JjnjDcYDY+Zfoe1fQYHPK1F8tb3o/iv8yHBPY8/pat6jps2m3HlS8qeUcDhh/j7VUr7SnVhVgpwd0zIKMUtFXcYlLiilouMSiloouMKKWilcYlLRS0XGJRiloouMKKWilcYUUUtFyhMUUtFIZiYoopa7rnx4lFLRSuMKKWii4xKWilouMTFFLRRcYUUUtK4xKWilouMSjFLRSuMKKKWi4xKWiii4wopaKVxhRiilouMSiloouMKKWilcYlLRiii5QUUtFFxhRRS0rjEpaKKLjCilopXGFFFLRcYlLRRRcYUUtGKVxhRRS0XGJRS0UXGFFLRSuMSlooouMKKWii4wopaKVxiUtFFFyh8MEtzMsMKF5HOAorutL02LTbRY1UeYwBlfrub/D0rK8L6aFQ6hJyzZWMYHA7n69R+frXRV8VnmPdWp9Xg/dW/m/+B+Z1UoWV2FFFFfOGwUUUUAFFFFABRRRQAUUUUAQXdpDfW7QTrlT0I6qfUe9cPd2c1jcNBOuGHQjow9R7V39Y/iLThdWhuU/1sCk9B8y9/wAuv5+te7k2PdCr7Kb92X4P+tyJK6ucjS4opa+4uZCUUtFFxhRS0UrjEpaKWi4xKKWii4woopaVxiUtFFFxhRS0UrlBiiilouMw8UUtFdtz48KKKWi4xKWiii4wopaKVxhiiilouMSlooouMKMUtGKVxiUuKKWi4xKKWii4wopcUUrjEpaKKLjCjFLRSuMKKWii4xKWjFFFxhiilxRRcYYoopaVyhKWijFFxhRS0UrjEpaKWi4xKWiii4wopaMUrjEpcUUuKLjEopaKVxhRS0UXGJS0YoouMKKWilcYUUUtFxiUtFFFxhinxRvNKkUYy7sFUepNNxWn4dhM2sxHYGWMF2zjjjg/mRWGIq+xpSqdk2XFXdjsLa3jtbeOCIYSNcD39/rUtFFfmMpOTbe7PQCiiikAUUUUAFFFFABRRRQAUUUUAFIyq6lWUMrDBBGQRS0UAcHfWxtL6a3wcIxC5OSR2/TFV8Vt+KISl/HKEAWSPGR3IPP6EVi1+kYOu62HhUe7X49TnejCilorquAlLRRRcYYopcUUrjCiilouMSlooouMKKWilcYmKWjFLRcYmKWiii4zEoopa7bnx4lLRRRcYUUtFK5QlLRS0XGJS0UUXGFFLRSuMSlxRS0XGJRS0UrjCiilouMSloxRRcYUUtFK4woopaLjEpaKKLjCilxRSuMSlopaLjEpaKKLjCiloxSuMSlopaLlCUUtFFxhRRS0rjEpaKMUXGFFLRSuMKKKWi4xKWiii4wopcUUrjCiilouMSiloouMKKWilcYlbnhT/kJyf9cT/wChLWJitvwr/wAhOT/rif8A0Ja8/M3/ALHU9DWn8aOsooor88O8KKKKACiiigAooooAKKKKACiiigAooooA57xX/wAun/A//Za56uh8Vf8ALr/wP/2Wufr7zKH/ALFD5/mznn8QlLRRXqXEFFLRSuMMUUUtFxiUtFFFxhRS0UrjEpaKWi4xMUUtFK4woopaLjMOloortufHhRiloxRcYlLRRRcYUUtFK5QUUUtFxiUuKKMUXGFGKWilcYUUUtFxiUtGKKLjDFFLiilcYUUUtFxiUUtFK4woopaLjExS0YpaLjExRS0UXGFFFLilcYlLiilxRcYlFLRSuMKKKWi5QlLRRRcYUYpaMUrjCiilouMSilopXGFFLiii4wxRRilouMSilopXGFFLRRcYlLRS0XGJitXw3K0esIoAxKrKc+mM/wBKy8U+GVoJ45lALRsGAPTIOa58TT9tRlT7plxdmmehUU2ORZYklQ5R1DKfUGnV+bNNOzPSCiiigAooooAKKKKACiiigAooooAKKKKAOa8USsbuGHA2rHuB75Jx/QVh1a1G4F3qE0wIKs3ykDGQOB+gqtX6HgqTo4eEH0X/AATlk7sKKWiuq4CYpaMUtFxiYopaKVxhRRS0XGJS0UtFxiUUtFK4wxRRS0XGJS0UYouMxKKKWu258eJS4ooouMKKWilcYUUUtFxiUtFFFxhRilopXGFFFLRcoSilopXGFFLiii4wxRRS0XGJRS0UrjCiilouMSlooouMKKWilcYUUUtFxiUtFGKLjCilopXGFFFLRcYlLRRRcYUUtFK4xKWilouMSilopXKCiloouMSloxRRcYUUtFK4woopaLjEpaKKLjCilopXGFFFLRcZ0/hm+WS1Nk3EkWWXjqpP88n+VblcDa3MlpcpcREb0ORkZBrt7K7jvrVJ4yPmHzAHO09xXxucYN0qvto/DL8/+Cd1Gd1Zk9FFFeGbhRRRQAUUUUAFFFFABRRRQAVm65era2DR9ZJwUUY7dz+Rq/NNHBE0srhEUZJNcZf3smoXJmkAXjCqP4R6e9etlWDdetzy+GP59v8AMzqSsrFailor7W5ziUtFFFxhiilopXGFFFLRcYlLRRRcYUUtFK4woopaLjEpaKKLjCilopXGYdLiijFd1z48KKWilcYUUUtFxiUtFFK4wopaKLjCiiii4wopaKVxhRRilouMTFLRiii5QUUtFK4woopcUXGJS0UUXGFFLRSuMKKKWi4xKWijFFxhRS0YpXGJS0UUXGFFLRSuMKKXFFFxiUtFFFxhRS0UrjCiloouMSloxRRcYUUuKKVyhKWilouMSlxRRii4wopaKVxhRRS0XGJS0UUrjCrWn6hNp1x5kZyp4dD0Yf4+9VqMVFSEakXCaumUm07o7u0u4b23WaFsqeo7g+h96mrhLS6ms7hZoWww6jsR6Gul0/X7e5Gy4KwSe5+VuOue34/rXyGNympRblT96P4r+u5206ylo9zWopFZXUMpDKRkEHIIpa8Y3CiiigAooooAKZNNHBE0srhEUZJNUL3XLS1T926zyHGFRuPxPSucvb6e/lEkxHAwqrwBXq4PK6td3n7sfx+RlOoo7EuqapJqMuBlIVPyJ/U+9UaKWvsKVOFKChBWSOZtt3YlLRRWlwDFFLiilcoKKKWi4xKWiilcYUYpaMUXGJS0UUXGFFLRSuMKKWii4xKXFFGKLjMSjFLRXbc+PEpaKKLjCilopXGGKKWii4xKWiii4wopaKVxhRRS0XGJiloxRSuMMUUtFFxhRRS0XKEpcUUYpXGFFLRRcYlLRS0XGJS0UUrjCjFLRii4xKWiii4wopaKVxhRRS0XGJiloxRRcYUUtFK4woopaLjEpaKKLjDFFLiilcYlLRS0XGJRilopXKCjFLRii4xKWilouMSilopXGFFLRRcYlLiiilcYUUtFFxk9te3Nof3E7oM52g8Z+nStKHxLdKVEsUcigc4ypP49P0rHormq4WhW1nFMuM5R2Zv/APCUf9Of/kX/AOtR/wAJR/05/wDkX/61YFFcv9lYP+T8X/mae2n3NqXxNcFv3UEaLjo5LHP6VnXGoXd0MTXDspGCo4B/AcVXoropYPD0neEEhOcnuxKWilrquSJS0UUrjCiloouMTFLRS0XGJS0UUrjCjFLRRcoSlxRRRcYUUtFK4woopaLjEpaKKLjCjFLRSuMw6Wiiu658eFFLRSuMKKWii4xMUtGKKVxhRS0UXGFFFLRcYlLRRSuMMUUuKKLjCiilouMSiloxSuMKKKXFFxiUtFFFygopaKVxhRRS0XGJS0UYouMKKWilcYUUUtFxiUtGKKVxhRS4oouMSlopaLjEopaKVxhRS0UXGJS0YpaLjEopaKVxhRiloxRcYlLRS4ouMSilopXKCiilouMSloopXGFFLRii4woopaLjEpaKKVxhiilxRRcYUUUtFxiUUtFK4wopaKLjEpaKKLjCilopXGFFFLRcYlLiijFK4wopaKLlBRRS0XGJS0YopXGFFLRRcYUUUtFxmHRS0V23PjwoopaLjExRS0UrjDFFLRRcYlLRS0XGJRS0UrjCiloouMTFLRS0rjEopaKLjCjFFLii4xKXFFFFxhRS0UrlBRRS0XGJRS0UrjCiloouMKKKWi4xKKWilcYYopcUUXGJS0UtFxiUtFFK4woopaLjEpaKKLjCilopXGFGKKWi4xKXFFGKVxhRS0UXGFFFLRcoTFFLRSuMKKKWi4xKWilpXGJRS0UXGGKKKWi4xMUtRfabf/nvH/32KY2oWqMVMwyPQEj9KnmS6i54rdliiqp1O0AJEpOOwU81H/bFv/cl/If41LqR7k+2prqX6MVQ/ti3/uS/kP8AGl/ti3/uS/kP8aPaR7h7en3L1LVD+2Lf+5L+Q/xo/ti3/uS/kP8AGl7SPcft6fcv0VQ/ti2/uS/kP8aP7Ztv7kv5D/Gj2ke4/rFLuaFFUU1e1c4benuy/wCFSf2nZ/8APb/x0/4U+ePcpVqb+0i1RioUvbV1DCeMA+rYP5GpY5Y5c+XIr467WzijmRqpxezHUYpaKdygoopaLlCUUtFK4wxRS0UXGFFFLRcYlFLRSuMxKKKWu658eJRS0UrjDFFLRRcYlLRS0rjEopaMUXGFFFLRcYlLRRSuMKKWii4woopcUXGJRS0UrjCiloouMKKKWi4xKKXFFK4wopaKLjEpaKKLlBRS0UrjCijFLRcYlLRS0rjEopaKLjCiilxRcYlLRRSuMKKWii4woopaLjEoxS0YpXGFFLRRcYUUUtFxiUUEhQSSABySagkv7aPrKGOM4XnNS5Jbg5JbljFFZ76vGMeXEzeu44/xqs+q3LDA2J7qP8azdaKIdaCNmmvJHHjzJFTPTccZrBe6uJCd0znPBAOB+VRVDr9kZvE9kbjajarn97kjsAeagfWIxjy4mb13HH+NZVFZutJmbxE3sX21iYsdsaAdgcmojqd2SSJAM9go4qrRUOpJ9SHVm+pIbmdgQZpCDwQWNR0UVN7mbbe4UUUUhBRRRQAUUUUAFFFFABRRRQAUUUUAFFFFADkkkibdG7IemVOKmj1C7jztnc5/vfN/Oq9FNNrYpSlHZl+PWbtFw2x+erL/AIYqZNdYKN9uC3chsCsqiqU5dzZYiqtpG9HrNo7Ybegx1Zf8M1Yjv7SRcrcIOcfMdv8AOuZoqlVZtHG1Fukddilrko5JIm3RuyHGMqcVZj1S8iCgTFgD0YA5/HrVqqup0Rx0ftI6SisWPXpRnzIEb02kr/jVuPWrR2w2+MY6sv8AhmqU0zojiqUupoUVHFcwT48qVHOM4B5x9KlqrnSmmrow6KprfPn5kUj24qVL2JvvZXjuK6FXg+p8lySRYxRTUkR/uuDxnANPrS6YhMUtFFFxhRS0YouMKMUUuKLjEpaKKVxhRS0UXGJS0UUXGFGKWjFK4woxS0UXGJS0UUXGFFLiilcYYopcUUXGJS0UtK4xKKWii4woopaLlCYpaMUUrjCiloouMKKKXFFxiUuKKMUrjCiloouMKKKWi4xKKR3SMZd1UdMscVXk1K2j6OXIOMKKlyS3DmS3LVGKy5NXbpFEBz1Y54+lVpL+5k6ylRnOF4xWbrRRDqxRuMyopZmCgdycVXk1G2jyPM3EdlGc/j0rDJLEkkknkk0Vm6z6Ih1n0Rpyax1EUX0LH+n/ANeq0mo3MmR5mwHsoxj8etVaKzc5PqZupJ9RWdnYszFie5OaTNFFQQGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGamhvLmDHlTOoXoucj8ulQ0UDTcXdBRSUUALT0uJU+7IemMHmo6KabWwWLaX7j7yhuO3FTLfxHAYMvrxwKzqK1Vaa6k8iNdJopMbXUk9s8/lUlYlPSWSP7jlec4B4rRYjuieQ2KXFZi3865yVb6j/Cpk1Ecb4/qQf6Vqq8GLlZdoqut9ARksV9iP8KmWWNjhZFJPYMKtTi9mKzHUtFFO4wopaKLjCiloouMSloopXGFFLRRcYUUYpaLjEpaKKVxhRS0UXGFFFLRcYlLRRSuMKKWii4xKWoftlr/AM/MP/fYo+2Wv/PzD/32KnmXcd0TUVWfU7NCQZ1JHZec/wBKrvrUIxsQt67mA/xqXUiuocyNKisZ9YlYEKY0z0I5IqvJfSy/fuDgjBAbAP4CodaIvaI33kjjxvkVc9Nxxmqz6pbLjBZ8/wB1en51iAg9CD9KWodZ9Be0fQ0pNXb/AJZRAc9WOePpVaS/uZOspUZzheMVWoqHOT6kuUmKWLEkkknkk0UlFQSLRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUAFFJRTGLRSUUALRSUUALRSUUALRSUUALRSUUAPWWRBhHZR6A4qUXtwAB5nT1AqvRTTa2YrF0alLkZRCO+M1Iupru+aIgeobNZ1FWqk11DlRqjUoCQCHHuQKk+3W3/PX/x01jUU/bSFyo3BcwEA+cnPqwpyzRO21ZUJPYMKwaKr2z7D5ToqK52in7byCx0WKWucppkQfxD8KXt/IDpaK5czjspP1phnc+gqXiV2FzI6uo5Lq3hLCSdFKjJBbn8q5Yux6sabUPE9kLnOhk1mzTG1nkz/AHV6fnioH15Qx2W5ZexLYP8AKsWis3iJsXOzRfW7tlIAjQ+oXkfmagk1O9kXDXDAZz8uF/lVWis3Um+pPMySS4mlXbJM7jOcMxNR0UVN7iCiiikAUUUUAFFFFABSgkHIOKSigBwkcHO4/nThO47g/UVHRTux3ZMLg91B+lOFwvcEVXop8zHzMtiVD/EPxp3WqVKCR0JFVzj5y5RVUSuO+frTxOe6/lVKaK5kT0VGJkPfH1p4IPQg1SaY9BaKSimMWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWiko6UALRTDKg/iz9KYZx2X86ltIV0TUVWMznuB+FMJJ6kn61LmieZFuiiitDQKKKKACiiigAooooAKKKKACiiigAooooAKKQso6kD8aaZkHcn8KV0hXQ+ioTP/dX86aZnPfH0qXNC50WKaZEH8Q/CqxJPUk0lS6hPOTm4HZSfrTDO57gfSo6KlyZLkxSxPUk/WkooqSQooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKOlFFADxK4/iz9aeLg91/KoaKpSaKUmiyJkPfH1p4IPQ5qnRVKbK52XKKqiRx/Efxp4nPdQfpVKaGponoqMTqeuRThIh/iFVdFXQ6iiimMKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiikLqOrAUALRUZmQep+gppnPZfzqXJC5kTUE4GScVWMrnvj6U0kk5JzUuaJcywZUHfP0phuP7q/nUNFS5slzY8yue+PpTSSTknNJRUttk3uFFFFIQUUUUATC4OOV/WlE645BqCir52VzssCdT6il85P736VWoo52PnZZ85P736Uecn979KrUUc7DnZZ85P736Uecn979KrUUc7DnZZ85P736U3z19DUFFHOw52TG454X9aQzt2AqKilzMXMyQzOT1x+FMLMRgsT+NJRSuxXYUUUUhBRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAoJHQkU4SuP4jTKKd2O5L57+gpftH+z+tQ0U+Zj5mT+evoaUTIe+PwqvRT52PnZZ85P736Uecn979KrUUc7DnZZ85P736Uecn979KrUUc7DnZZ85P736UGZAOufwqtRRzsOdk/nr6Gk+0f7P61DRRzsOdkvnt6Cm+a/wDeplFLmZPMxSSepJ+tJRRUiCiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKAP/Z";
// src/App.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
var root = /* @__PURE__ */ from_tree([[
	"button",
	null,
	" "
]]);
var root_1 = /* @__PURE__ */ from_tree([[
	"button",
	{ class: "filter svelte-1n46o8q" },
	"Laden"
]]);
var root_2 = /* @__PURE__ */ from_tree([[
	"li",
	null,
	[
		"button",
		{ class: "check svelte-1n46o8q" },
		" "
	],
	" ",
	[
		"span",
		{ class: "title svelte-1n46o8q" },
		" "
	],
	" ",
	[
		"span",
		{
			class: "swipe svelte-1n46o8q",
			"data-native-swipe": ""
		},
		[
			"button",
			{
				class: "del svelte-1n46o8q",
				"aria-label": "Löschen",
				"data-native-icon": "trash",
				"data-native-role": "destructive"
			},
			"×"
		]
	],
	" ",
	[
		"span",
		{
			hidden: "",
			"data-native-swipe": "leading"
		},
		[
			"button",
			{
				"data-native-color": "#16a34a",
				class: "svelte-1n46o8q"
			},
			" "
		]
	],
	" ",
	[
		"menu",
		{
			hidden: "",
			"data-native-contextmenu": ""
		},
		[
			"button",
			{ class: "svelte-1n46o8q" },
			" "
		],
		" ",
		[
			"button",
			{
				"data-native-icon": "arrow.up.to.line",
				class: "svelte-1n46o8q"
			},
			"Nach oben"
		],
		" ",
		[
			"button",
			{
				"data-native-icon": "trash",
				"data-native-role": "destructive",
				class: "svelte-1n46o8q"
			},
			"Löschen"
		]
	]
]]);
var root_3 = /* @__PURE__ */ from_tree([[
	"li",
	{ class: "empty svelte-1n46o8q" },
	"Nichts zu tun."
]]);
var root_4 = /* @__PURE__ */ from_tree([[
	"main",
	{ class: "scroll svelte-1n46o8q" },
	[
		"p",
		{ class: "sub svelte-1n46o8q" },
		" "
	],
	" ",
	[
		"div",
		{ class: "new svelte-1n46o8q" },
		["input", {
			class: "field svelte-1n46o8q",
			placeholder: "Was ist zu tun?"
		}],
		" ",
		[
			"button",
			{ class: "add svelte-1n46o8q" },
			"Hinzufügen"
		]
	],
	" ",
	[
		"div",
		{ class: "filters svelte-1n46o8q" },
		,
		" ",
		,
	],
	" ",
	["ul", { class: "svelte-1n46o8q" }]
]]);
var root_5 = /* @__PURE__ */ from_tree([[
	"main",
	{ class: "scroll form svelte-1n46o8q" },
	[
		"label",
		{ class: "svelte-1n46o8q" },
		"Priorität ",
		[
			"select",
			{ class: "svelte-1n46o8q" },
			[
				"option",
				{ value: "hoch" },
				"Hoch"
			],
			[
				"option",
				{ value: "mittel" },
				"Mittel"
			],
			[
				"option",
				{ value: "niedrig" },
				"Niedrig"
			]
		]
	],
	" ",
	[
		"label",
		{ class: "svelte-1n46o8q" },
		"Notiz ",
		["textarea", {
			placeholder: "Mehrere Zeilen …",
			class: "svelte-1n46o8q"
		}]
	],
	" ",
	[
		"label",
		{ class: "svelte-1n46o8q" },
		" ",
		["input", {
			type: "range",
			min: "0",
			max: "100",
			step: "5",
			class: "svelte-1n46o8q"
		}]
	],
	" ",
	[
		"label",
		{ class: "line svelte-1n46o8q" },
		"Erinnerungen ",
		["input", {
			type: "checkbox",
			switch: ""
		}]
	],
	" ",
	[
		"label",
		{ class: "line svelte-1n46o8q" },
		"Erledigt ",
		["input", { type: "checkbox" }]
	],
	" ",
	[
		"label",
		{ class: "line svelte-1n46o8q" },
		"Fällig ",
		["input", { type: "date" }]
	],
	" ",
	[
		"div",
		null,
		" "
	],
	" ",
	[
		"p",
		{ class: "sub svelte-1n46o8q" },
		" "
	]
]]);
var root_6 = /* @__PURE__ */ from_tree([[
	"p",
	{ class: "sub svelte-1n46o8q" },
	" "
]]);
var root_7 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "buttons svelte-1n46o8q" },
	[
		"button",
		{ class: "action quiet svelte-1n46o8q" },
		"Berichte löschen"
	]
]]);
var root_8 = /* @__PURE__ */ from_tree([[
	"button",
	{ class: "action quiet svelte-1n46o8q" },
	"Hochladen"
]]);
var root_9 = /* @__PURE__ */ from_tree([
	["img", {
		class: "photo svelte-1n46o8q",
		width: "320",
		height: "200"
	}],
	" ",
	[
		"p",
		{ class: "note svelte-1n46o8q" },
		" "
	],
	" ",
	,
], 1);
var root_10 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "buttons svelte-1n46o8q" },
	[
		"button",
		{ class: "action quiet svelte-1n46o8q" },
		"Pünktlich erlauben"
	]
]]);
var root_11 = /* @__PURE__ */ from_tree([[
	"p",
	{ class: "note token svelte-1n46o8q" },
	" "
]]);
var root_12 = /* @__PURE__ */ from_tree([[
	"main",
	{ class: "scroll device svelte-1n46o8q" },
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Absturzberichte"
		],
		" ",
		[
			"p",
			{ class: "value svelte-1n46o8q" },
			" "
		],
		" ",
		,
		" ",
		,
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Standort"
		],
		" ",
		[
			"p",
			{ class: "value svelte-1n46o8q" },
			" "
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Position"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				" "
			]
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Zwischenablage"
		],
		" ",
		["input", { class: "field svelte-1n46o8q" }],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Kopieren"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Einfügen"
			],
			" ",
			[
				"span",
				{ class: "note svelte-1n46o8q" },
				" "
			]
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Teilen"
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Teilen …"
			],
			" ",
			[
				"span",
				{ class: "note svelte-1n46o8q" },
				" "
			]
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Foto"
		],
		" ",
		["input", {
			type: "file",
			accept: "image/*",
			hidden: ""
		}],
		" ",
		["input", {
			type: "file",
			accept: "image/*",
			capture: "environment",
			hidden: ""
		}],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Foto wählen"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Kamera"
			]
		],
		" ",
		,
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Speicher"
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"span",
				{ class: "value counter svelte-1n46o8q" },
				" "
			],
			" ",
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"+1"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Zurücksetzen"
			]
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Sicherer Speicher"
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			["input", { class: "field svelte-1n46o8q" }]
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Speichern"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Lesen"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Löschen"
			]
		],
		" ",
		[
			"p",
			{ class: "note svelte-1n46o8q" },
			" "
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Zufall"
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Zufall prüfen"
			]
		],
		" ",
		[
			"p",
			{ class: "note svelte-1n46o8q" },
			" "
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Mitteilungen"
		],
		" ",
		[
			"p",
			{ class: "note svelte-1n46o8q" },
			" "
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action svelte-1n46o8q" },
				"Erlauben"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Jetzt"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"In 5 s"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"In 2 min"
			]
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Mit Knöpfen"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Mit Bild"
			]
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Badge +1"
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Badge löschen"
			]
		],
		" ",
		,
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Push abonnieren"
			]
		],
		" ",
		,
		" ",
		[
			"p",
			{ class: "note svelte-1n46o8q" },
			" "
		]
	],
	" ",
	[
		"section",
		{ class: "card svelte-1n46o8q" },
		[
			"h2",
			{ class: "svelte-1n46o8q" },
			"Akku"
		],
		" ",
		[
			"div",
			{ class: "buttons svelte-1n46o8q" },
			[
				"span",
				{ class: "value svelte-1n46o8q" },
				" "
			],
			" ",
			[
				"button",
				{ class: "action quiet svelte-1n46o8q" },
				"Abfragen"
			]
		],
		" ",
		[
			"p",
			{ class: "note svelte-1n46o8q" },
			" "
		]
	],
	" ",
	[
		"p",
		{ class: "sub svelte-1n46o8q" },
		" "
	]
]]);
var root_13 = /* @__PURE__ */ from_tree([[
	"div",
	null,
	["input", {
		type: "checkbox",
		class: "svelte-1n46o8q"
	}],
	" ",
	[
		"span",
		{ class: "name svelte-1n46o8q" },
		" "
	],
	" ",
	[
		"span",
		{ class: "num svelte-1n46o8q" },
		" "
	]
]]);
var root_14 = /* @__PURE__ */ from_tree([
	[
		"div",
		{ class: "bar svelte-1n46o8q" },
		["input", {
			class: "field svelte-1n46o8q",
			placeholder: "Notiz"
		}],
		" ",
		[
			"span",
			{ class: "count svelte-1n46o8q" },
			" "
		]
	],
	" ",
	["main", { class: "scroll rows svelte-1n46o8q" }]
], 1);
var root_15 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "app svelte-1n46o8q" },
	[
		"header",
		{ class: "svelte-1n46o8q" },
		[
			"h1",
			{ class: "svelte-1n46o8q" },
			" "
		],
		" ",
		[
			"nav",
			{ class: "tabs svelte-1n46o8q" },
			[
				"button",
				null,
				"Todos"
			],
			" ",
			[
				"button",
				null,
				" "
			],
			" ",
			[
				"button",
				null,
				"Formular"
			],
			" ",
			[
				"button",
				null,
				"Gerät"
			]
		]
	],
	" ",
	,
]]);
function App($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => App($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		push($$props, true);
		let initial = prop($$props, "todos", 19, () => []), rowCount = prop($$props, "rows", 3, 1e3), startTab = prop($$props, "tab", 3, "todos"), remote = prop($$props, "remote", 3, ""), upload = prop($$props, "upload", 3, "");
		let tab = /* @__PURE__ */ state$1(proxy(startTab()));
		let todos = proxy(initial().map((t) => ({ ...t })));
		let draft = /* @__PURE__ */ state$1("");
		let filter = /* @__PURE__ */ state$1("all");
		let nextId = initial().length + 1;
		const left = /* @__PURE__ */ user_derived(() => todos.filter((t) => !t.done).length);
		const shown = /* @__PURE__ */ user_derived(() => get(filter) === "all" ? todos : todos.filter((t) => get(filter) === "done" ? t.done : !t.done));
		const filters = [
			{
				id: "all",
				label: "Alle"
			},
			{
				id: "open",
				label: "Offen"
			},
			{
				id: "done",
				label: "Erledigt"
			}
		];
		function add() {
			const title = get(draft).trim();
			if (!title) return;
			todos.push({
				id: nextId++,
				title,
				done: false
			});
			set(draft, "");
		}
		function remove(todo) {
			todos.splice(todos.indexOf(todo), 1);
		}
		function toggle(todo) {
			todo.done = !todo.done;
			if (todo.done) haptics.notification("success");
		}
		function toTop(todo) {
			todos.splice(todos.indexOf(todo), 1);
			todos.unshift(todo);
		}
		async function refresh() {
			if (remote()) await load();
			else await new Promise((done) => setTimeout(done, 600));
			set(status, "aktualisiert");
			setTimeout(() => set(status, ""), 1500);
		}
		let status = /* @__PURE__ */ state$1("");
		async function load() {
			set(status, "Lädt …");
			try {
				const res = await fetch(remote());
				if (!res.ok) throw new Error(`HTTP ${res.status}`);
				const list = await res.json();
				for (const t of list) todos.push({
					id: nextId++,
					title: t.title,
					done: !!t.done
				});
				set(status, `${list.length} geladen`);
				setTimeout(() => set(status, ""), 1e3);
			} catch (e) {
				set(status, `Fehler: ${e.message}`);
			}
		}
		let rows = proxy(Array.from({ length: rowCount() }, (_, i) => ({
			id: i + 1,
			title: `Zeile ${i + 1}`,
			done: i % 7 === 0
		})));
		let note = /* @__PURE__ */ state$1("");
		const ticked = /* @__PURE__ */ user_derived(() => rows.filter((r) => r.done).length);
		let prio = /* @__PURE__ */ state$1("mittel");
		let text = /* @__PURE__ */ state$1("");
		let level = /* @__PURE__ */ state$1(40);
		let alerts = /* @__PURE__ */ state$1(true);
		let done = /* @__PURE__ */ state$1(false);
		let due = /* @__PURE__ */ state$1("2026-12-24");
		let where = /* @__PURE__ */ state$1("");
		let watchId = /* @__PURE__ */ state$1(null);
		let fixes = /* @__PURE__ */ state$1(0);
		function place(p) {
			const c = p.coords;
			return `${c.latitude.toFixed(5)}, ${c.longitude.toFixed(5)} ± ${Math.round(c.accuracy)} m`;
		}
		function failed(e) {
			set(where, e.code === 1 ? "Kein Zugriff auf den Standort" : e.code === 3 ? "Zeitüberschreitung" : `Fehler: ${e.message}`, true);
		}
		function locate() {
			set(where, "Sucht …");
			navigator.geolocation.getCurrentPosition((p) => set(where, place(p), true), failed, {
				enableHighAccuracy: true,
				timeout: 15e3
			});
		}
		function follow() {
			if (get(watchId) !== null) {
				navigator.geolocation.clearWatch(get(watchId));
				set(watchId, null);
				return;
			}
			set(fixes, 0);
			set(watchId, navigator.geolocation.watchPosition((p) => {
				update(fixes);
				set(where, `${place(p)} · ${get(fixes)}×`);
			}, failed), true);
		}
		let clip = /* @__PURE__ */ state$1("Hallo aus Tern Native");
		let clipNote = /* @__PURE__ */ state$1("");
		async function copy() {
			try {
				await navigator.clipboard.writeText(get(clip));
				set(clipNote, "Kopiert");
			} catch (e) {
				set(clipNote, `${e.name}: ${e.message}`);
			}
		}
		async function paste() {
			try {
				set(clip, await navigator.clipboard.readText(), true);
				set(clipNote, "Eingefügt");
			} catch (e) {
				set(clipNote, `${e.name}: ${e.message}`);
			}
		}
		const shareData = {
			title: "Tern Native",
			text: "Svelte als native App, ohne Web View",
			url: "https://tern.land"
		};
		let shareNote = /* @__PURE__ */ state$1("");
		async function shareIt() {
			try {
				await navigator.share(shareData);
				set(shareNote, "Geteilt");
			} catch (e) {
				set(shareNote, e.name === "AbortError" ? "Abgebrochen" : `${e.name}: ${e.message}`, true);
			}
		}
		let photoInput = /* @__PURE__ */ state$1(void 0);
		let cameraInput = /* @__PURE__ */ state$1(void 0);
		let photo$1 = /* @__PURE__ */ state$1(null);
		let uploadNote = /* @__PURE__ */ state$1("");
		function picked(e) {
			const file = e.currentTarget.files?.[0];
			if (!file) return;
			if (get(photo$1)) URL.revokeObjectURL(get(photo$1).url);
			set(photo$1, {
				file,
				url: URL.createObjectURL(file),
				name: file.name,
				kb: Math.round(file.size / 1024)
			}, true);
			set(uploadNote, "");
		}
		async function send() {
			const body = new FormData();
			body.append("photo", get(photo$1).file);
			set(uploadNote, "Lädt hoch …");
			try {
				const res = await fetch(upload(), {
					method: "POST",
					body
				});
				set(uploadNote, res.ok ? `Hochgeladen: ${await res.text()}` : `HTTP ${res.status}`, true);
			} catch (e) {
				set(uploadNote, `Fehler: ${e.message}`);
			}
		}
		let count = /* @__PURE__ */ state$1(proxy(Number(localStorage.getItem("native-todo.count") ?? 0)));
		function bump(by) {
			set(count, by === 0 ? 0 : get(count) + by, true);
			localStorage.setItem("native-todo.count", String(get(count)));
		}
		let online = /* @__PURE__ */ state$1(proxy(navigator.onLine));
		const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
		user_effect(() => {
			const update = () => set(online, navigator.onLine, true);
			addEventListener("online", update);
			addEventListener("offline", update);
			return () => {
				removeEventListener("online", update);
				removeEventListener("offline", update);
			};
		});
		let secret = /* @__PURE__ */ state$1("geheim-123");
		let secretNote = /* @__PURE__ */ state$1("");
		let lastChange = /* @__PURE__ */ state$1("");
		async function secure(what) {
			try {
				if (what === "set") {
					await secureStorage.set("token", get(secret));
					set(secretNote, "Gespeichert");
				} else if (what === "get") {
					const v = await secureStorage.get("token");
					set(secretNote, v === null ? "Nichts gespeichert" : `Gelesen: ${v}`, true);
				} else {
					await secureStorage.remove("token");
					set(secretNote, "Gelöscht");
				}
			} catch (e) {
				set(secretNote, e.name === "NotSupportedError" ? "Nur in der App" : `${e.name}: ${e.message}`, true);
			}
		}
		user_effect(() => secureStorage.on("change", (c) => set(lastChange, `${c.op} ${c.key}`.trim(), true)));
		let randomNote = /* @__PURE__ */ state$1("");
		function random() {
			const uuid = crypto.randomUUID();
			const a = crypto.getRandomValues(/* @__PURE__ */ new Uint8Array(16));
			const b = crypto.getRandomValues(/* @__PURE__ */ new Uint8Array(16));
			const errorName = (f) => {
				try {
					f();
					return "kein Fehler";
				} catch (e) {
					return e.name;
				}
			};
			set(randomNote, [
				/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(uuid) ? "UUID v4 ✓" : `UUID? ${uuid}`,
				a.join() !== b.join() ? "16 Bytes ✓" : "16 Bytes gleich",
				errorName(() => crypto.getRandomValues(/* @__PURE__ */ new Uint8Array(65537))),
				errorName(() => crypto.getRandomValues(/* @__PURE__ */ new Float64Array(2)))
			].join(" · "), true);
		}
		const battery = nativeModule("battery");
		let power = /* @__PURE__ */ state$1(null);
		let powerNote = /* @__PURE__ */ state$1("");
		let powerEvents = /* @__PURE__ */ state$1(0);
		async function readPower() {
			try {
				set(power, await battery.state(), true);
				set(powerNote, "");
			} catch (e) {
				set(powerNote, e.name === "NotSupportedError" ? "Nur in der App" : `${e.name}: ${e.message}`, true);
			}
		}
		user_effect(() => {
			if (get(tab) !== "device") return;
			readPower();
			return battery.on("change", (s) => {
				set(power, s, true);
				update(powerEvents);
			});
		});
		const powerText = /* @__PURE__ */ user_derived(() => !get(power) ? "–" : `${get(power).percent < 0 ? "? %" : `${get(power).percent} %`} · ${{
			charging: "lädt",
			full: "voll",
			unplugged: "entlädt"
		}[get(power).status] ?? "unbekannt"}${get(power).low ? " · niedrig" : ""}`);
		const hasNotifications = typeof Notification !== "undefined";
		let permission = /* @__PURE__ */ state$1(proxy(hasNotifications ? Notification.permission : "unsupported"));
		let notifyNote = /* @__PURE__ */ state$1("");
		let endpoint = /* @__PURE__ */ state$1("");
		async function allow() {
			set(permission, await Notification.requestPermission(), true);
		}
		function notifyNow() {
			const n = new Notification("Todos", {
				body: `${get(left)} offen`,
				tag: "todos",
				data: { tab: "todos" }
			});
			n.onerror = () => set(notifyNote, "Nicht erlaubt");
			n.onshow = () => set(notifyNote, "Gezeigt");
		}
		function notifyActions() {
			new Notification("Neue Nachricht", {
				body: "Kommst du heute zum Treffen?",
				tag: "chat",
				data: { tab: "device" },
				actions: [{
					action: "done",
					title: "Erledigt"
				}, {
					action: "reply",
					title: "Antworten",
					type: "text",
					placeholder: "Nachricht"
				}]
			});
		}
		function notifyImage() {
			new Notification("Ausflug", {
				body: "Die Fotos vom Wochenende sind da",
				tag: "photo",
				image: photo,
				icon: photo,
				data: { tab: "device" }
			});
		}
		let badge = /* @__PURE__ */ state$1(0);
		async function setBadge(n) {
			try {
				if (n > 0) await navigator.setAppBadge(n);
				else await navigator.clearAppBadge();
				set(badge, n, true);
				set(notifyNote, n > 0 ? `Badge ${n}` : "Badge gelöscht", true);
			} catch (e) {
				set(notifyNote, `${e.name}: ${e.message}`);
			}
		}
		async function notifyLater(seconds = 5) {
			try {
				const body = seconds < 60 ? `${seconds} Sekunden sind um` : `${seconds / 60} Minuten sind um`;
				await notifications.schedule({
					at: Date.now() + seconds * 1e3,
					title: "Erinnerung",
					body,
					tag: `later-${seconds}`,
					data: { tab: "device" }
				});
				set(notifyNote, seconds < 60 ? `In ${seconds} s` : `In ${seconds / 60} min`, true);
			} catch (e) {
				set(notifyNote, e.name === "NotSupportedError" ? "Nur in der App" : `${e.name}: ${e.message}`, true);
			}
		}
		async function subscribe() {
			try {
				set(notifyNote, "Abonniert …");
				const sub = await pushManager.subscribe({ userVisibleOnly: true });
				set(endpoint, sub.endpoint, true);
				set(notifyNote, "Abonniert");
				if (hasNotifications) set(permission, Notification.permission, true);
			} catch (e) {
				set(notifyNote, `${e.name}: ${e.message}`);
			}
		}
		const token = /* @__PURE__ */ user_derived(() => (get(endpoint).includes("/3/device/") ? get(endpoint).slice(get(endpoint).lastIndexOf("/") + 1) : get(endpoint)).match(/.{1,16}/g)?.join(" ") ?? "");
		user_effect(() => notifications.on("notificationclick", (e) => {
			if (e.action) {
				const what = e.reply !== null ? `Antwort „${e.reply}“` : `Aktion ${e.action}`;
				localStorage.setItem("lastAction", what);
				set(notifyNote, what, true);
				new Notification("Erledigt", {
					body: `${what} angekommen`,
					tag: "action-done",
					silent: true
				});
				return;
			}
			const to = e.notification.data?.tab;
			if ([
				"todos",
				"rows",
				"form",
				"device"
			].includes(to)) set(tab, to, true);
			set(notifyNote, `Getippt: ${e.notification.title}`);
		}));
		user_effect(() => {
			const last = localStorage.getItem("lastAction");
			if (last && !get(notifyNote)) set(notifyNote, `Zuletzt: ${last}`);
		});
		user_effect(() => notifications.on("push", (e) => {
			const msg = e.data?.json() ?? {};
			const what = msg.title ?? `Daten ${JSON.stringify(msg.data ?? {})}`;
			localStorage.setItem("lastAction", `Push: ${what}`);
			set(notifyNote, `Push: ${what}`);
			if (!e.shown && Notification.permission === "granted") e.waitUntil(new Promise((done) => setTimeout(done, 1500)).then(() => {
				new Notification("Im Hintergrund", {
					body: `Push angekommen: ${what}`,
					tag: "background-push",
					silent: true
				});
			}));
		}));
		user_effect(() => {
			if (get(tab) === "device" && hasNotifications) set(permission, Notification.permission, true);
		});
		let exact = /* @__PURE__ */ state$1(null);
		user_effect(() => {
			if (get(tab) === "device") notifications.canScheduleExact().then((v) => set(exact, v, true));
		});
		async function allowExact() {
			set(exact, await notifications.requestScheduleExact(), true);
		}
		let crashReports = /* @__PURE__ */ state$1(proxy([]));
		async function loadCrashes() {
			set(crashReports, await crashes.pending(), true);
		}
		async function clearCrashes() {
			for (const r of get(crashReports)) await crashes.remove(r.id);
			await loadCrashes();
		}
		user_effect(() => {
			if (get(tab) === "device") loadCrashes();
		});
		let drag = /* @__PURE__ */ state$1(proxy({
			x: 0,
			y: 0,
			v: 0,
			moving: false
		}));
		function dragged(e) {
			if (e.phase === "start" || e.phase === "move") {
				set(drag, {
					x: e.dx,
					y: e.dy,
					v: get(drag).v,
					moving: true
				}, true);
				return;
			}
			set(drag, {
				x: 0,
				y: 0,
				v: Math.round(Math.hypot(e.vx, e.vy)),
				moving: false
			}, true);
			haptics.impact("light");
		}
		var div = root_15();
		var header = child(div);
		var h1 = child(header);
		var text_1 = only_child(h1, true);
		var nav = sibling(h1, 2);
		var button = child(nav);
		let classes;
		var button_1 = sibling(button, 2);
		let classes_1;
		var text_2 = only_child(button_1);
		var button_2 = sibling(button_1, 2);
		let classes_2;
		var button_3 = sibling(button_2, 2);
		let classes_3;
		reset(nav);
		reset(header);
		var node = sibling(header, 2);
		var consequent_1 = ($$anchor) => {
			var main = root_4();
			var p_1 = child(main);
			var text_3 = only_child(p_1);
			var div_1 = sibling(p_1, 2);
			var input = child(div_1);
			remove_input_defaults(input);
			var button_4 = sibling(input, 2);
			reset(div_1);
			var div_2 = sibling(div_1, 2);
			var node_1 = child(div_2);
			each(node_1, 17, () => filters, (f) => f.id, ($$anchor, f) => {
				var button_5 = root();
				let classes_4;
				var text_4 = only_child(button_5, true);
				template_effect(() => {
					classes_4 = set_class(button_5, 0, "filter svelte-1n46o8q", null, classes_4, { active: get(filter) === get(f).id });
					set_text(text_4, get(f).label);
				});
				event("click", button_5, () => set(filter, get(f).id, true));
				append($$anchor, button_5);
			});
			var node_2 = sibling(node_1, 2);
			var consequent = ($$anchor) => {
				var button_6 = root_1();
				event("click", button_6, load);
				append($$anchor, button_6);
			};
			if_block(node_2, ($$render) => {
				if (remote()) $$render(consequent);
			});
			reset(div_2);
			var ul = sibling(div_2, 2);
			each(ul, 21, () => get(shown), (todo) => todo.id, ($$anchor, todo) => {
				var li = root_2();
				let classes_5;
				var button_7 = child(li);
				var text_5 = only_child(button_7, true);
				var span = sibling(button_7, 2);
				var text_6 = only_child(span, true);
				var span_1 = sibling(span, 2);
				var button_8 = only_child(span_1);
				var span_2 = sibling(span_1, 2);
				var button_9 = child(span_2);
				var text_7 = only_child(button_9, true);
				reset(span_2);
				var menu = sibling(span_2, 2);
				var button_10 = child(menu);
				var text_8 = only_child(button_10, true);
				var button_11 = sibling(button_10, 2);
				var button_12 = sibling(button_11, 2);
				reset(menu);
				reset(li);
				template_effect(() => {
					classes_5 = set_class(li, 0, "svelte-1n46o8q", null, classes_5, { done: get(todo).done });
					set_text(text_5, get(todo).done ? "✓" : "");
					set_text(text_6, get(todo).title);
					set_attribute(button_9, "data-native-icon", get(todo).done ? "arrow.uturn.backward" : "checkmark");
					set_text(text_7, get(todo).done ? "Offen" : "Erledigt");
					set_attribute(button_10, "data-native-icon", get(todo).done ? "circle" : "checkmark.circle");
					set_text(text_8, get(todo).done ? "Als offen markieren" : "Erledigt");
				});
				event("click", button_7, () => toggle(get(todo)));
				event("click", button_8, () => remove(get(todo)));
				event("click", button_9, () => toggle(get(todo)));
				event("click", button_10, () => toggle(get(todo)));
				event("click", button_11, () => toTop(get(todo)));
				event("click", button_12, () => remove(get(todo)));
				append($$anchor, li);
			}, ($$anchor) => {
				append($$anchor, root_3());
			});
			reset(ul);
			reset(main);
			template_effect(() => {
				set_text(text_3, `${get(left) ?? ""} offen · ${todos.length ?? ""} insgesamt${get(status) ? ` · ${get(status)}` : ""}`);
				set_value(input, get(draft));
			});
			event("refresh", main, refresh);
			event("input", input, (__tern_e) => {
				set(draft, __tern_e.target.value, true);
			});
			event("keydown", input, (e) => e.key === "Enter" && add());
			event("click", button_4, add);
			append($$anchor, main);
		};
		var consequent_2 = ($$anchor) => {
			var main_1 = root_5();
			var label = child(main_1);
			var select = sibling(child(label));
			sibling(sibling(child(select)));
			reset(select);
			reset(label);
			var label_1 = sibling(label, 2);
			var textarea = sibling(child(label_1));
			remove_textarea_child(textarea);
			reset(label_1);
			var label_2 = sibling(label_1, 2);
			var text_9 = child(label_2);
			var input_1 = sibling(text_9);
			remove_input_defaults(input_1);
			reset(label_2);
			var label_3 = sibling(label_2, 2);
			var input_2 = sibling(child(label_3));
			remove_input_defaults(input_2);
			reset(label_3);
			var label_4 = sibling(label_3, 2);
			var input_3 = sibling(child(label_4));
			remove_input_defaults(input_3);
			reset(label_4);
			var label_5 = sibling(label_4, 2);
			var input_4 = sibling(child(label_5));
			remove_input_defaults(input_4);
			reset(label_5);
			var div_3 = sibling(label_5, 2);
			let classes_6;
			var text_10 = only_child(div_3, true);
			action(div_3, ($$node, $$action_arg) => pan?.($$node, $$action_arg), () => dragged);
			var text_11 = only_child(sibling(div_3, 2));
			reset(main_1);
			template_effect(($0, $1) => {
				set_value(select, get(prio));
				set_value(textarea, get(text));
				set_text(text_9, `Lautstärke ${get(level) ?? ""} `);
				set_value(input_1, get(level));
				set_checked(input_2, get(alerts));
				set_checked(input_3, get(done));
				set_value(input_4, get(due));
				classes_6 = set_class(div_3, 0, "drag svelte-1n46o8q", null, classes_6, { moving: get(drag).moving });
				set_style(div_3, `left: ${get(drag).x ?? ""}px; top: ${get(drag).y ?? ""}px`);
				set_text(text_10, $0);
				set_text(text_11, `${get(prio) ?? ""} · ${$1 ?? ""} Zeilen · ${get(level) ?? ""} · ${get(alerts) ? "an" : "aus"} · ${get(done) ? "erledigt" : "offen"} · ${get(due) ?? ""}`);
			}, [() => get(drag).moving ? `${Math.round(get(drag).x)}, ${Math.round(get(drag).y)}` : get(drag).v ? `Zieh mich · ${get(drag).v} px/s` : "Zieh mich", () => get(text).split("\n").length]);
			event("change", select, (__tern_e) => {
				set(prio, __tern_e.target.value, true);
			});
			event("input", textarea, (__tern_e) => {
				set(text, __tern_e.target.value, true);
			});
			event("input", input_1, (__tern_e) => {
				set(level, __tern_e.target.value === "" ? null : +__tern_e.target.value, true);
			});
			event("change", input_2, (__tern_e) => {
				set(alerts, __tern_e.target.checked, true);
			});
			event("change", input_3, (__tern_e) => {
				set(done, __tern_e.target.checked, true);
			});
			event("input", input_4, (__tern_e) => {
				set(due, __tern_e.target.value, true);
			});
			append($$anchor, main_1);
		};
		var consequent_8 = ($$anchor) => {
			var main_2 = root_12();
			var section = child(main_2);
			var p_3 = sibling(child(section), 2);
			var text_12 = only_child(p_3);
			var node_3 = sibling(p_3, 2);
			each(node_3, 17, () => get(crashReports), (r) => r.id, ($$anchor, r) => {
				var p_4 = root_6();
				var text_13 = only_child(p_4);
				template_effect(() => set_text(text_13, `${get(r).kind ?? ""}: ${get(r).message ?? ""}`));
				append($$anchor, p_4);
			});
			var node_4 = sibling(node_3, 2);
			var consequent_3 = ($$anchor) => {
				var div_4 = root_7();
				event("click", only_child(div_4), clearCrashes);
				append($$anchor, div_4);
			};
			if_block(node_4, ($$render) => {
				if (get(crashReports).length) $$render(consequent_3);
			});
			reset(section);
			var section_1 = sibling(section, 2);
			var p_5 = sibling(child(section_1), 2);
			var text_14 = only_child(p_5, true);
			var div_5 = sibling(p_5, 2);
			var button_14 = child(div_5);
			var button_15 = sibling(button_14, 2);
			var text_15 = only_child(button_15, true);
			reset(div_5);
			reset(section_1);
			var section_2 = sibling(section_1, 2);
			var input_5 = sibling(child(section_2), 2);
			remove_input_defaults(input_5);
			var div_6 = sibling(input_5, 2);
			var button_16 = child(div_6);
			var button_17 = sibling(button_16, 2);
			var text_16 = only_child(sibling(button_17, 2), true);
			reset(div_6);
			reset(section_2);
			var section_3 = sibling(section_2, 2);
			var div_7 = sibling(child(section_3), 2);
			var button_18 = child(div_7);
			var text_17 = only_child(sibling(button_18, 2), true);
			reset(div_7);
			reset(section_3);
			var section_4 = sibling(section_3, 2);
			var input_6 = sibling(child(section_4), 2);
			bind_this(input_6, ($$value) => set(photoInput, $$value), () => get(photoInput));
			var input_7 = sibling(input_6, 2);
			bind_this(input_7, ($$value) => set(cameraInput, $$value), () => get(cameraInput));
			var div_8 = sibling(input_7, 2);
			var button_19 = child(div_8);
			var button_20 = sibling(button_19, 2);
			reset(div_8);
			var node_5 = sibling(div_8, 2);
			var consequent_5 = ($$anchor) => {
				var fragment = root_9();
				var img = first_child(fragment);
				var p_6 = sibling(img, 2);
				var text_18 = only_child(p_6);
				var node_6 = sibling(p_6, 2);
				var consequent_4 = ($$anchor) => {
					var button_21 = root_8();
					event("click", button_21, send);
					append($$anchor, button_21);
				};
				if_block(node_6, ($$render) => {
					if (upload()) $$render(consequent_4);
				});
				template_effect(() => {
					set_attribute(img, "src", get(photo$1).url);
					set_attribute(img, "alt", get(photo$1).name);
					set_text(text_18, `${get(photo$1).name ?? ""} · ${get(photo$1).kb ?? ""} KB${get(uploadNote) ? ` · ${get(uploadNote)}` : ""}`);
				});
				append($$anchor, fragment);
			};
			if_block(node_5, ($$render) => {
				if (get(photo$1)) $$render(consequent_5);
			});
			reset(section_4);
			var section_5 = sibling(section_4, 2);
			var div_9 = sibling(child(section_5), 2);
			var span_5 = child(div_9);
			var text_19 = only_child(span_5, true);
			var button_22 = sibling(span_5, 2);
			var button_23 = sibling(button_22, 2);
			reset(div_9);
			reset(section_5);
			var section_6 = sibling(section_5, 2);
			var div_10 = sibling(child(section_6), 2);
			var input_8 = child(div_10);
			remove_input_defaults(input_8);
			reset(div_10);
			var div_11 = sibling(div_10, 2);
			var button_24 = child(div_11);
			var button_25 = sibling(button_24, 2);
			var button_26 = sibling(button_25, 2);
			reset(div_11);
			var text_20 = only_child(sibling(div_11, 2));
			reset(section_6);
			var section_7 = sibling(section_6, 2);
			var div_12 = sibling(child(section_7), 2);
			var button_27 = only_child(div_12);
			var text_21 = only_child(sibling(div_12, 2), true);
			reset(section_7);
			var section_8 = sibling(section_7, 2);
			var p_9 = sibling(child(section_8), 2);
			var text_22 = only_child(p_9);
			var div_13 = sibling(p_9, 2);
			var button_28 = child(div_13);
			var button_29 = sibling(button_28, 2);
			var button_30 = sibling(button_29, 2);
			var button_31 = sibling(button_30, 2);
			reset(div_13);
			var div_14 = sibling(div_13, 2);
			var button_32 = child(div_14);
			var button_33 = sibling(button_32, 2);
			reset(div_14);
			var div_15 = sibling(div_14, 2);
			var button_34 = child(div_15);
			var button_35 = sibling(button_34, 2);
			reset(div_15);
			var node_7 = sibling(div_15, 2);
			var consequent_6 = ($$anchor) => {
				var div_16 = root_10();
				event("click", only_child(div_16), allowExact);
				append($$anchor, div_16);
			};
			if_block(node_7, ($$render) => {
				if (get(exact) === false && notifications.available) $$render(consequent_6);
			});
			var div_17 = sibling(node_7, 2);
			var button_37 = only_child(div_17);
			var node_8 = sibling(div_17, 2);
			var consequent_7 = ($$anchor) => {
				var p_10 = root_11();
				var text_23 = only_child(p_10, true);
				template_effect(() => set_text(text_23, get(token)));
				append($$anchor, p_10);
			};
			if_block(node_8, ($$render) => {
				if (get(token)) $$render(consequent_7);
			});
			var text_24 = only_child(sibling(node_8, 2), true);
			reset(section_8);
			var section_9 = sibling(section_8, 2);
			var div_18 = sibling(child(section_9), 2);
			var span_6 = child(div_18);
			var text_25 = only_child(span_6, true);
			var button_38 = sibling(span_6, 2);
			reset(div_18);
			var text_26 = only_child(sibling(div_18, 2), true);
			reset(section_9);
			var text_27 = only_child(sibling(section_9, 2));
			reset(main_2);
			template_effect(($0) => {
				set_text(text_12, `${get(crashReports).length ?? ""} gespeichert`);
				set_text(text_14, get(where) || "–");
				set_text(text_15, get(watchId) === null ? "Verfolgen" : "Stopp");
				set_value(input_5, get(clip));
				set_text(text_16, get(clipNote));
				set_attribute(button_18, "disabled", $0);
				set_text(text_17, get(shareNote));
				set_text(text_19, get(count));
				set_value(input_8, get(secret));
				set_text(text_20, `${get(secretNote) ?? ""}${get(lastChange) ? ` · Ereignis: ${get(lastChange)}` : ""}`);
				set_text(text_21, get(randomNote));
				set_text(text_22, `Berechtigung: ${{
					granted: "erlaubt",
					denied: "abgelehnt",
					default: "nicht gefragt",
					unsupported: "nicht verfügbar"
				}[get(permission)] ?? ""}${get(exact) === null ? "" : get(exact) ? " · pünktlich" : " · ungefähr pünktlich"}`);
				set_attribute(button_28, "disabled", get(permission) !== "default");
				set_attribute(button_29, "disabled", get(permission) !== "granted");
				set_attribute(button_30, "disabled", get(permission) !== "granted");
				set_attribute(button_31, "disabled", get(permission) !== "granted");
				set_attribute(button_32, "disabled", get(permission) !== "granted");
				set_attribute(button_33, "disabled", get(permission) !== "granted");
				set_attribute(button_34, "disabled", get(permission) !== "granted");
				set_attribute(button_35, "disabled", get(permission) !== "granted" || get(badge) === 0);
				set_text(text_24, get(notifyNote));
				set_text(text_25, get(powerText));
				set_text(text_26, get(powerNote) || `Modul battery · ${get(powerEvents)} Ereignisse`);
				set_text(text_27, `${navigator.language ?? ""} · ${get(online) ? "online" : "offline"} · Bewegung ${reduced ? "reduziert" : "normal"}`);
			}, [() => !navigator.canShare?.(shareData)]);
			event("click", button_14, locate);
			event("click", button_15, follow);
			event("input", input_5, (__tern_e) => {
				set(clip, __tern_e.target.value, true);
			});
			event("click", button_16, copy);
			event("click", button_17, paste);
			event("click", button_18, shareIt);
			event("change", input_6, picked);
			event("change", input_7, picked);
			event("click", button_19, () => get(photoInput).click());
			event("click", button_20, () => get(cameraInput).click());
			event("click", button_22, () => bump(1));
			event("click", button_23, () => bump(0));
			event("input", input_8, (__tern_e) => {
				set(secret, __tern_e.target.value, true);
			});
			event("click", button_24, () => secure("set"));
			event("click", button_25, () => secure("get"));
			event("click", button_26, () => secure("remove"));
			event("click", button_27, random);
			event("click", button_28, allow);
			event("click", button_29, notifyNow);
			event("click", button_30, () => notifyLater(5));
			event("click", button_31, () => notifyLater(120));
			event("click", button_32, notifyActions);
			event("click", button_33, notifyImage);
			event("click", button_34, () => setBadge(get(badge) + 1));
			event("click", button_35, () => setBadge(0));
			event("click", button_37, subscribe);
			event("click", button_38, readPower);
			append($$anchor, main_2);
		};
		var alternate = ($$anchor) => {
			var fragment_1 = root_14();
			var div_19 = first_child(fragment_1);
			var input_9 = child(div_19);
			remove_input_defaults(input_9);
			var text_28 = only_child(sibling(input_9, 2));
			reset(div_19);
			var main_3 = sibling(div_19, 2);
			each(main_3, 21, () => rows, (row) => row.id, ($$anchor, row, $$index_3) => {
				var div_20 = root_13();
				let classes_7;
				var input_10 = child(div_20);
				remove_input_defaults(input_10);
				var span_8 = sibling(input_10, 2);
				var text_29 = only_child(span_8, true);
				var text_30 = only_child(sibling(span_8, 2));
				reset(div_20);
				template_effect(() => {
					classes_7 = set_class(div_20, 0, "row svelte-1n46o8q", null, classes_7, { ticked: get(row).done });
					set_checked(input_10, get(row).done);
					set_text(text_29, get(row).title);
					set_text(text_30, `#${get(row).id ?? ""}`);
				});
				event("change", input_10, (__tern_e) => {
					get(row).done = __tern_e.target.checked;
				});
				append($$anchor, div_20);
			});
			reset(main_3);
			template_effect(() => {
				set_value(input_9, get(note));
				set_text(text_28, `${get(note).length ?? ""} Zeichen · ${get(ticked) ?? ""} ✓`);
			});
			event("input", input_9, (__tern_e) => {
				set(note, __tern_e.target.value, true);
			});
			append($$anchor, fragment_1);
		};
		if_block(node, ($$render) => {
			if (get(tab) === "todos") $$render(consequent_1);
			else if (get(tab) === "form") $$render(consequent_2, 1);
			else if (get(tab) === "device") $$render(consequent_8, 2);
			else $$render(alternate, -1);
		});
		reset(div);
		template_effect(() => {
			set_text(text_1, get(tab) === "todos" ? "Todos" : get(tab) === "rows" ? "Liste" : get(tab) === "device" ? "Gerät" : "Formular");
			classes = set_class(button, 0, "tab svelte-1n46o8q", null, classes, { active: get(tab) === "todos" });
			classes_1 = set_class(button_1, 0, "tab svelte-1n46o8q", null, classes_1, { active: get(tab) === "rows" });
			set_text(text_2, `${rows.length ?? ""} Zeilen`);
			classes_2 = set_class(button_2, 0, "tab svelte-1n46o8q", null, classes_2, { active: get(tab) === "form" });
			classes_3 = set_class(button_3, 0, "tab svelte-1n46o8q", null, classes_3, { active: get(tab) === "device" });
		});
		event("click", button, () => set(tab, "todos"));
		event("click", button_1, () => set(tab, "rows"));
		event("click", button_2, () => set(tab, "form"));
		event("click", button_3, () => set(tab, "device"));
		append($$anchor, div);
		pop();
	} finally {
		pop_renderer($$previous_renderer);
	}
}
// src/native.js
createNativeApp(App);
