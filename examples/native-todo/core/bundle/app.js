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
	const id = next$2++;
	if (typeof fn !== "function") return id;
	timers.set(id, {
		fn,
		args
	});
	arm(id, ms ?? 0);
	return id;
}
function setInterval_(fn, ms, ...args) {
	const id = next$2++;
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
var timers, next$2, g$6;
var init_timers = __esmMin((() => {
	timers = /* @__PURE__ */ new Map();
	next$2 = 1;
	g$6 = globalThis;
	g$6.setTimeout = setTimeout_;
	g$6.setInterval = setInterval_;
	g$6.clearTimeout = clear;
	g$6.clearInterval = clear;
	g$6.setImmediate = (fn, ...args) => setTimeout_(fn, 0, ...args);
	g$6.clearImmediate = clear;
	g$6.requestAnimationFrame = (fn) => setTimeout_(() => fn(Date.now()), 16);
	g$6.cancelAnimationFrame = clear;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/flags/index.js
function enable_legacy_mode_flag() {
	legacy_mode_flag = true;
}
function enable_custom_renderers_flag() {
	custom_renderers_flag = true;
}
var legacy_mode_flag, custom_renderers_flag;
var init_flags = __esmMin((() => {
	/** True if we're not certain that we only have Svelte 5 code in the compilation */
	legacy_mode_flag = false;
	/** True if custom renderers are used */
	custom_renderers_flag = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/flags/custom-renderer.js
var init_custom_renderer$1 = __esmMin((() => {
	init_flags();
	enable_custom_renderers_flag();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/custom-renderer/index.js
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/renderer/index.js
var init_renderer$1 = __esmMin((() => {
	init_custom_renderer$1();
}));
// ../../packages/tern/dist/native/motion.js
function run$2(node, fn, params, options) {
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
	const c = run$2(node, fn, params, { direction: dir });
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
		const c = run$2(node, fn, {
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
	for (let i = 0; i <= n; i++) e.push(round$1(easing(i / n)));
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
var neutral, linear, round$1, DISTANCES, sent;
var init_motion = __esmMin((() => {
	/** What a neutral element's computed style says. */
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
	round$1 = (v) => Math.round(v * 1e4) / 1e4;
	/** The distances (pixels) at which an animation's duration is asked for. */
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
/**
* Sets what an iframe's contentWindow is and what a message from its page
* does (frames.ts). Experimental.
*/
function setFrames(win, message) {
	frameWindow$1 = win;
	frameMessage$1 = message;
}
/** Sets what a click on a file input does: open the picker (webapis.ts), from the element clicked. Experimental. */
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
	const bubbles = !noBubble.has(type);
	if (bubbles) documentPhase(event, type, true);
	for (let n = target; n && !stopped; n = n.parent) {
		const h = n.listeners?.[type];
		const more = n.extra?.[type];
		if (h || more) {
			event.currentTarget = n;
			if (h) wait(h.call(n, event));
			if (more) for (const f of [...more]) wait(f.call(n, event));
		}
		if (!bubbles) break;
	}
	if (!stopped && bubbles) documentPhase(event, type, false);
	if (!stopped && windowPhase && windowTypes.has(type)) {
		const current = event.currentTarget;
		windowPhase(event);
		event.currentTarget = current;
	}
	return event;
}
/** Sets what runs window's listeners for an event that bubbled (webapis.ts). Experimental. */
function setWindowPhase(fn) {
	windowPhase = fn;
}
function hover(from, to, x, y) {
	const chain = (n) => {
		const out = [];
		for (let p = n; p; p = p.parent) if (p.kind === "element") out.push(p);
		return out;
	};
	const left = chain(from);
	const entered = chain(to);
	const inTo = new Set(entered);
	const inFrom = new Set(left);
	const base = {
		clientX: x,
		clientY: y,
		pointerType: "mouse",
		pointerId: 1,
		isPrimary: true,
		button: -1,
		buttons: 0
	};
	for (const kind of ["pointer", "mouse"]) if (from) {
		fire(from, kind + "out", {
			...base,
			relatedTarget: to
		});
		for (const n of left) if (!inTo.has(n)) fire(n, kind + "leave", {
			...base,
			relatedTarget: to
		});
	}
	for (const kind of ["pointer", "mouse"]) if (to) {
		fire(to, kind + "over", {
			...base,
			relatedTarget: from
		});
		for (const n of [...entered].reverse()) if (!inFrom.has(n)) fire(n, kind + "enter", {
			...base,
			relatedTarget: from
		});
	}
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
/**
* Submits a form as a browser would: its fields' constraints are checked
* first (unless the form has novalidate or the submitter formnovalidate),
* then a submit event, then the default action. Experimental.
*/
function submit(form, submitter) {
	if (!truthy(form.attrs.novalidate) && !truthy(submitter?.attrs.formnovalidate) && !form.reportValidity()) return;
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
	if (type === "tern:hover") {
		const d = detail ?? {};
		hover(nodes.get(Number(d.from)) ?? null, nodes.get(Number(d.to)) ?? null, d.x, d.y);
		return true;
	}
	if (type === "tern:message") {
		frameMessage$1?.(target, detail ?? {});
		return true;
	}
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
	if (type === "load" && target.tag === "img" && detail && typeof detail.naturalWidth === "number") {
		target.naturalWidth = detail.naturalWidth;
		target.naturalHeight = Number(detail.naturalHeight) || 0;
	}
	if (detail && typeof detail.checked === "boolean") {
		target.checked = detail.checked;
		target.attrs.checked = detail.checked;
	}
	if (target.userInvalid && (type === "input" || type === "change")) {
		for (const f of target.type === "radio" ? radioGroup(target) : [target]) if (f.userInvalid && f.validity.valid) markInvalid(f, false);
	}
	if (type === "focus") {
		blurred.delete(target);
		focused = target;
	}
	if (type === "blur" || type === "focusout") {
		if (blurred.has(target)) {
			if (type === "focusout") blurred.delete(target);
			return true;
		}
		if (focused === target) focused = null;
	}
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
	if (type === "outside") {
		const outside = (typeof detail?.at === "number" ? nodes.get(detail.at) : void 0) ?? documentNode();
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
		return true;
	}
	if (type === "dismiss") {
		dismiss$1(target);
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
			picker?.(n, target);
			break;
		}
		if (n.tag === "label") {
			const c = labeled(n);
			if (c && isFileInput(c) && !c.contains(target)) {
				picker?.(c, target);
				break;
			}
			if (c && isToggle(c) && !c.contains(target) && !c.disabled) {
				toggle(c);
				break;
			}
			if (c && isTextField(c) && !c.contains(target) && !c.disabled) {
				c.focus();
				break;
			}
		}
		if ((n.tag === "button" || n.tag === "input") && !n.disabled) {
			const form = formOwner(n);
			if (form && submitsForm(n)) submit(form, n);
			else if (form && n.type === "reset") {
				if (!fire(form, "reset").defaultPrevented) form.reset();
			}
			break;
		}
	}
	else if (type === "keydown" && detail?.key === "Enter" && target.tag === "input") {
		const form = formOwner(target);
		if (form) submit(form, formControls(form, "button, input").find((b) => submitsForm(b) && !b.disabled) ?? null);
	}
	return true;
}
function intAttr(v) {
	if (v == null || v === false || v === "") return null;
	const n = Number(v);
	return Number.isInteger(n) && n >= 0 ? n : null;
}
function numAttr(v) {
	if (v == null || v === false || v === "") return null;
	const n = Number(v);
	return Number.isFinite(n) ? n : null;
}
function radioGroup(r) {
	if (!r.name) return [r];
	let root = r;
	const form = r.closest("form");
	if (form) root = form;
	else while (root.parent) root = root.parent;
	return root.querySelectorAll("input").filter((i) => i.type === "radio" && i.name === r.name);
}
function markInvalid(n, on) {
	if (on === !!n.userInvalid) return;
	n.userInvalid = on;
	if (on) ops.push(7, n.id, userInvalidAttr, "");
	else ops.push(8, n.id, userInvalidAttr);
}
function isTextField(n) {
	return n.tag === "textarea" || n.tag === "input" && textTypes.has(String(n.attrs.type ?? "").toLowerCase());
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
function formOwner(n) {
	const id = n.attrs.form;
	if (id == null || id === false) return n.closest("form");
	let root = n;
	while (root.parent) root = root.parent;
	return root.querySelectorAll("form").find((x) => x.attrs.id === String(id)) ?? null;
}
/** The elements matching sel whose form is form: those inside it without a form attribute of their own, and those anywhere in its tree that name it, in tree order. Experimental. */
function formControls(form, sel) {
	let root = form;
	while (root.parent) root = root.parent;
	const id = form.attrs.id;
	const inside = form.querySelectorAll(sel);
	if (id == null || id === false || id === "") return inside.filter((c) => formOwner(c) === form);
	return root.querySelectorAll(sel).filter((c) => formOwner(c) === form);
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
function dismiss$1(target) {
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
var ops, fresh, nodes, ids, noAttrs, styleProto, NativeNode, kebab, focused, blurred, screens, booleanAttrs, motionAttrs, TOKEN, renderer, defaults, frameWindow$1, frameMessage$1, picker, noBubble, windowTypes, windowPhase, documentListeners, docNode, emailRe, urlRe, userInvalidAttr, textTypes;
var init_renderer = __esmMin((() => {
	init_renderer$1();
	init_motion();
	ops = [];
	/** Fields made since the last drain, whose first value it keeps. */
	fresh = [];
	/** Every live element by id, so the host can address them in events. */
	nodes = /* @__PURE__ */ new Map();
	ids = 0;
	/** The attributes of nodes that aren't elements: none. */
	noAttrs = Object.freeze({});
	styleProto = {
		setProperty(k, v) {
			this[k] = v;
		},
		removeProperty(k) {
			delete this[k];
		}
	};
	/**
	* A node of the native tree. Experimental.
	*
	* value and checked mirror the attributes of the same name, and dispatch
	* updates them from the event's detail, so handlers can read
	* `event.target.value` and `event.target.checked` as in the DOM. Elements
	* also have the parts of the DOM's API that components commonly use:
	* attributes, closest, querySelector, focus, and event listeners.
	*/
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
		/**
		* An <iframe>'s window, which the app posts messages to (frames.ts);
		* null for other elements and an iframe that isn't connected.
		*/
		get contentWindow() {
			return this.tag === "iframe" && this.isConnected ? frameWindow$1?.(this) ?? null : null;
		}
		/** An iframe's document: null, as for a page of another origin. */
		get contentDocument() {
			return null;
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
		/** The form a control belongs to: the one its form attribute names, else its closest. */
		get form() {
			return formOwner(this);
		}
		/** A form's controls, in tree order: its own and those that name it with a form attribute. */
		get elements() {
			return this.tag === "form" ? formControls(this, "input, textarea, select, button, fieldset, output, object") : [];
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
			if (this.kind === "element" && nodes.get(this.id) === this) {
				blurred.delete(this);
				focused = this;
				ops.push(14, this.id);
			}
		}
		/**
		* Takes focus away, as in a browser: a text field gives up the
		* keyboard, and blur and focusout fire. document.activeElement is
		* then document.body.
		*/
		blur() {
			if (focused !== this) return;
			focused = null;
			blurred.add(this);
			ops.push(28, this.id);
			fire(this, "blur");
			fire(this, "focusout");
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
			const v = this.validity;
			if (v.valid) return "";
			if (v.customError) return this.customError;
			if (v.valueMissing) return this.type === "checkbox" ? "Please check this box." : this.type === "radio" ? "Please select one of these options." : "Please fill out this field.";
			if (v.typeMismatch) return this.type === "email" ? "Please enter an email address." : "Please enter a URL.";
			if (v.tooShort) return `Please use at least ${this.attrs.minlength} characters.`;
			if (v.tooLong) return `Please use no more than ${this.attrs.maxlength} characters.`;
			if (v.rangeUnderflow) return `Value must be ${this.attrs.min} or more.`;
			if (v.rangeOverflow) return `Value must be ${this.attrs.max} or less.`;
			return "Please match the requested format.";
		}
		get validity() {
			const v = {
				valid: true,
				customError: !!this.customError,
				valueMissing: false,
				typeMismatch: false,
				patternMismatch: false,
				tooShort: false,
				tooLong: false,
				rangeUnderflow: false,
				rangeOverflow: false
			};
			if (this.willValidate) {
				const t = this.type;
				const value = this.value;
				if (truthy(this.attrs.required)) {
					if (t === "checkbox") v.valueMissing = !this.checked;
					else if (t === "radio") v.valueMissing = !radioGroup(this).some((r) => r.checked);
					else v.valueMissing = value === "";
				}
				if (value !== "" && t !== "checkbox" && t !== "radio" && this.tag !== "select") {
					if (t === "email") v.typeMismatch = !value.split(truthy(this.attrs.multiple) ? "," : "\0").every((e) => emailRe.test(e.trim()));
					else if (t === "url") v.typeMismatch = !urlRe.test(value);
					const len = [...value].length;
					const min = intAttr(this.attrs.minlength);
					const max = intAttr(this.attrs.maxlength);
					v.tooShort = min !== null && len < min;
					v.tooLong = max !== null && len > max;
					const pattern = this.attrs.pattern;
					if (pattern != null && pattern !== false && this.tag === "input") try {
						v.patternMismatch = !new RegExp(`^(?:${String(pattern)})$`, "u").test(value);
					} catch {}
					if (t === "number" || t === "range") {
						const n = Number(value);
						const lo = numAttr(this.attrs.min);
						const hi = numAttr(this.attrs.max);
						v.rangeUnderflow = lo !== null && n < lo;
						v.rangeOverflow = hi !== null && n > hi;
					}
				}
			}
			v.valid = !(v.customError || v.valueMissing || v.typeMismatch || v.patternMismatch || v.tooShort || v.tooLong || v.rangeUnderflow || v.rangeOverflow);
			return v;
		}
		/** Whether the control is checked: not disabled, read-only, hidden or a button. */
		get willValidate() {
			if (this.tag !== "input" && this.tag !== "textarea" && this.tag !== "select") return false;
			if (this.disabled || this.closest("fieldset[disabled]")) return false;
			if (this.tag === "select") return true;
			if (truthy(this.attrs.readonly)) return false;
			const t = this.type;
			return t !== "hidden" && t !== "submit" && t !== "reset" && t !== "button" && t !== "image";
		}
		checkValidity() {
			if (this.tag === "form") {
				let ok = true;
				for (const f of formControls(this, "input, textarea, select")) if (!f.checkValidity()) ok = false;
				return ok;
			}
			if (!this.willValidate || this.validity.valid) return true;
			fire(this, "invalid");
			return false;
		}
		/** checkValidity, and marks what's invalid for :user-invalid; the first invalid field gets the keyboard. */
		reportValidity() {
			const fields = this.tag === "form" ? formControls(this, "input, textarea, select") : [this];
			let first = null;
			for (const f of fields) {
				if (!f.willValidate || f.validity.valid) continue;
				const e = fire(f, "invalid");
				markInvalid(f, true);
				if (!first && !e.defaultPrevented) first = f;
			}
			if (first) first.focus();
			return fields.every((f) => !f.willValidate || f.validity.valid);
		}
		/** A form's reset: its fields get their first values back. */
		/** A form's requestSubmit: the submit event, then the default action. */
		requestSubmit(submitter) {
			submit(this, submitter ?? null);
		}
		reset() {
			for (const f of formControls(this, "input, textarea, select")) {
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
		/** An <img>'s picture's size in pixels, once it loaded; 0 before. */
		naturalWidth = 0;
		naturalHeight = 0;
		/**
		* The src attribute, as img.src = … sets it (a URL, or the data: URL
		* of URL.createObjectURL). Unlike a browser's, it reads the attribute
		* as written, not resolved against the page's URL.
		*/
		get src() {
			return String(this.attrs.src ?? "");
		}
		set src(v) {
			if (String(v) !== this.src) this.naturalWidth = this.naturalHeight = 0;
			setAttr(this, "src", String(v));
		}
		get alt() {
			return String(this.attrs.alt ?? "");
		}
		set alt(v) {
			setAttr(this, "alt", String(v));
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
		userInvalid: false,
		defaultValue: void 0,
		returnValue: "",
		files: null,
		_style: null,
		gone: false,
		motion: null,
		measure: null,
		measuring: null
	});
	/** The element that has the keyboard, as far as the app knows. */
	focused = null;
	/** Elements blur() took focus from, until the host says the same. */
	blurred = /* @__PURE__ */ new WeakSet();
	/** The roots of the open screens: a node under one of them is on screen. */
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
	frameWindow$1 = null;
	frameMessage$1 = null;
	picker = null;
	noBubble = /* @__PURE__ */ new Set([
		"pointerenter",
		"pointerleave",
		"mouseenter",
		"mouseleave"
	]);
	windowTypes = /* @__PURE__ */ new Set([
		"keydown",
		"keyup",
		"click",
		"contextmenu",
		"pointerdown",
		"pointerup",
		"pointermove",
		"pointerover",
		"pointerout",
		"mousedown",
		"mouseup",
		"mousemove",
		"mouseover",
		"mouseout"
	]);
	windowPhase = null;
	/** The document's listeners, by event type (web.ts's document adds them). Experimental. */
	documentListeners = /* @__PURE__ */ new Map();
	docNode = null;
	emailRe = /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/;
	urlRe = /^[a-zA-Z][a-zA-Z0-9+.-]*:\S*$/;
	/** The attribute :user-invalid matches (internal/layout). */
	userInvalidAttr = "tern-user-invalid";
	textTypes = /* @__PURE__ */ new Set([
		"",
		"text",
		"search",
		"email",
		"password",
		"tel",
		"url",
		"number"
	]);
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
	/**
	* The web's Blob: bytes in memory, or a file the user picked, on disk.
	* Experimental.
	*/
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
	/** The web's File: a Blob with a name. Experimental. */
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
	/** The web's FileReader. Experimental. */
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
})), 
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/constants.js
HYDRATION_ERROR, UNINITIALIZED, NAMESPACE_SVG, NAMESPACE_MATHML;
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/shared/utils.js
/** @param {Function} fn */
function run$1(fn) {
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
var is_array, index_of, includes, array_from, define_property, get_descriptor, get_descriptors, object_prototype, array_prototype, get_prototype_of, is_extensible, has_own_property, noop, init_utils$2 = __esmMin((() => {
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
	is_extensible = Object.isExtensible;
	has_own_property = Object.prototype.hasOwnProperty;
	noop = () => {};
})), 
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/constants.js
MANAGED_EFFECT, DIRTY, MAYBE_DIRTY, INERT, DESTROYED, REACTION_RAN, DESTROYING, EFFECT_TRANSPARENT, EAGER_EFFECT, EFFECT_PRESERVED, EFFECT_OFFSCREEN, EFFECT_POST_COMMIT, REACTION_IS_UPDATING, ASYNC, ERROR_VALUE, HAS_ABORT_CONTROLLER, ASSIGNED, STATE_SYMBOL, COMPONENT_SYMBOL, LEGACY_PROPS, ATTRIBUTES_CACHE, CLASS_CACHE, STYLE_CACHE, TEXT_CACHE, FORM_RESET_HANDLER, STALE_REACTION, IS_XHTML, CUSTOM_RENDERER_NODE_TYPE_MAP;
var init_constants = __esmMin((() => {
	/**
	* An effect that does not destroy its child effects when it reruns.
	* Runs as part of render effects, i.e. not eagerly as part of tree traversal or effect flushing.
	*/
	MANAGED_EFFECT = 1 << 24;
	DIRTY = 2048;
	MAYBE_DIRTY = 4096;
	/** Prevents updates during an outro. Set on the paused root and its affected descendants. */
	INERT = 8192;
	DESTROYED = 16384;
	/** Set once a reaction has run for the first time */
	REACTION_RAN = 32768;
	/** Effect is in the process of getting destroyed. Can be observed in child teardown functions */
	DESTROYING = 1 << 25;
	/**
	* 'Transparent' effects do not create a transition boundary.
	* This is on a block effect 99% of the time but may also be on a branch effect if its parent block effect was pruned
	*/
	EFFECT_TRANSPARENT = 65536;
	EAGER_EFFECT = 1 << 17;
	EFFECT_PRESERVED = 1 << 19;
	/**
	* A branch created offscreen or kept there after an outro. Only batches that
	* select it can update it. Unlike a newly created branch, a retained branch
	* can also be `PAUSED` while it waits to play its intros.
	*/
	EFFECT_OFFSCREEN = 1 << 28;
	/**
	* A render effect that must run after block commit callbacks, including in synchronous mode.
	* @deprecated Remove in Svelte 6 when async mode is unconditional.
	*/
	EFFECT_POST_COMMIT = 1 << 20;
	REACTION_IS_UPDATING = 1 << 21;
	ASYNC = 1 << 22;
	ERROR_VALUE = 1 << 23;
	/** A run of the reaction asked for an abort signal (see `getAbortSignal`) */
	HAS_ABORT_CONTROLLER = 1 << 27;
	/** The global state of the derived is a value that was assigned to it, rather than a run of it */
	ASSIGNED = 1 << 26;
	STATE_SYMBOL = Symbol("$state");
	/** Marks component export objects, so that `proxy(...)` leaves them untouched */
	COMPONENT_SYMBOL = Symbol("component");
	LEGACY_PROPS = Symbol("legacy props");
	ATTRIBUTES_CACHE = Symbol("attributes");
	CLASS_CACHE = Symbol("class");
	STYLE_CACHE = Symbol("style");
	TEXT_CACHE = Symbol("text");
	FORM_RESET_HANDLER = Symbol("form reset");
	/** allow users to ignore aborted signal errors if `reason.name === 'StaleReactionError` */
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
* @param {void} values
*/
function derived_inert(values) {
	console.warn(`https://svelte.dev/e/derived_inert`);
}
/**
* Hydration failed because the initial UI does not match what was rendered on the server
* @param {void | { "location": string }} values
*/
function hydration_mismatch(values) {
	console.warn(`https://svelte.dev/e/hydration_mismatch`);
}
/**
* A `<svelte:boundary>` `reset` function only resets the boundary the first time it is called
* @param {void} values
*/
function svelte_boundary_reset_noop(values) {
	console.warn(`https://svelte.dev/e/svelte_boundary_reset_noop`);
}
var init_warnings = __esmMin((() => {
	init_esm_env();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/hydration.js
/** @param {boolean} value */
function set_hydrating(value) {
	hydrating = value;
}
/** @param {boolean} value */
function set_hydrating_data(value) {
	hydrating_data = value;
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
function next$1(count = 1) {
	if (hydrating) {
		var i = count;
		var node = hydrate_node;
		while (i--) node = /** @type {TemplateNode} */ (/* @__PURE__ */ get_next_sibling(node));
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
		var next = /** @type {TemplateNode} */ (/* @__PURE__ */ get_next_sibling(node));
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
var hydrating, hydrating_data, hydrate_node;
var init_hydration = __esmMin((() => {
	init_constants();
	init_constants$1();
	init_warnings();
	init_operations();
	/**
	* Use this variable to guard everything related to hydration code so it can be treeshaken out
	* if the user doesn't use the `hydrate` method and these code paths are therefore not needed.
	*/
	hydrating = false;
	hydrating_data = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/equality.js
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/shared/errors.js
var init_errors$1 = __esmMin((() => {}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/errors.js
/**
* `%operation%` is not supported when rendering with a custom renderer
* @param {{ "operation": string }} values
* @returns {never}
*/
function custom_renderer_unsupported_operation(values) {
	throw new Error(`https://svelte.dev/e/custom_renderer_unsupported_operation`);
}
/**
* Keyed each block has duplicate key at indexes %a% and %b%
* @param {{ "a": string; "b": string; "value"?: string }} values
* @returns {never}
*/
function each_key_duplicate(values) {
	throw new Error(`https://svelte.dev/e/each_key_duplicate`);
}
/**
* `%rune%` cannot be used inside an effect cleanup function
* @param {{ "rune": string }} values
* @returns {never}
*/
function effect_in_teardown(values) {
	throw new Error(`https://svelte.dev/e/effect_in_teardown`);
}
/**
* Effect cannot be created inside a `$derived` value that was not itself created inside an effect
* @param {void} values
* @returns {never}
*/
function effect_in_unowned_derived(values) {
	throw new Error(`https://svelte.dev/e/effect_in_unowned_derived`);
}
/**
* `%rune%` can only be used inside an effect (e.g. during component initialisation)
* @param {{ "rune": string }} values
* @returns {never}
*/
function effect_orphan(values) {
	throw new Error(`https://svelte.dev/e/effect_orphan`);
}
/**
* Maximum update depth exceeded. This typically indicates that an effect reads and writes the same piece of state
* @param {void} values
* @returns {never}
*/
function effect_update_depth_exceeded(values) {
	throw new Error(`https://svelte.dev/e/effect_update_depth_exceeded`);
}
/**
* Svelte's DOM operations have not been initialized. This can happen if a bundler incorrectly removes side-effect-only imports. Check the `sideEffects` setting in your package.json
* @param {void} values
* @returns {never}
*/
function invalid_bundler_config(values) {
	throw new Error(`https://svelte.dev/e/invalid_bundler_config`);
}
/**
* Cannot do `bind:%key%={undefined}` when `%key%` has a fallback value
* @param {{ "key": string }} values
* @returns {never}
*/
function props_invalid_value(values) {
	throw new Error(`https://svelte.dev/e/props_invalid_value`);
}
/**
* Cannot render content belonging to %guest% inside %host%. A custom renderer must define `embed` or `host` to be combined with another renderer
* @param {{ "guest": string; "host": string }} values
* @returns {never}
*/
function renderer_cannot_cross(values) {
	throw new Error(`https://svelte.dev/e/renderer_cannot_cross`);
}
/**
* A snippet created in a component that was compiled without `experimental.customRenderer` cannot be rendered by a custom renderer
* @param {void} values
* @returns {never}
*/
function snippet_renderer_mismatch(values) {
	throw new Error(`https://svelte.dev/e/snippet_renderer_mismatch`);
}
/**
* Property descriptors defined on `$state` objects must contain `value` and always be `enumerable`, `configurable` and `writable`.
* @param {void} values
* @returns {never}
*/
function state_descriptors_fixed(values) {
	throw new Error(`https://svelte.dev/e/state_descriptors_fixed`);
}
/**
* Cannot set prototype of `$state` object
* @param {void} values
* @returns {never}
*/
function state_prototype_fixed(values) {
	throw new Error(`https://svelte.dev/e/state_prototype_fixed`);
}
/**
* Updating state inside `$derived(...)`, `$inspect(...)` or a template expression is forbidden. If the value should not be reactive, declare it without `$state`
* @param {void} values
* @returns {never}
*/
function state_unsafe_mutation(values) {
	throw new Error(`https://svelte.dev/e/state_unsafe_mutation`);
}
/**
* A `<svelte:boundary>` `reset` function cannot be called while an error is still being handled
* @param {void} values
* @returns {never}
*/
function svelte_boundary_reset_onerror(values) {
	throw new Error(`https://svelte.dev/e/svelte_boundary_reset_onerror`);
}
var init_errors = __esmMin((() => {
	init_esm_env();
	init_errors$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/task.js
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
	/** @type {Array<() => void>} */
	micro_tasks = [];
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/status.js
/**
* @param {Signal} signal
* @param {number} status `DIRTY`, `MAYBE_DIRTY`, or `0` (clean)
*/
function set_signal_status(signal, status) {
	signal.f = signal.f & STATUS_MASK | status;
}
/**
* Set a derived's status to clean or MAYBE_DIRTY based on its connection state.
* @param {Derived} derived
*/
function update_derived_status(derived) {
	if ((derived.f & 512) !== 0 || derived.edges === null) set_signal_status(derived, 0);
	else set_signal_status(derived, MAYBE_DIRTY);
}
var STATUS_MASK;
var init_status = __esmMin((() => {
	init_constants();
	STATUS_MASK = ~(DIRTY | MAYBE_DIRTY);
}));
var init_dev = __esmMin((() => {
	init_utils$2();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/context.js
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
		r /** @type {Effect} */: active_effect,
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
	var context = /** @type {ComponentContext} */ (component_context);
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
	/** @type {ComponentContext | null} */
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
	/**
	* @type {Renderer<any> | null}
	*/
	current_renderer = null;
	/** How many `push_renderer` calls haven't been matched by a `pop_renderer` yet */
	depth = 0;
	/** @type {number[]} Depths of pushes that suspended hydration, including nested hydrate calls */
	suspended_hydration_at = [];
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/async.js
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
	init_hydration();
	init_runtime();
	init_batch();
	init_deriveds();
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/debug.js
var init_debug = __esmMin((() => {
	init_constants();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/deriveds.js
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
		mv: 0,
		rv: 0,
		v /** @type {V} */: UNINITIALIZED,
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
		for (var i = 0; i < effects.length; i += 1) destroy_effect(
			effects[i]
			/** @type {Effect} */
		);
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
	var derived = /** @type {Derived} */ (signal);
	if (!is_dirty(derived)) return;
	var records = view_batch?.records;
	var record = records?.get(derived);
	var owner = record === void 0 ? null : get_live_effect(derived);
	if (record !== void 0 && is_current(record.deps, record.dv, owner)) {
		if (is_destroyed(owner)) return;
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
	return derived;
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
var init_deriveds = __esmMin((() => {
	init_esm_env();
	init_constants();
	init_runtime();
	init_errors();
	init_warnings();
	init_effects();
	init_sources();
	init_flags();
	init_context();
	init_constants$1();
	init_batch();
	init_async$1();
	init_utils$2();
	init_status();
	init_debug();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/batch.js
/** @param {TeardownContext | null} context */
function set_teardown_context(context) {
	teardown_context = context;
}
/** @param {Map<Value, BatchValue>} [values] */
function push_teardown_context(values) {
	var context = teardown_context = {
		reverted_values: new Map(teardown_context?.reverted_values),
		derived_cache: null,
		parent: teardown_context
	};
	for (const [source, value] of values ?? []) context.reverted_values.set(source, value);
	return context;
}
/**
* A write in a teardown remains visible after returning to an enclosing teardown view,
* and the deriveds that teardowns evaluated may depend on it
* @param {Value} source
* @param {Source} [invalidate] A dependent source to invalidate only in views changed by this write
*/
function teardown_write(source, invalidate) {
	for (var context = teardown_context; context !== null; context = context.parent) {
		var values = context.reverted_values;
		if (invalidate !== void 0) {
			var previous = values.get(source);
			if (previous === void 0 || previous.v === batch_value(source)) continue;
			values.set(invalidate, {
				v: invalidate.v,
				wv: increment_write_version(),
				e: false,
				assigned: false
			});
		}
		values.delete(source);
		context.derived_cache?.clear();
	}
}
/**
* The value of a source in the active batch (which inside a fork differs from `source.v`)
* @template T
* @param {Value<T>} source
* @returns {T}
*/
function batch_value(source) {
	return (batch_values?.get(source) ?? source).v;
}
/** Issue a unique stamp for a reaction or dependency walk (see `Derived#mv`). */
function next_mark_version() {
	return ++mark_version;
}
/**
* If `effect` is a nested `ROOT_EFFECT` that was marked for one or more active traversal
* passes, append it to each matching pass's root list so it still gets traversed after
* being detached from its parent.
* @param {Effect} effect
*/
function enqueue_detached_root(effect) {
	for (let i = active_version_stack.length - 1; i >= 0; i--) if (effect.wv >= active_version_stack[i]) active_roots_stack[i].push(effect);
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
* During guarded runtime phases, the callback runs without draining pending work.
* @template [T=void]
* @param {(() => T) | undefined} [fn]
* @returns {T}
*/
function flushSync(fn) {
	return flush_sync(fn);
}
/**
* @template [T=void]
* @param {(() => T) | undefined} [fn]
* @returns {T}
*/
function flush_sync(fn) {
	var was_flushing_sync = is_flushing_sync;
	var previous_view_batch = view_batch !== current_batch ? view_batch : null;
	is_flushing_sync = true;
	try {
		var result;
		if (fn) {
			flush_sync();
			result = fn();
		}
		while (true) {
			flush_tasks();
			if (current_batch === null) return result /** @type {T} */;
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
		update_derived_status(
			source
			/** @type {Derived} */
		);
	}
}
function eager_flush() {
	flushSync(() => {
		const updates = eager_updates;
		eager_updates = /* @__PURE__ */ new Map();
		for (const [effect, origin] of updates) {
			const version = /** @type {Source<number>} */ (version_map.get(effect));
			if ((effect.f & 16384) !== 0) continue;
			if ((effect.f & 10240) === 0) {
				if ((effect.f & 4096) === 0) set_signal_status(effect, MAYBE_DIRTY);
				if (is_dirty(effect) === false) continue;
			}
			increment(version);
		}
	});
}
/**
* Run `fn` with the real world (i.e. the latest values) as the active view, regardless of which batch is active
* @template T
* @param {() => T} fn
*/
function in_real_world(fn) {
	var previous_view_batch = view_batch;
	view_batch = null;
	try {
		return fn();
	} finally {
		view_batch = previous_view_batch;
	}
}
/**
* Mark all the effects inside a skipped branch clean, so that they can be correctly
* rescheduled later (if the branch survives, its effects are re-validated, see `unskip_effect`)
* @param {Effect} effect
* @param {number} min_version skip branches whose traversal stamp is below this (`0` to reset unconditionally)
*/
function reset_branch(effect, min_version) {
	if (min_version !== 0 && (effect.f & 32) !== 0 && effect.wv < min_version) return;
	set_signal_status(effect, 0);
	var e = effect.first;
	while (e !== null) {
		reset_branch(e, min_version);
		e = e.next;
	}
}
var first_batch, last_batch, current_batch, processing_batch, teardown_context, batch_values, view_cache, view_batch, last_scheduled_effect, is_flushing_sync, collected_effects, legacy_updates, flush_count, mark_version, uid, last_processed, traversal_version, active_roots_stack, active_version_stack, Batch, before_effects, is_flushing_effects, captured_writes, eager_block_effects, eager_block_writes, eager_updates, speculating, eager_fallback, version_map, is_eager;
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
	init_deriveds();
	init_context();
	init_async$1();
	/** @type {Batch | null} */
	first_batch = null;
	/** @type {Batch | null} */
	last_batch = null;
	/** @type {Batch | null} */
	current_batch = null;
	/**
	* The batch currently being processed (see `#process`)
	* @type {Batch | null}
	*/
	processing_batch = null;
	/**
	* @typedef {Object} TeardownContext
	* @property {Map<Value, BatchValue>} reverted_values What teardowns see instead of the values sources hold: the values
	* from before the writes that caused the teardowns (the `previous` of the batch being processed, see `flush`). For
	* block effects that re-run right away because of a user effect's writes, also the writes of the effects that ran
	* before it in the same commit, which apply (see `flush_queued_effects`)
	* @property {Map<Derived, BatchValue> | null} derived_cache The values of deriveds in this view (see `runtime.js#teardown_view`),
	* until it changes
	* @property {TeardownContext | null} parent The context to restore after a nested flush or eager block
	*/
	/**
	* Effect teardowns revert the writes that caused them (see `runtime.js#teardown_view`).
	* (A teardown outside of a flush reverts nothing, but gets a context to cache its deriveds in, for as long as it
	* runs — see `execute_effect_teardown`)
	* @type {TeardownContext | null}
	*/
	teardown_context = null;
	/**
	* When time travelling (i.e. working in one batch, while other batches
	* still have ongoing work), we ignore the real values of affected
	* signals in favour of their values within the batch — along with their
	* versions: the batch's writes, and the values from before the writes of
	* other batches, which its view of the world undoes (see `activate`).
	* `null` means that the real world (i.e. the latest values) applies.
	* Doesn't contain computed deriveds, these are in {@link view_cache}.
	* @type {Map<Value, BatchValue> | null}
	*/
	batch_values = null;
	/**
	* The values of deriveds in the active view of the world, for as long as it is active (see `get_view`):
	* a record of a run (in which case `e` tells whether its value is an error), the derived itself if its
	* global state applies, or the write to it that holds (an assignment). Exists whenever `batch_values` does
	* @type {Map<Derived, Derived | DerivedRecord | BatchValue> | null}
	*/
	view_cache = null;
	/**
	* The batch whose view of the world is active (see `activate`). Block and async
	* effects that run while it is processed, and deriveds evaluated with values
	* that are not the latest, are recorded in this batch
	* @type {Batch | null}
	*/
	view_batch = null;
	/** @type {Effect | null} */
	last_scheduled_effect = null;
	is_flushing_sync = false;
	/**
	* During traversal, this is an array. Newly created effects are (if not immediately
	* executed) pushed to this array, rather than going through the scheduling
	* rigamarole that would cause another turn of the flush loop.
	* @type {Effect[] | null}
	*/
	collected_effects = null;
	/**
	* An array of effects that are marked during traversal as a result of a `set`
	* (not `internal_set`) call. These will be added to the next batch and
	* trigger another `batch.process()`
	* @type {Effect[] | null}
	* @deprecated when we get rid of legacy mode and stores, we can get rid of this
	*/
	legacy_updates = null;
	flush_count = 0;
	mark_version = 0;
	uid = 1;
	/** @type {number | null} */
	last_processed = null;
	/**
	* Monotonically increasing stamp for each `#resolve`/`#traverse` pass. Stored in `effect.wv`
	* on `BRANCH_EFFECT` and `ROOT_EFFECT` nodes instead of mutating status flags, so skipped, detached,
	* inert, or erroring branches can never leak stale markers to subsequent passes.
	*/
	traversal_version = 0;
	/**
	* Stacks of active `#traverse` passes (`active_version_stack` is strictly increasing),
	* so a nested `ROOT_EFFECT` detached mid-traversal — including during a re-entrant
	* `flushSync` — is enqueued onto every enclosing pass that still has pending work in it.
	*
	* TODO once non-async mode is removed and `flushSync` is a no-op during traversal,
	* re-entrant `#traverse` can't happen: replace both stacks and the loop in
	* `enqueue_detached_root` with a single `active_roots` variable and
	* `if (active_roots !== null && effect.wv === traversal_version) active_roots.push(effect)`.
	* @type {Effect[][]}
	*/
	active_roots_stack = [];
	/** @type {number[]} */
	active_version_stack = [];
	Batch = class Batch {
		id = uid++;
		/** True as soon as `#process` was called */
		started = false;
		linked = true;
		/** @type {Batch | null} */
		prev = null;
		/** @type {Batch | null} */
		next = null;
		/** @type {Map<Effect, ReturnType<typeof deferred<any>>> | null} */
		async_deriveds = null;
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
		* @type {Map<(batch: Batch) => void, Map<Value, BatchValue> | null> | null}
		*/
		#commit_callbacks = null;
		/**
		* If a fork is discarded, we need to destroy any effects that are no longer needed
		* (see `#commit_callbacks`)
		* @type {Map<(batch: Batch) => void, Map<Value, BatchValue> | null> | null}
		*/
		#discard_callbacks = null;
		/**
		* Async effects that are currently in flight
		* @type {Map<Effect, number> | null}
		*/
		#pending = null;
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
		* @type {Map<Effect, number> | null}
		*/
		#unprocessed = null;
		/**
		* Effects that were scheduled in this batch but not yet 'resolved' into the
		* root effects that need to be flushed. Resolving — the upwards traversal that
		* stamps ancestor branches/roots with the pass's `traversal_version` (see `#resolve`) —
		* is deferred until the batch is processed.
		* May contain duplicates — deduplication happens during resolving
		* @type {Effect[]}
		*/
		#scheduled = [];
		/**
		* Branches that still exist, but will be destroyed when this batch
		* is committed — we skip over these during `#process`
		* @type {Set<Effect> | null}
		*/
		#skipped_branches = null;
		/**
		* Branches that this batch selected (see `unskip_effect`). A branch that is offscreen until
		* it is committed (see `EFFECT_OFFSCREEN`) only exists in the views of the batches that selected it
		* @type {Set<Effect> | null}
		*/
		#unskipped_branches = null;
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
		* @type {Set<Batch> | null}
		*/
		merge_requests = null;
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
		* Whether `effect` is a branch that this batch skips, that only exists offscreen for other batches,
		* or that a batch whose writes are part of this batch's view skips (unless this batch selected it)
		* @param {Effect} effect
		*/
		#skips(effect) {
			if (this.#skipped_branches?.has(effect)) return true;
			if (this.#unskipped_branches?.has(effect)) return false;
			if ((effect.f & 268435456) !== 0) return true;
			for (var i = this.folded.length - 1; i >= 0; i--) {
				var batch = this.folded[i];
				if (batch.#skipped_branches?.has(effect)) return true;
				if (batch.#unskipped_branches?.has(effect)) return false;
			}
			return false;
		}
		/**
		* Whether `effect` is inside a branch that this batch skips, i.e. doesn't exist in its view of the world
		* @param {Effect} effect
		*/
		is_skipped(effect) {
			for (var e = /** @type {Effect | null} */ (effect); e !== null; e = e.parent) if (this.#skips(e)) return true;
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
			(this.#skipped_branches ??= /* @__PURE__ */ new Set()).add(effect);
			this.#unskipped_branches?.delete(effect);
		}
		/**
		* @param {Effect} effect
		*/
		unskip_effect(effect) {
			if (this.#skipped_branches?.delete(effect) || !this.#unskipped_branches?.has(effect) && (effect.f & 268435456) !== 0) this.revalidate_branch(effect);
			(this.#unskipped_branches ??= /* @__PURE__ */ new Set()).add(effect);
		}
		/**
		* Sync mode only (remove once non-async mode is removed)
		*/
		get has_skipped_branches() {
			return this.#skipped_branches !== null && this.#skipped_branches.size > 0;
		}
		/**
		* Like `unskip_effect`, for a branch that was just created offscreen while this batch is processed.
		* Its effects ran in this batch's view of the world when they were created, so there's nothing to re-validate
		* TODO can we skip revalidation in `unskip_effect` in more cases, by detecting whether things changed
		* inside a branch while it was skipped?
		* @param {Effect} effect
		*/
		unskip_new_effect(effect) {
			(this.#unskipped_branches ??= /* @__PURE__ */ new Set()).add(effect);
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
		* that need to be traversed, stamping the path to each effect with `version`
		* (in `wv` on ancestor branches/roots) so that the traversal can find them.
		* Because stamps are scoped to a single traversal pass, skipped, detached,
		* inert, or erroring branches can never leak markers to later passes.
		* @param {number} version
		* @returns {Effect[]}
		*/
		#resolve(version) {
			/** @type {Effect[]} */
			var roots = [];
			for (const effect of this.#scheduled) {
				if ((effect.f & 24576) !== 0 || (effect.f & 6144) === 0) continue;
				var e = effect;
				var covered = false;
				while (e.parent !== null) {
					e = e.parent;
					if ((e.f & 96) !== 0) {
						if (e.wv === version) {
							covered = true;
							break;
						}
						e.wv = version;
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
			if (this.#pending !== null && this.#decremented.length > 0) {
				for (const effect of this.#decremented) {
					var count = this.#pending.get(effect) ?? 0;
					if (count <= 1) this.#pending.delete(effect);
					else this.#pending.set(effect, count - 1);
				}
				this.#decremented.length = 0;
			}
			teardown_context?.derived_cache?.clear();
			this.started = true;
			last_processed = this.id;
			if (this.#unprocessed !== null) {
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
			traversal_version + 1;
			while (this.#scheduled.length > 0) {
				if (flush_count++ > 1e3) {
					this.#unlink();
					infinite_loop_guard();
				}
				var version = ++traversal_version;
				var roots = this.#resolve(version);
				active_roots_stack.push(roots);
				active_version_stack.push(version);
				try {
					for (let i = 0; i < roots.length; i++) {
						var root = roots[i];
						if ((root.f & 16384) !== 0) continue;
						this.#traverse(root, effects, render_effects, version);
					}
				} catch (e) {
					const is_deferred = this.#is_deferred();
					if (is_deferred) {
						this.#defer_effects(render_effects);
						this.#defer_effects(effects);
						this.#defer_effects(this.#scheduled);
						this.#defer_effects(updates);
					} else {
						for (const effect of this.#scheduled) set_signal_status(effect, 0);
						for (const effect of updates) set_signal_status(effect, 0);
					}
					this.#scheduled = [];
					for (const root of roots) reset_branch(root, 0);
					if (!is_deferred) this.discard();
					throw e;
				} finally {
					active_roots_stack.pop();
					active_version_stack.pop();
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
				for (const e of updates) if ((e.f & 6144) !== 0) batch.schedule(e, MAYBE_DIRTY);
			}
			collected_effects = null;
			legacy_updates = null;
			if (this.merge_requests !== null && this.merge_requests.size > 0) {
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
			var next_batch = /** @type {Batch | null} */ /** @type {unknown} */ (current_batch);
			if (!this.#pending?.size && (this.#scheduled.length === 0 || next_batch !== null)) this.#unlink();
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
		* @param {number} version
		*/
		#traverse(root, effects, render_effects, version) {
			root.wv = version - 1;
			var effect = root.first;
			while (effect !== null) {
				var flags = effect.f;
				var is_branch = (flags & 96) !== 0;
				if (!(is_branch && effect.wv < version || (flags & 139264) !== 0 || this.#skips(effect)) && effect.fn !== null) {
					if (is_branch) {
						if ((flags & 64) !== 0) effect.wv = version - 1;
					} else if ((flags & 4) !== 0) effects.push(effect);
					else if ((flags & 1048576) !== 0) render_effects.push(effect);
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
			if (batch.merge_requests !== null) {
				for (const target of batch.merge_requests) (this.merge_requests ??= /* @__PURE__ */ new Set()).add(target);
				batch.merge_requests.clear();
			}
			for (const [source, entry] of batch.current) {
				if (!this.previous.has(source)) {
					const previous = batch.previous.get(source);
					if (previous) this.previous.set(source, previous);
				}
				this.current.set(source, entry);
			}
			for (const [reaction, record] of batch.records ?? []) if ((reaction.f & 16) === 0) {
				var replaced = this.records?.get(reaction);
				(this.records ??= /* @__PURE__ */ new Map()).set(reaction, record);
				batch.records?.delete(reaction);
				abort_record(reaction, replaced);
			}
			if (batch.#decremented.length > 0) {
				for (const effect of batch.#decremented) this.#decremented.push(effect);
				batch.#decremented.length = 0;
			}
			if (batch.#unprocessed !== null) {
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
			if (status === 2048 || this.#unprocessed?.get(effect) !== 2048) (this.#unprocessed ??= /* @__PURE__ */ new Map()).set(effect, status);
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
					set_signal_status(effect, 0);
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
				teardown_context?.derived_cache?.clear();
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
			view_cache?.delete(
				source
				/** @type {Derived} */
			);
			if (!this.is_fork && later !== null) later.previous.set(source, entry);
			if (!this.is_fork && !same && later === null) apply(source, entry);
			if (!same) {
				mark_version++;
				this.mark(source, DIRTY, updated_during_traversal);
			}
		}
		deactivate() {
			current_batch = processing_batch = view_batch = null;
		}
		flush() {
			var context = push_teardown_context(this.previous);
			try {
				this.#process();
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
			(this.#commit_callbacks ??= /* @__PURE__ */ new Map()).set(fn, eager_block_writes?.size ? eager_block_writes : null);
		}
		/** @param {(batch: Batch) => void} fn */
		ondiscard(fn) {
			(this.#discard_callbacks ??= /* @__PURE__ */ new Map()).set(fn, eager_block_writes?.size ? eager_block_writes : null);
		}
		/**
		* Runs the commit/discard callbacks.
		* A callback that was added while block effects re-ran eagerly detaches the branches that such a run
		* deselected (see `flush_queued_effects`). The teardowns it causes see the writes that applied in the
		* run's view, like they would have during the run: of the values that the current teardown context
		* reverts, the writes of the effects that ran before the one whose writes caused the run are restored.
		* Callbacks run untracked, because a batch can commit while an effect runs (e.g. one that calls `flushSync`)
		* @param {Map<(batch: Batch) => void, Map<Value, BatchValue> | null> | null} callbacks
		*/
		#run_callbacks(callbacks) {
			if (callbacks === null || callbacks.size === 0) return;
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
		}
		/**
		* Run in this batch's view without changing the caller's read context.
		* The current batch is left intact, just as with `ensure()` — writes and newly
		* created effects still need to be flushed after returning to the caller.
		* @template T
		* @param {() => T} fn
		* @returns {T}
		*/
		with_view(fn) {
			if (view_batch === this) return fn();
			return in_real_world(() => {
				this.activate();
				return fn();
			});
		}
		/**
		* The record of `reaction` in this batch's view of the world, i.e. that of this batch
		* or of the (earlier) batches whose changes it includes, if any
		* @param {Reaction} reaction
		* @returns {BatchRecord | undefined}
		*/
		get_record(reaction) {
			return this.records?.get(reaction);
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
			for (var i = 0; i < length; i++) {
				var reaction = reactions[i];
				var flags = reaction.f;
				if (!runes && reaction === active_effect) continue;
				var not_dirty = (flags & DIRTY) === 0;
				if (eager_effects_used && (flags & 131072) !== 0) {
					if (!this.is_fork) {
						if (not_dirty) set_signal_status(reaction, status);
						var eager = /** @type {Effect} */ (reaction);
						if (eager_updates.size === 0) queue_micro_task(eager_flush);
						eager_updates.set(eager, this);
					}
				} else if ((flags & 2) !== 0) {
					if (not_dirty) set_signal_status(reaction, status);
					var derived = /** @type {Derived} */ (reaction);
					view_cache?.delete(derived);
					if (derived.mv !== mark_version) {
						derived.mv = mark_version;
						this.mark(derived, MAYBE_DIRTY, updated_during_traversal);
					}
				} else if (not_dirty) {
					var effect = /** @type {Effect} */ (reaction);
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
		* Schedule `effect` to be (re-)validated when this batch is processed.
		* @param {Effect} effect
		* @param {number} status DIRTY or MAYBE_DIRTY
		*/
		schedule(effect, status) {
			last_scheduled_effect = effect;
			if (processing_batch === this || !this.started && !this.is_fork && effect === active_reaction) {
				this.#add(effect, status);
				return;
			}
			if (!this.started && !this.is_fork && this.prev === null && this.next === null && view_batch === null) {
				this.#add(effect, status);
				return;
			}
			if ((effect.f & 2097152) === 0) status = MAYBE_DIRTY;
			this.#add_dirty_effect(effect, status);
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
					if (commit && true) promote_record(reaction, record);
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
	/**
	* Called each time a batch has updated the content, before its user effects run, if set. Custom renderers
	* use this to keep the content of crossings that share a container in the order of their host nodes
	* (see `custom-renderer/containers.js`), so that effects never see them in a stale order
	* @type {(() => void) | null}
	*/
	before_effects = null;
	is_flushing_effects = false;
	/**
	* Sources captured since the last effect in `flush_queued_effects` finished, including
	* writes by its eager block reruns. Nested flushes use their own collector.
	* @type {Set<Value> | null}
	*/
	captured_writes = null;
	/** @type {Set<Effect> | null} */
	eager_block_effects = null;
	/**
	* While block effects re-run eagerly (see `flush_queued_effects`), the writes of the effects that ran before the one
	* whose writes caused the re-runs, which apply in their view (possibly none). `null` otherwise. The branches that
	* these runs select/unskip are only appended (and those they skip detached) when the batch with the writes commits
	* (see `should_defer_append`), and the teardowns that this causes see these writes, too (see `#run_callbacks`)
	* @type {Map<Value, BatchValue> | null}
	*/
	eager_block_writes = null;
	/** @type {Map<Effect, Batch>} */
	eager_updates = /* @__PURE__ */ new Map();
	speculating = false;
	/** @type {Reaction | null} The reader retrying an eager expression in its own view. */
	eager_fallback = null;
	/** @type {WeakMap<Reaction, Source<number>>} */
	version_map = /* @__PURE__ */ new WeakMap();
	/**
	* Whether we are currently evaluating a `$state.eager(...)` expression
	*/
	is_eager = false;
}));
var init_tracing = __esmMin((() => {
	init_constants();
	init_effects();
	init_batch();
	init_deriveds();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/sources.js
/**
* @template V
* @param {V} v
* @param {Error | null} [stack]
* @returns {Source<V>}
*/
function source$1(v, stack) {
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
	const s = source$1(v, stack);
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
	const s = source$1(initial_value);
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
	if (active_reaction === null) return;
	var flags = eager_fallback && active_reaction === eager_fallback ? EAGER_EFFECT : active_reaction.f;
	if (((flags & 131072) !== 0 || !untracking && (flags & 4194322) !== 0) && is_runes() && (current_sources === null || !current_sources.has(source))) state_unsafe_mutation();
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
		if ((source.f & 67110914) === 2050) execute_derived(
			source
			/** @type {Derived} */
		);
		batch.capture(source, value, same, false, updated_during_traversal);
		if (is_runes() && active_effect !== null && (active_effect.f & 6240) === 0) record_write(source);
	} else if (is_destroying_effect) teardown_write(source);
	return value;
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
* Silently (without using `get`) increment a source
* @param {Source<number>} source
*/
function increment(source) {
	set_number(source, source.v + 1);
}
/**
* Like `increment`, but without `check_mutation` — see `unchecked_set`
* @param {Source<number>} source
*/
function unchecked_increment(source) {
	unchecked_set(source, source.v + 1);
}
var init_sources = __esmMin((() => {
	init_esm_env();
	init_runtime();
	init_constants();
	init_errors();
	init_flags();
	init_tracing();
	init_context();
	init_batch();
	init_proxy();
	init_deriveds();
	init_status();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/proxy.js
/**
* What `get(source)` returns, without tracking it: a teardown sees the value from before the flush
* @template T
* @param {Source<T>} source
* @returns {T}
*/
function observed_value(source) {
	return ((is_destroying_effect && !is_eager && source.wv <= teardown_version ? teardown_context?.reverted_values.get(source) : void 0) ?? batch_values?.get(source) ?? source).v;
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
	var target = /** @type {any} */ (value);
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
	return new Proxy(target, {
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
			if (s === void 0) {
				var descriptor = get_descriptor(target, prop);
				if (descriptor === void 0) return true;
				s = initial_source(prop, descriptor);
				sources.set(prop, s);
			} else if (batch_value(s) === UNINITIALIZED) {
				if (is_destroying_effect) teardown_write(s, version);
				return true;
			}
			unchecked_set(s, UNINITIALIZED);
			unchecked_increment(version);
			return true;
		},
		get(target, prop, receiver) {
			if (prop === STATE_SYMBOL) return value;
			var s = sources.get(prop);
			if (s === void 0) {
				var exists = prop in target;
				var descriptor = exists ? get_descriptor(target, prop) : void 0;
				if (!exists || descriptor?.writable || !descriptor && active_reaction !== null) {
					s = with_parent(() => {
						return /* @__PURE__ */ state$1(descriptor ? proxy(target[prop]) : UNINITIALIZED, stack);
					});
					sources.set(prop, s);
				}
			}
			if (s !== void 0) {
				var v = get(s);
				if (v !== UNINITIALIZED) return v;
				return Reflect.get(prototype, prop, receiver);
			}
			return Reflect.get(target, prop, receiver);
		},
		getOwnPropertyDescriptor(target, prop) {
			this.has?.(target, prop);
			var descriptor = Reflect.getOwnPropertyDescriptor(target, prop);
			var s = sources.get(prop);
			if (s === void 0 && descriptor === void 0 && active_reaction !== null) {
				s = initial_source(prop, descriptor);
				sources.set(prop, s);
			}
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
				return get(s) !== UNINITIALIZED || prop in prototype;
			}
			return has;
		},
		set(target, prop, value, receiver) {
			check_mutation(version);
			var s = sources.get(prop);
			var descriptor = get_descriptor(target, prop);
			var has = s === void 0 ? descriptor !== void 0 : batch_value(s) !== UNINITIALIZED;
			if (!has && descriptor === void 0 && prop in target) {
				if (!(get_descriptor(prototype, prop) ?? get_descriptor(object_prototype, prop))?.writable || !is_extensible(target)) return true;
			}
			if (is_proxied_array && prop === "length") for (var i = value; i < batch_value(
				s
				/** @type {Source<number>} */
			); i += 1) {
				var other_s = sources.get(i + "");
				if (other_s === void 0 && i in target) {
					other_s = initial_source(i + "", get_descriptor(target, i));
					sources.set(i + "", other_s);
				}
				if (other_s !== void 0) unchecked_set(other_s, UNINITIALIZED);
			}
			if (s === void 0) {
				if (!has || descriptor?.writable) {
					s = initial_source(prop, descriptor);
					unchecked_set(s, proxy(value));
					sources.set(prop, s);
				}
			} else {
				var p = with_parent(() => proxy(value));
				unchecked_set(s, p);
			}
			if (descriptor?.set) descriptor.set.call(receiver, value);
			if (!has) {
				if (is_proxied_array && typeof prop === "string") {
					var ls = /** @type {Source<number>} */ (sources.get("length"));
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
			for (var [key, source] of sources) if (observed_value(source) !== UNINITIALIZED && !has_own_property.call(target, key)) own_keys.push(key);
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
	init_batch();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/equality.js
var init_equality = __esmMin((() => {
	init_proxy();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/operations.js
/**
* Creates a text node with the given content. To mark a position, use `create_anchor` instead,
* and to create an empty text node while hydrating, use `create_hydration_text`
* @param {string} value
* @returns {Text}
*/
function create_text(value) {
	if (current_renderer) return current_renderer.createText(value) /** @type {Text} */;
	return document.createTextNode(value);
}
/**
* Creates the text node of an `{expression}` that was empty during SSR, so there was no text
* node to hydrate. Only use this while hydrating: elsewhere, an empty text node is an anchor,
* which should be created with `create_anchor`
* @returns {Text}
*/
function create_hydration_text() {
	if (current_renderer) return current_renderer.createText("") /** @type {Text} */;
	return document.createTextNode("");
}
/**
* Creates a node that only marks a position. In the DOM this is an empty text node; with a
* custom renderer it's an empty comment, so that renderers can treat every comment as
* plumbing and every text node as content
* @returns {Text}
*/
function create_anchor() {
	if (current_renderer) return current_renderer.createComment("") /** @type {Text} */;
	return document.createTextNode("");
}
/**
* @template {Node} N
* @param {N} node
*/
/*@__NO_SIDE_EFFECTS__*/
function get_first_child(node) {
	if (current_renderer) return current_renderer.getFirstChild(node) /** @type {TemplateNode | null} */;
	return first_child_getter.call(node) /** @type {TemplateNode | null} */;
}
/**
* @template {Node} N
* @param {N} node
*/
/*@__NO_SIDE_EFFECTS__*/
function get_next_sibling(node) {
	if (current_renderer) return current_renderer.getNextSibling(node) /** @type {TemplateNode | null} */;
	return next_sibling_getter.call(node) /** @type {TemplateNode | null} */;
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
	if (child === null) child = /** @type {TemplateNode} */ (append_child(hydrate_node, create_hydration_text()));
	else if (is_text && node_type(child) !== 3) {
		var text = create_hydration_text();
		insert_before(child, text);
		set_hydrate_node(text);
		return text;
	}
	if (is_text) merge_text_nodes(
		child
		/** @type {Text} */
	);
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
		merge_text_nodes(
			hydrate_node
			/** @type {Text} */
		);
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
		next_sibling = /** @type {TemplateNode} */ (/* @__PURE__ */ get_next_sibling(next_sibling));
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
		merge_text_nodes(
			next_sibling
			/** @type {Text} */
		);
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
	return ((/** @type {Effect} */ active_effect.f) & REACTION_RAN) !== 0;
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
	if (namespace == null || namespace === "http://www.w3.org/1999/xhtml") return is ? document.createElement(tag, { is }) : document.createElement(tag) /** @type {T extends keyof HTMLElementTagNameMap ? HTMLElementTagNameMap[T] : Element} */;
	return is ? document.createElementNS(namespace, tag, { is }) : document.createElementNS(namespace, tag) /** @type {T extends keyof HTMLElementTagNameMap ? HTMLElementTagNameMap[T] : Element} */;
}
function create_fragment() {
	if (current_renderer) return current_renderer.createFragment() /** @type {DocumentFragment} */;
	return document.createDocumentFragment();
}
/**
* @param {string} data
* @returns
*/
function create_comment(data = "") {
	if (current_renderer) return current_renderer.createComment(data) /** @type {Comment} */;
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
	if (/** @type {string} */ text.nodeValue.length < 65536) return;
	let next = text.nextSibling;
	while (next !== null && node_type(next) === 3) {
		next.remove();
		/** @type {string} */ text.nodeValue += /** @type {string} */ (next.nodeValue);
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
	if (current_renderer) return current_renderer.getLastChild(node) /** @type {TemplateNode | null} */;
	return node.lastChild /** @type {TemplateNode | null} */;
}
/**
* @param {Node} node
* @returns {TemplateNode | null}
*/
function get_parent_node(node) {
	if (current_renderer) return current_renderer.getParent(node) /** @type {TemplateNode | null} */;
	return node.parentNode /** @type {TemplateNode | null} */;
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
	return parent.removeChild(child) /** @type {ChildNode} */;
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
	if (current_renderer) custom_renderer_unsupported_operation({ operation: "importNode" });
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
	init_runtime();
	init_flags();
	init_constants();
	init_batch();
	init_constants$1();
	init_state();
	init_errors();
	/** @type {() => Node | null} */
	first_child_getter = invalid_bundler_config;
	/** @type {() => Node | null} */
	next_sibling_getter = invalid_bundler_config;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/error-handling.js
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
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/effects.js
/**
* @param {'$effect' | '$effect.pre' | '$inspect'} rune
*/
function validate_effect(rune) {
	if (active_effect === null) {
		if (active_reaction === null) effect_orphan({ rune });
		effect_in_unowned_derived();
	}
	if (is_destroying_effect) effect_in_teardown({ rune });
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
			var derived = /** @type {Derived} */ (active_reaction);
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
	const effect = create_effect(0, null);
	set_signal_status(effect, 0);
	effect.teardown = fn;
	return effect;
}
/**
* Internal representation of `$effect(...)`
* @param {() => void | (() => void)} fn
*/
function user_effect(fn) {
	validate_effect("$effect");
	var flags = /** @type {Effect} */ active_effect.f;
	if (!active_reaction && (flags & 32) !== 0 && component_context !== null && !component_context.i) {
		var context = /** @type {ComponentContext} */ (component_context);
		(context.e ??= []).push(fn);
	} else return create_user_effect(fn);
}
/**
* @param {() => void | (() => void)} fn
*/
function create_user_effect(fn) {
	return create_effect(4, fn);
}
/**
* Internal representation of `$effect.pre(...)`
* @param {() => void | (() => void)} fn
* @returns {Effect}
*/
function user_pre_effect(fn) {
	validate_effect("$effect.pre");
	return create_effect(0, fn);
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
	return create_effect(flags, fn);
}
/**
* @param {(...expressions: any) => void | (() => void)} fn
* @param {Array<() => any>} sync
* @param {Array<() => Promise<any>>} async
* @param {Blocker[]} blockers
*/
function template_effect(fn, sync = [], async = [], blockers = []) {
	flatten$1(blockers, sync, async, (values) => {
		create_effect(0, () => {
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
* @param {number} flags
*/
function managed(fn, flags = 0) {
	return create_effect(MANAGED_EFFECT | flags, fn);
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
		effect.teardown = null;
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
* @param {Effect | null} after Only destroy children added after this effect
* @returns {void}
*/
function destroy_effect_children(signal, remove_dom = false, after = null) {
	var effect = after === null ? signal.first : after.next;
	if (after === null) signal.first = signal.last = null;
	while (effect !== null) {
		abort_all(effect);
		var next = effect.next;
		if ((effect.f & 64) !== 0) {
			if (after !== null) unlink_effect(effect);
			detach_root_effect(effect);
		} else destroy_effect(effect, remove_dom);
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
		if ((effect.f & 64) !== 0) {
			unlink_effect(effect);
			detach_root_effect(effect);
		} else if ((effect.f & 32) === 0) destroy_effect(effect);
		effect = next;
	}
}
/**
* Turns a child root effect into an independent root when the effect it was
* created in is destroyed or re-run. If the root was already marked for the
* active traversal pass, enqueue it so this pass still traverses it.
* @param {Effect} effect
*/
function detach_root_effect(effect) {
	effect.parent = effect.prev = effect.next = null;
	enqueue_detached_root(effect);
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
		if (remove_dom && effect.nodes !== null && effect.nodes.end !== null) {
			remove_effect_dom(
				effect.nodes.start /** @type {TemplateNode} */,
				effect.nodes.end
			);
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
		remove_node(
			node
			/** @type {ChildNode} */
		);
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
* The subtree is inert during the outro. If another batch needs it afterwards,
* it resumes updating offscreen without playing its intros.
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
						context.derived_cache?.clear();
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
		if ((child.f & 268435520) === 0) {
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
	if ((effect.f & 8448) === 0) return;
	var intro = (effect.f & EFFECT_OFFSCREEN) === 0;
	if (intro) effect.f &= -257;
	resume_children(effect, true, intro);
}
/**
* @param {Effect} effect
* @param {boolean} local
* @param {boolean} intro
*/
function resume_children(effect, local, intro) {
	effect.f &= ~INERT;
	if ((effect.f & 6144) !== 0) Batch.ensure().schedule(effect, MAYBE_DIRTY);
	var child = effect.first;
	while (child !== null) {
		var sibling = child.next;
		var transparent = (child.f & 65536) !== 0 || (child.f & 32) !== 0;
		if ((child.f & 268435776) === 0) resume_children(child, transparent ? local : false, intro);
		child = sibling;
	}
	var t = effect.nodes && effect.nodes.t;
	if (intro && t !== null) {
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
	init_operations();
	init_context();
	init_batch();
	init_async$1();
	init_status();
	init_state();
	init_flags();
	/**
	* Whether an eager effect (`$inspect`, `$state.eager`) was ever created. Until then no reaction
	* has the `EAGER_EFFECT` flag, so code that handles eager effects can be skipped. Since this is only
	* assigned in `eager_effect`, bundlers treat it as `false` when that isn't bundled, and remove
	* the eager-effect handling it guards from apps that use neither `$state.eager` nor `$inspect`.
	* It must be the first operand of those guards so that they can be folded away
	*/
	eager_effects_used = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/legacy.js
var captured_signals;
var init_legacy$2 = __esmMin((() => {
	init_sources();
	init_runtime();
	/**
	* @type {Set<Value> | null}
	* @deprecated
	*/
	captured_signals = null;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/misc.js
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
			if (!(evt.target instanceof HTMLFormElement)) return;
			const form = evt.target;
			Promise.resolve().then(function callback() {
				if (evt.eventPhase !== Event.NONE) {
					setTimeout(callback);
					return;
				}
				if (!evt.defaultPrevented) {
					var elements = /** @type {HTMLFormControlsCollection} */ (Reflect.get(HTMLFormElement.prototype, "elements", form));
					for (const e of elements)
 /** @type {any} */ e[FORM_RESET_HANDLER]?.();
				}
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/shared.js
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
	init_proxy();
	init_effects();
	init_runtime();
	init_constants();
	init_misc$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/runtime.js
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
/** @param {Value} source */
function record_write(source) {
	if (updating_reaction !== null) (untracked_writes ??= []).push(source);
}
/** The run's reads consist of a reused prefix of `reaction.deps` followed by `new_deps`. */
function get_skipped_deps() {
	return read_end - read_start - (new_deps === null ? 0 : new_deps.length);
}
/** @param {number} value */
function set_update_version(value) {
	update_version = value;
}
function invalidate_derived_checks() {
	if (checked_deps !== 0 || batch_values !== null) {
		derived_checks?.clear();
		derived_checks_version++;
		read_stamp = next_mark_version();
	}
}
/** End an outermost derived read (see `get`) */
function end_derived_checks() {
	checked_deps = 0;
	derived_checks = null;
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
	if ((signal.f & 2) !== 0) return get_view(
		signal
		/** @type {Derived} */
	).wv;
	return (batch_values.get(signal) ?? signal).wv;
}
/**
* Whether the values with the given versions are (still) what `deps` hold in the active view of the world.
* Dependencies are checked in order and deriveds are brought up to date along the way, so that we
* don't evaluate a derived that the reaction would no longer read (e.g. `a ? b : c` where `a` changed)
* @param {Value[] | null} deps
* @param {number[]} dv
* @param {Effect | null} [owner] the owner, if it was alive when the check began
*/
function is_current(deps, dv, owner = null) {
	if (deps !== null) {
		if (checked_deps !== 0 && batch_values !== null) {
			checked_deps += dv.length;
			if (checked_deps > 1e5) derived_checks ??= /* @__PURE__ */ new Map();
		}
		for (var i = 0; i < dv.length; i++) {
			var version = version_of(deps[i]);
			if (is_destroyed(owner)) return true;
			if (version !== dv[i]) return false;
		}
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
* @param {Effect | null} [owner] the owner, if it was alive when the check began
* @param {Set<Derived | DerivedRecord | BatchValue> | null} [unchanged] runs that this walk found unchanged,
* to avoid walking a derived that is reachable by more than one path (e.g. a diamond) once per path. Only valid
* within one top-level call: `wv` and the view are fixed, and the walk itself doesn't write anything
*/
function changed_since(deps, wv, owner = null, unchanged = null) {
	if (deps !== null) for (var i = 0; i < deps.length; i++) {
		if (is_destroyed(owner)) return false;
		var dep = deps[i];
		if ((dep.f & 2) === 0) {
			if (version_of(dep) > wv) return true;
			continue;
		}
		/** @type {Derived | DerivedRecord | BatchValue} */
		var run = /** @type {Derived} */ (dep);
		if (batch_values === null) update_derived(
			dep
			/** @type {Derived} */
		);
		else run = get_view(
			dep
			/** @type {Derived} */
		);
		if (is_destroyed(owner)) return false;
		if (run.wv > wv) {
			if (run === dep ? (dep.f & 67108864) !== 0 : !("dv" in run)) return true;
			if (unchanged === null) unchanged = /* @__PURE__ */ new Set();
			else if (unchanged.has(run)) continue;
			if (changed_since(
				/** @type {DerivedRecord} */
				run.deps,
				wv,
				owner,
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
* The effect owning a reaction, if it is still alive. Checks started after teardown must
* still reach `execute_derived`, which freezes the derived and warns about the stale read.
* @param {Reaction} reaction
* @returns {Effect | null}
*/
function get_live_effect(reaction) {
	var effect = (reaction.f & 2) !== 0 ? /** @type {Derived} */ reaction.parent /** @type {Effect} */ : reaction;
	return is_destroyed(effect) ? null : effect;
}
/** @param {Effect | null} effect */
function is_destroyed(effect) {
	return effect !== null && (effect.f & 16384) !== 0;
}
/**
* Determines whether a derived or effect is dirty.
* If it is MAYBE_DIRTY (or an assigned derived) and isn't, will set the status to 0.
* Deriveds are only checked like this in the real world — within the view of a batch,
* see {@link get_view}. Effects are checked against the run that applies (see `run_of`).
* @param {Reaction} reaction
* @returns {boolean}
*/
function is_dirty(reaction) {
	var flags = reaction.f;
	if ((flags & 6144) === 0) return false;
	if ((flags & 67110912) === 2048) return true;
	var owner = get_live_effect(reaction);
	if ((flags & 67108864) !== 0) {
		if (changed_since(reaction.deps, reaction.wv, owner)) return true;
	} else {
		var run = run_of(reaction);
		var deps = run.deps;
		var dv = run.dv;
		if (dv === null) return true;
		if (checked_deps !== 0 && (flags & 514) === 2 && batch_values === null) {
			var derived = /** @type {Derived} */ (reaction);
			var version = read_stamp;
			if (derived.mv === version) return false;
			if (!is_current(deps, dv, owner)) return true;
			if (version === read_stamp && !is_destroyed(owner)) derived.mv = version;
		} else if (!is_current(deps, dv, owner)) return true;
	}
	if (is_destroyed(owner)) return false;
	if ((flags & 512) !== 0) set_signal_status(reaction, 0);
	return false;
}
/**
* @param {Value} value
* @param {Effect} effect
* @param {number} version
* @param {number} [status]
*/
function schedule_possible_effect_self_invalidation(value, effect, version, status = DIRTY) {
	var reactions = value.reactions;
	if (reactions === null) return;
	if (current_sources !== null && current_sources.has(value)) return;
	for (var i = 0; i < reactions.length; i++) {
		var reaction = reactions[i];
		if ((reaction.f & 2) !== 0) {
			var derived = /** @type {Derived} */ (reaction);
			if (derived.mv === version) continue;
			derived.mv = version;
			schedule_possible_effect_self_invalidation(derived, effect, version, MAYBE_DIRTY);
		} else if (effect === reaction) Batch.ensure().schedule(effect, status);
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
	if (is_derived && is_destroying_effect && !is_eager) return;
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
	return dv === null || dv.some((version, i) => /** @type {Value[]} */ deps[i].wv !== version);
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
	var previous_read_start = read_start;
	var previous_view_read_versions = view_read_versions;
	var previous_untracked_writes = untracked_writes;
	var previous_reaction = active_reaction;
	var previous_updating_reaction = updating_reaction;
	var previous_sources = current_sources;
	var previous_component_context = component_context;
	var previous_untracking = untracking;
	var previous_update_version = update_version;
	var flags = reaction.f;
	var deps = reaction.deps;
	read_start = read_end;
	new_deps = /** @type {null | Value[]} */ (null);
	view_read_versions = null;
	untracked_writes = null;
	active_reaction = (flags & 96) === 0 ? reaction : null;
	current_sources = null;
	updating_reaction = reaction;
	set_component_context(reaction.ctx);
	untracking = false;
	update_version = ++update_id;
	var previous_abort_controller = abort_controller;
	abort_controller = null;
	if (abort_signals_used && (flags & 0x8000000) !== 0) abort_replaced(reaction, flags);
	try {
		reaction.f |= REACTION_IS_UPDATING;
		var result = (0, reaction.fn)();
		reaction.f |= REACTION_RAN;
		update_dependencies(reaction, flags, result, false);
		if (untracked_writes !== null && is_runes() && !untracking && read_end > read_start && (reaction.f & 6146) === 0) {
			var version = next_mark_version();
			for (var i = 0; i < /** @type {Source[]} */ untracked_writes.length; i++) schedule_possible_effect_self_invalidation(
				untracked_writes[i],
				reaction,
				version
				/** @type {Effect} */
			);
		}
		if (untracked_writes !== null && previous_reaction !== null && previous_reaction === previous_updating_reaction && previous_reaction !== reaction) {
			if (previous_untracked_writes === null) previous_untracked_writes = untracked_writes;
			else previous_untracked_writes.push(.../** @type {Source[]} */ (untracked_writes));
		}
		return result;
	} catch (error) {
		var value = error;
		try {
			if (speculating && (flags & 2) !== 0) throw error;
			value = handle_error(error);
		} finally {
			update_dependencies(reaction, flags, value, value === error);
		}
		return value;
	} finally {
		var signal = /** @type {AbortController | null} */ abort_controller?.signal;
		if (abort_signals_used && batch !== null && signal !== void 0) signal.addEventListener("abort", () => {
			if (current_batch !== null) {
				const target = merge_target(batch);
				if (target !== current_batch && target.linked && !target.is_fork) (current_batch.merge_requests ??= /* @__PURE__ */ new Set()).add(target);
			}
		});
		if (new_deps !== null) restore_reads(new_deps, new_deps.length);
		if (deps !== null) restore_reads(deps, get_skipped_deps());
		reaction.f ^= REACTION_IS_UPDATING;
		read_end = read_start;
		read_start = previous_read_start;
		new_deps = previous_deps;
		view_read_versions = previous_view_read_versions;
		untracked_writes = previous_untracked_writes;
		active_reaction = previous_reaction;
		updating_reaction = previous_updating_reaction;
		current_sources = previous_sources;
		set_component_context(previous_component_context);
		untracking = previous_untracking;
		update_version = previous_update_version;
		abort_controller = previous_abort_controller;
	}
}
/**
* @param {Value[]} deps
* @param {number} length
*/
function restore_reads(deps, length) {
	if (read_start === 1) for (let i = 0; i < length; i++) deps[i].rv = 0;
	else for (let i = length - 1; i >= 0; i--) deps[i].rv = /** @type {number} */ (read_stack.pop());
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
	var length = read_end - read_start;
	var dv = reaction.dv;
	if ((reaction.f & 16384) !== 0) {
		abort_signal(abort_controller);
		return;
	}
	if (abort_signals_used && abort_controller !== null && (reaction.f & 0x8000000) === 0) {
		abort_signal(abort_controller);
		abort_controller = null;
	}
	if ((flags & 2) !== 0 && is_destroying_effect && !is_eager) {
		store_teardown_run(deps, length, flags, value, error);
		return;
	}
	if ((flags & 2) !== 0 && batch_values === null && first_batch !== null && first_batch.next !== null) keep_global_run(
		reaction,
		flags
		/** @type {Derived} */
	);
	if (new_deps === null && batch_values === null && dv !== null && length === deps?.length && reaction.edges === deps && (flags & 4194320) === 0) {
		for (var i = 0; i < length; i++) dv[i] = deps[i].wv;
		if (dv.length !== length) dv.length = length;
		if ((flags & 2) !== 0) set_derived_value(
			reaction,
			value,
			error
			/** @type {Derived} */
		);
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
	if (speculating && error) {
		derived.dv = null;
		set_signal_status(derived, DIRTY);
		return;
	}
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
	var deps = reaction.deps;
	var read = deps;
	var skipped_deps = get_skipped_deps();
	if (new_deps !== null || skipped_deps !== deps?.length) read = skipped_deps === 0 ? new_deps : /** @type {Value[]} */ deps.slice(0, skipped_deps).concat(new_deps ?? []);
	var dv = (!should_record && batch_values === null ? reaction.dv : view_read_versions) ?? [];
	if (batch_values === null) for (var i = 0; i < length; i++) dv[i] = /** @type {Value[]} */ read[i].wv;
	else for (i = 0; i < length; i++) {
		var dep = /** @type {Value[]} */ read[i];
		if ((dep.f & 2) === 0) dv[i] = (batch_values.get(dep) ?? dep).wv;
		else dv[i] ??= -1;
	}
	if (batch_values !== null && (flags & 2) !== 0) {
		var derived = /** @type {Derived} */ (reaction);
		var written = batch_values.get(derived);
		should_record = written !== void 0 && written.wv !== derived.wv;
		for (i = 0; !should_record && i < length; i++) {
			dep = /** @type {Value[]} */ read[i];
			should_record = dv[i] !== dep.wv || (dep.f & 6144) !== 0;
		}
		if (!should_record) keep_global_run(derived, flags);
	}
	if (dv.length !== length) dv.length = length;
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
		var batch = /** @type {Batch} */ (view_batch);
		(batch.records ??= /* @__PURE__ */ new Map()).set(reaction, (flags & 2) !== 0 ? {
			deps: read,
			dv,
			v: value,
			e: error,
			wv: derived_version(
				reaction,
				batch,
				value,
				error
				/** @type {Derived} */
			),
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
			set_derived_value(
				reaction,
				value,
				error
				/** @type {Derived} */
			);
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
* Reuse the version of an equal value in the batch's previous run, then the global value,
* or allocate a new one. Errors always get a new version
* @param {Derived} derived
* @param {Batch} batch
* @param {any} value
* @param {boolean} error
*/
function derived_version(derived, batch, value, error) {
	return derived.wv;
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
		var derived = /** @type {Derived} */ (reaction);
		derived.v = record.v;
		derived.wv = /** @type {number} */ (record.wv);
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
	/** @type {Value[]} */ for (var dep of edges) if (deps === null || !includes.call(deps, dep)) remove_reaction(effect, dep);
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
		var derived = /** @type {Derived} */ (dependency);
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
	set_signal_status(effect, 0);
	var previous_effect = active_effect;
	active_effect = effect;
	var previous_renderer = custom_renderers_flag ? push_renderer(effect.r) : null;
	try {
		if ((flags & 16777232) !== 0) destroy_block_effect_children(effect);
		else destroy_effect_children(effect);
		execute_effect_teardown(effect);
		if ((effect.f & 16384) !== 0) return;
		var teardown = update_reaction(effect);
		effect.teardown = typeof teardown === "function" ? teardown : null;
		if ((flags & 96) === 0) effect.wv = write_version;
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
	var tracked = false;
	if (active_reaction !== null && !untracking) {
		if (!(active_effect !== null && (active_effect.f & 16384) !== 0) && (current_sources === null || !current_sources.has(signal))) {
			should_connect = is_derived && (signal.f & 512) === 0 && (active_reaction.f & 512) !== 0;
			var deps = active_reaction.deps;
			if ((active_reaction.f & 2097152) !== 0) {
				if (signal.rv < read_start) {
					if (read_start !== 1) read_stack.push(signal.rv);
					signal.rv = read_end++;
					if (new_deps !== null) new_deps.push(signal);
					else if (deps === null || deps[signal.rv - read_start] !== signal) new_deps = [signal];
				}
				tracked = true;
			} else {
				late_reader = active_reaction;
				var edges = active_reaction.edges;
				if (edges === null || !includes.call(edges, signal)) active_reaction.edges = edges === null ? [signal] : [...edges, signal];
				add_reaction(signal, active_reaction);
			}
		}
	}
	if (is_destroying_effect && !is_eager) {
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
		var derived = /** @type {Derived} */ (signal);
		var is_new = (flags & 32768) === 0 && derived.edges === null;
		if (should_connect) derived.f |= 512;
		if ((flags & 512) === 0 && !is_new) {
			var outermost = checked_deps === 0;
			if (outermost) {
				checked_deps = 1;
				read_stamp = next_mark_version();
			}
			try {
				if (batch_values === null) update_derived(derived);
				else view = get_view(derived);
			} finally {
				if (outermost) end_derived_checks();
				if (should_connect) {
					unfreeze_derived_effects(derived);
					reconnect(derived);
				}
			}
		} else if (batch_values === null) update_derived(derived);
		else view = get_view(derived);
		if (view !== void 0 && tracked) {
			var index = signal.rv - read_start;
			var versions = view_read_versions ??= new Array(index + 1);
			var seen = versions[index];
			if (seen === void 0) versions[index] = view.wv;
			else if (seen !== view.wv) versions[index] = -1;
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
			unfreeze_derived_effects(
				dep
				/** @type {Derived} */
			);
			reconnect(
				dep
				/** @type {Derived} */
			);
		}
	}
}
/**
* Only the teardown sees this run. Its value can't be more recent than what it read.
* @param {Value[] | null} deps
* @param {number} length
* @param {number} flags
* @param {any} value
* @param {boolean} error
*/
function store_teardown_run(deps, length, flags, value, error) {
	var wv = 0;
	var skipped_deps = get_skipped_deps();
	for (var i = 0; i < length; i++) {
		var dep = i < skipped_deps ? /** @type {Value[]} */ deps[i] : /** @type {Value[]} */ new_deps[i - skipped_deps];
		wv = Math.max(wv, teardown_version_of(dep));
	}
	teardown_run = {
		v: value,
		wv,
		e: error,
		assigned: (flags & ASSIGNED) !== 0
	};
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
	var derived = /** @type {Derived} */ (signal);
	var cache = (teardown_context ?? push_teardown_context()).derived_cache ??= /* @__PURE__ */ new Map();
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
var is_destroying_effect, teardown_version, teardown_run, active_reaction, updating_reaction, untracking, active_effect, current_sources, new_deps, view_read_versions, untracked_writes, write_version, read_stack, read_start, read_end, update_id, update_version, checked_deps, derived_checks, read_stamp, derived_checks_version, abort_controller, abort_signals_used;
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
	/** The write version when the running teardown started — later writes happened in it, and aren't reverted */
	teardown_version = 0;
	/**
	* The result of the latest run of a derived in a teardown, which only the teardown sees: `update_dependencies` sets
	* it — that's where the run's dependencies, which determine its version, are known — instead of storing the run, and
	* `teardown_view` takes it right after `execute_derived`
	* @type {BatchValue}
	*/
	teardown_run = {
		v: void 0,
		wv: 0,
		e: false,
		assigned: false
	};
	/** @type {null | Reaction} */
	active_reaction = null;
	/**
	* The reaction whose dependencies are being collected. Unlike `active_reaction`, this
	* stays set when tracking is temporarily disabled (for example, during a teardown).
	* @type {null | Reaction}
	*/
	updating_reaction = null;
	untracking = false;
	/** @type {null | Effect} */
	active_effect = null;
	/**
	* When sources are created within a reaction, reading and writing
	* them within that reaction should not cause a re-run
	* @type {null | Set<Value>}
	*/
	current_sources = null;
	/**
	* The dependencies of the reaction that is currently being executed. In many cases,
	* the dependencies are unchanged between runs, and so this will be `null` unless
	* and until a new dependency is accessed (see `get_skipped_deps`)
	* @type {null | Value[]}
	*/
	new_deps = null;
	/**
	* In a batch view, record derived versions at read time — a write may evict or replace the
	* cached value before the run ends. `update_record` fills in the sources and keeps this as `dv`.
	* @type {number[] | null}
	*/
	view_read_versions = null;
	/**
	* Tracks writes that the effect it's executed in doesn't listen to yet,
	* so that the dependency can be added to the effect later on if it then reads it
	* @type {null | Value[]}
	*/
	untracked_writes = null;
	/**
	* @type {number} Used by sources and deriveds for handling updates: every new value — whether it is
	* the real-world (i.e. latest) one, or only exists within a batch — gets a new version. Versions
	* identify values, they are only ever compared for equality (except for `$inspect.trace`).
	* Version starts from 1 so that unowned deriveds differentiate between a created effect and a run one for tracing
	**/
	write_version = 1;
	/**
	* Each run owns the slots [read_start, read_end). A signal's `rv` is its slot, or 0 if unread.
	* This tells us both whether we've read it in this run and its index in the dependencies.
	* Only runs with outer reads need to save previous slots. Push those contiguously,
	* regardless of how many dependencies the outermost run has read.
	* @type {number[]}
	*/
	read_stack = [];
	read_start = 1;
	read_end = 1;
	update_id = 0;
	update_version = 0;
	/**
	* We reserve 0 for when no check is in progress, so the outermost read starts at 1
	* before checking any dependencies. We only use the count to decide when to start memoizing.
	*/
	checked_deps = 0;
	/**
	* Disconnected deriveds checked in a batch view during this read. Unlike the real world,
	* where a stamp suffices, we need the entry `get_view` resolved and its version, since a
	* real-world evaluation can replace the run of the derived itself.
	* @type {Map<Derived, { entry: Derived | DerivedRecord | BatchValue, wv: number }> | null}
	*/
	derived_checks = null;
	/**
	* `is_dirty` uses a fresh stamp for each outermost disconnected read. Such a read can
	* start inside `get_view`, so it must not invalidate the enclosing batch view check.
	*/
	read_stamp = 0;
	/**
	* `get_view` snapshots this to avoid caching a result after a write or abort.
	*/
	derived_checks_version = 0;
	/**
	* The controller of the signal of the run in progress, if it asked for one (see `get_abort_signal`). Once the run is
	* done, it's stored with the run: on the reaction for its global run, or on the record a batch holds of it
	* @type {AbortController | null}
	*/
	abort_controller = null;
	/**
	* Whether `getAbortSignal()` was ever called. Until then `abort_controller` is `null`, no reaction has the
	* `HAS_ABORT_CONTROLLER` flag, and every `ac` (of reactions and of batch records) is `null`/`undefined`, so
	* code that handles abort signals can be skipped. Since this is only assigned in `get_abort_signal`, bundlers
	* treat it as `false` when that isn't bundled, and remove the abort-signal handling it guards from apps that
	* don't use `getAbortSignal()`. It must be the first operand of those guards so that they can be folded away
	*/
	abort_signals_used = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/hydratable.js
var init_hydratable = __esmMin((() => {
	init_hydration();
	init_errors();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/utils.js
/**
* Returns `true` if `name` is a passive event
* @param {string} name
*/
function is_passive_event(name) {
	return PASSIVE_EVENTS.includes(name);
}
var DOM_BOOLEAN_ATTRIBUTES, PASSIVE_EVENTS, STATE_CREATION_RUNES;
var init_utils$1 = __esmMin((() => {
	/**
	* Attributes that are boolean, i.e. they are present or not present.
	*/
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
	/**
	* Subset of delegated events which should be passive by default.
	* These two are already passive via browser defaults on window, document and body.
	* But since
	* - we're delegating them
	* - they happen often
	* - they apply to mobile which is generally less performant
	* we're marking them as passive by default for other elements, too.
	*/
	PASSIVE_EVENTS = ["touchstart", "touchmove"];
	STATE_CREATION_RUNES = [
		"$state",
		"$state.raw",
		"$state.deep",
		"$derived",
		"$derived.deep",
		"$derived.by"
	];
	[...STATE_CREATION_RUNES];
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/events.js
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
			return handler?.apply(
				this /** @type {any} */,
				args
			);
		});
		var event = /** @type {Event} */ (args[0]);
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
			var counts = /** @type {Map<string, number>} */ (delegated_listeners.get(node));
			var count = /** @type {number} */ (counts.get(event_name));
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
	var owner_document = /** @type {Node} */ handler_element.ownerDocument;
	var event_name = event.type;
	var path = event.composedPath?.() || [];
	var current_target = /** @type {null | Element} */ (path[0] || event.target);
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
		if (at_idx !== -1 && (handler_element === document || handler_element === /** @type {any} */ window)) {
			event[event_symbol] = handler_element;
			return;
		}
		var handler_idx = path.indexOf(handler_element);
		if (handler_idx === -1) return;
		if (at_idx <= handler_idx) path_idx = at_idx;
	}
	current_target = /** @type {Element} */ (path[path_idx] || event.target);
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
				if (delegated != null && (!/** @type {any} */ current_target.disabled || event.target === current_target)) delegated.call(current_target, event);
			} catch (error) {
				if (throw_error) other_errors.push(error);
				else throw_error = error;
			}
			if (event.cancelBubble) {
				if (!was_stopped) event[propagation_stopped_at] = handler_element;
				break;
			}
			path_idx++;
			current_target = path_idx < path.length ? path[path_idx] /** @type {Element} */ : null;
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
	/**
	* Used on elements, as a map of event type -> event handler,
	* and on events themselves to track which element handled an event
	*/
	event_symbol = Symbol("events");
	propagation_stopped_at = Symbol("propagation stopped at");
	/** @type {Set<string>} */
	all_registered_events = /* @__PURE__ */ new Set();
	/** @type {Set<(events: Array<string>) => void>} */
	root_event_handles = /* @__PURE__ */ new Set();
	/**
	* How many delegation roots are listening to each event type on each node
	* @type {Map<EventTarget, Map<string, number>>}
	*/
	delegated_listeners = /* @__PURE__ */ new Map();
	last_propagated_event = null;
	last_propagated_event_clear_scheduled = false;
}));
var init_reconciler = __esmMin((() => {
	init_operations();
	globalThis?.window?.trustedTypes;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/template.js
/**
* @param {TemplateNode} start
* @param {TemplateNode | null} end
*/
function assign_nodes(start, end) {
	var effect = /** @type {Effect} */ (active_effect);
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
		if (children.length > 0) append_child(node_name(element) === TEMPLATE_TAG ?
		/** @type {HTMLTemplateElement} */ element.content : element, fragment_from_tree(children, node_name(element) === "foreignObject" ? void 0 : namespace));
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
		return is_fragment ? fragment /** @type {TemplateNode} */ : /* @__PURE__ */ get_first_child(fragment);
	}
	return () => {
		if (hydrating) {
			assign_nodes(hydrate_node, null);
			return hydrate_node;
		}
		/** @type {TemplateNode} */
		var clone;
		if (current_renderer !== null) clone = /** @type {TemplateNode} */ (create());
		else {
			node ??= create();
			clone = /** @type {TemplateNode} */ (import_node(node, true));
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
		var effect = /** @type {Effect & { nodes: EffectNodes }} */ (active_effect);
		if ((effect.f & 32768) === 0 || effect.nodes.end === null) effect.nodes.end = hydrate_node;
		hydrate_next();
		return;
	}
	if (anchor === null) return;
	insert_before(
		anchor /** @type {Node} */,
		dom
	);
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/create-subscriber.js
var init_create_subscriber = __esmMin((() => {
	init_runtime();
	init_effects();
	init_sources();
	init_tracing();
	init_task();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/boundary.js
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
	/**
	* @typedef {{
	* 	 onerror?: ((error: unknown, reset: () => void) => void) | null;
	*   failed?: ((anchor: Node, error: () => unknown, reset: () => () => void) => void) | null;
	*   pending?: ((anchor: Node) => void) | null;
	* }} BoundaryProps
	*/
	flags = EFFECT_TRANSPARENT | EFFECT_PRESERVED;
	/**
	* Whether a `<svelte:boundary>` was ever created (i.e. `boundary` was called). Until then every boundary is a
	* root boundary created by `mount`/`hydrate` (which construct `Boundary` directly), which has neither `failed` nor
	* `onerror`, so `Boundary#error` always rethrows and the error handling of `<svelte:boundary>` can be skipped.
	* Since this is only assigned in `boundary`, bundlers treat it as `false` when that isn't bundled, and remove
	* the error handling it guards from apps without `<svelte:boundary>`. It must be the first operand of those
	* guards so that they can be folded away
	*/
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
				var effect = /** @type {Effect} */ (active_effect);
				effect.b = this;
				effect.f |= 128;
				children(anchor);
			};
			this.parent = /** @type {Effect} */ active_effect.b;
			this.transform_error = transform_error ?? this.parent?.transform_error ?? ((e) => e);
			this.#effect = block(() => {
				if (hydrating) {
					const comment_data = read_hydration_instruction(
						this.#hydrate_open
						/** @type {TemplateNode} */
					);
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
				return Batch.ensure().with_view(fn);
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
			return batch.is_boundary_ready(
				this.#main_effect
				/** @type {Effect} */
			);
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
				set_hydrate_node(
					this.#hydrate_open
					/** @type {TemplateNode} */
				);
				next$1();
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
							var effect = /** @type {Effect} */ (active_effect);
							effect.b = this;
							effect.f |= 128;
							failed(this.#anchor, () => transformed_error, () => reset);
						});
					} catch (error) {
						invoke_error_boundary(
							error /** @type {Effect} */,
							this.#effect.parent
						);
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
				if (result !== null && typeof result === "object" && typeof /** @type {any} */ result.then === "function")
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/render.js
/**
* @param {Element} text
* @param {string} value
* @returns {void}
*/
function set_text(text, value) {
	var str = value == null ? "" : typeof value === "object" ? `${value}` : value;
	if (str !== /** @type {any} */ (text[TEXT_CACHE] ??= get_node_value(text))) {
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
	var previous_renderer = custom_renderers_flag && options.renderer ? push_renderer(options.renderer) : void 0;
	var was_hydrating_data = hydrating_data;
	set_hydrating_data(false);
	try {
		return _mount_inner(Component, options);
	} finally {
		set_hydrating_data(was_hydrating_data);
		if (custom_renderers_flag && previous_renderer !== void 0) pop_renderer(previous_renderer);
	}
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
		var anchor_node = anchor ?? /** @type {Text} */ append_child(
			target,
			create_anchor()
			/** @type {Node} */
		);
		new Boundary(
			anchor_node,
			{ pending: () => {} },
			(anchor_node) => {
				push({});
				var ctx = /** @type {ComponentContext} */ (component_context);
				if (context) ctx.c = context;
				if (events)
 /** @type {any} */ props.$$events = events;
				if (hydrating) assign_nodes(
					anchor_node,
					null
					/** @type {TemplateNode} */
				);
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
			},
			transformError
			/** @type {TemplateNode} */
		);
		var stop_listening = renderer ? null : listen_to_delegated_events(
			target
			/** @type {EventTarget} */
		);
		return () => {
			stop_listening?.();
			if (anchor_node !== anchor) {
				var parent = get_parent_node(
					anchor_node
					/** @type {Node} */
				);
				if (parent) remove_child(
					parent /** @type {ChildNode} */,
					anchor_node
				);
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
	/**
	* References of the components that were mounted or hydrated.
	* Uses a `WeakMap` to avoid memory leaks.
	*/
	mounted_components = /* @__PURE__ */ new WeakMap();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/shared/validate.js
var init_validate$1 = __esmMin((() => {
	init_utils$1();
	init_errors$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/branches.js
var BranchManager;
var init_branches = __esmMin((() => {
	init_runtime();
	init_batch();
	init_effects();
	init_constants();
	init_status();
	init_hydration();
	init_operations();
	init_esm_env();
	init_state();
	init_flags();
	/**
	* @typedef {{ effect: Effect, fragment: DocumentFragment }} Branch
	*/
	/**
	* @template Key
	*/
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
		/** @type {((batch: Batch) => void) | null} */
		#oncommit = null;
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
		* @param {Effect | null} block The controlling block for deferred commits
		* @param {Batch} batch
		*/
		#commit(block, batch) {
			if (!this.#batches.has(batch)) return;
			if (block && batch.is_skipped(block)) {
				set_signal_status(block, DIRTY);
				this.#discard(batch);
				return;
			}
			var previous_renderer = custom_renderers_flag ? push_renderer(this.#renderer) : null;
			try {
				var key = /** @type {Key} */ (this.#batches.get(batch));
				var onscreen = this.#onscreen.get(key);
				if (onscreen) {
					resume_effect(onscreen);
					this.#outroing.delete(key);
				} else {
					var offscreen = this.#offscreen.get(key);
					if (offscreen) {
						this.#onscreen.set(key, offscreen.effect);
						this.#offscreen.delete(key);
						remove_node(
							get_last_child(offscreen.fragment)
							/** @type {ChildNode} */
						);
						insert_before(this.anchor, offscreen.fragment);
						onscreen = offscreen.effect;
						onscreen.f &= ~EFFECT_OFFSCREEN;
						resume_effect(onscreen);
					}
				}
				this.#discard(batch);
				for (const [k, effect] of this.#onscreen) {
					if (k === key || this.#outroing.has(k)) continue;
					const on_destroy = () => {
						if (Array.from(this.#batches.values()).includes(k)) {
							var fragment = create_fragment();
							move_effect(effect, fragment);
							effect.f |= EFFECT_OFFSCREEN;
							resume_effect(effect);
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
		}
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
			var batch = /** @type {Batch} */ (current_batch);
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
			if (hydrating) this.anchor = hydrate_node;
			if (defer || false) {
				for (const [k, effect] of this.#onscreen) if (k === key) batch.unskip_effect(effect);
				else batch.skip_effect(effect);
				for (const [k, branch] of this.#offscreen) if (k === key) batch.unskip_effect(branch.effect);
				else batch.skip_effect(branch.effect);
				this.#oncommit ??= this.#commit.bind(this, active_effect);
				batch.oncommit(this.#oncommit);
				batch.ondiscard(this.#discard);
			} else {
				this.#commit(null, batch);
				if (batch !== null && batch.has_skipped_branches) {
					var selected = this.#onscreen.get(key);
					if (selected !== void 0) batch.unskip_effect(selected);
				}
			}
		}
	};
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/elements.js
var init_elements = __esmMin((() => {
	init_constants();
	init_hydration();
	init_context();
	init_operations();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/custom-renderer/containers.js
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
	var crossings = /** @type {Crossing[]} */ (containers.get(container));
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
		for (tree of trees.values()) tree.sort((a, b) => compare(
			paths.get(a),
			paths.get(b)
			/** @type {TemplateNode[]} */
			/** @type {TemplateNode[]} */
		));
		var order = crossings.map((crossing) => {
			var root = /** @type {TemplateNode[]} */ paths.get(crossing)[0];
			return (/** @type {Crossing[]} */ trees.get(root).shift()) /** @type {Crossing} */;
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
			var node = /** @type {TemplateNode | null} */ (order[k].start);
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
	for (var n = /** @type {TemplateNode | null} */ (node); n !== null; n = get_parent_node(n)) {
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
	/**
	* @typedef {{
	*   host: Renderer | null;
	*   guest: Renderer | null;
	*   host_node: TemplateNode;
	*   start: TemplateNode;
	*   end: TemplateNode;
	* }} Crossing
	*/
	/**
	* The crossings rendered into each container, in the order of their content in the container
	* @type {Map<unknown, Crossing[]>}
	*/
	containers = /* @__PURE__ */ new Map();
	/**
	* The number of containers with more than one crossing. Only those need syncing
	*/
	shared_containers = 0;
	queued = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/custom-renderer/cross.js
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
	else renderer_cannot_cross({
		guest: renderer === null ? "the DOM" : "a custom renderer",
		host: host === null ? "the DOM" : render !== null ? "a different custom renderer" : "a custom renderer"
	});
	var host_node = /** @type {TemplateNode} */ (connection.node ?? create_anchor());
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
		var container = /** @type {Node} */ (connection.container);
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
					remove_node(
						node
						/** @type {ChildNode} */
					);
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/snippet.js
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
	var wrapped = /** @type {T} */ ((/** @type {TemplateNode} */ anchor, /** @type {any[]} */ ...args) => {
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/index-client.js
var init_index_client = __esmMin((() => {
	init_runtime();
	init_client();
	init_errors();
	init_context();
	init_batch();
	init_hydratable();
	init_render();
	init_snippet();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/attachments/index.js
/**
* Converts an [action](https://svelte.dev/docs/svelte/use) into an [attachment](https://svelte.dev/docs/svelte/@attach) keeping the same behavior.
* It's useful if you want to start using attachments on components but you have actions provided by a library.
*
* Note that the second argument, if provided, must be a function that _returns_ the argument to the
* action function, not the argument itself.
*
* ```svelte
* <!-- with an action -->
* <div use:foo={bar}>...</div>
*
* <!-- with an attachment -->
* <div {@attach fromAction(foo, () => bar)}>...</div>
* ```
* @template {EventTarget} E
* @template {unknown} T
* @overload
* @param {Action<E, T> | ((element: E, arg: T) => void | ActionReturn<T>)} action The action function
* @param {() => T} fn A function that returns the argument for the action
* @returns {Attachment<E>}
*/
/**
* Converts an [action](https://svelte.dev/docs/svelte/use) into an [attachment](https://svelte.dev/docs/svelte/@attach) keeping the same behavior.
* It's useful if you want to start using attachments on components but you have actions provided by a library.
*
* Note that the second argument, if provided, must be a function that _returns_ the argument to the
* action function, not the argument itself.
*
* ```svelte
* <!-- with an action -->
* <div use:foo={bar}>...</div>
*
* <!-- with an attachment -->
* <div {@attach fromAction(foo, () => bar)}>...</div>
* ```
* @template {EventTarget} E
* @overload
* @param {Action<E, void> | ((element: E) => void | ActionReturn<void>)} action The action function
* @returns {Attachment<E>}
*/
/**
* Converts an [action](https://svelte.dev/docs/svelte/use) into an [attachment](https://svelte.dev/docs/svelte/@attach) keeping the same behavior.
* It's useful if you want to start using attachments on components but you have actions provided by a library.
*
* Note that the second argument, if provided, must be a function that _returns_ the argument to the
* action function, not the argument itself.
*
* ```svelte
* <!-- with an action -->
* <div use:foo={bar}>...</div>
*
* <!-- with an attachment -->
* <div {@attach fromAction(foo, () => bar)}>...</div>
* ```
*
* @template {EventTarget} E
* @template {unknown} T
* @param {Action<E, T> | ((element: E, arg: T) => void | ActionReturn<T>)} action The action function
* @param {() => T} fn A function that returns the argument for the action
* @returns {Attachment<E>}
* @since 5.32
*/
function fromAction(action, /** @type {() => T} */ fn = noop) {
	return (element) => {
		const { update, destroy } = untrack(() => action(element, fn()) ?? {});
		if (update) {
			var ran = false;
			render_effect(() => {
				const arg = fn();
				if (ran) update(arg);
			}, EFFECT_POST_COMMIT);
			ran = true;
		}
		if (destroy) teardown(destroy);
	};
}
var init_attachments$1 = __esmMin((() => {
	init_each();
	init_index_client();
	init_effects();
	init_constants();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/assign.js
var init_assign = __esmMin((() => {
	init_constants();
	init_utils$1();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/css.js
var init_css$1 = __esmMin((() => {
	init_operations();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/hmr.js
var init_hmr = __esmMin((() => {
	init_constants();
	init_hydration();
	init_effects();
	init_sources();
	init_render();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/ownership.js
var init_ownership = __esmMin((() => {
	init_constants();
	init_context();
	init_utils$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/legacy.js
var init_legacy$1 = __esmMin((() => {
	init_errors();
	init_context();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/inspect.js
var init_inspect = __esmMin((() => {
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/async.js
var init_async = __esmMin((() => {
	init_async$1();
	init_effects();
	init_runtime();
	init_hydration();
	init_operations();
	init_template();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/validation.js
var init_validation = __esmMin((() => {
	init_state();
	init_errors();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/await.js
var init_await = __esmMin((() => {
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/if.js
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
	/**
	* @param {number | false} key
	* @param {null | ((anchor: Node) => void)} fn
	*/
	function update_branch(key, fn) {
		if (hydrating) {
			var data = read_hydration_instruction(
				marker
				/** @type {TemplateNode} */
			);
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
	}, elseif ? EFFECT_TRANSPARENT : 0);
}
var init_if = __esmMin((() => {
	init_constants();
	init_hydration();
	init_effects();
	init_branches();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/key.js
var init_key = __esmMin((() => {
	init_context();
	init_effects();
	init_hydration();
	init_branches();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/shared/attributes.js
/**
* Preserve Svelte's historical handling of falsy values at the top level.
* TODO Svelte 6 revisit this, and likely turn all falsy values into the empty string
* @param {any} value
*/
function clsx(value) {
	return typeof value === "object" ? merge_classes(value) : value ?? "";
}
/**
* Like clsx, but `false` can remove classes added earlier, even across nested arrays.
* Index occurrences so each token is added and removed at most once, rather than
* scanning the accumulated string for every removal (including repeated misses).
* @param {any} value
* @returns {string}
*/
function merge_classes(value) {
	/** @type {string[]} */
	var parts = [];
	/** @type {Map<string, number[]>} */
	var classes = /* @__PURE__ */ new Map();
	/** @param {string} part */
	function append(part) {
		var index = parts.length;
		parts.push(part);
		if (!whitespace.test(part)) {
			var occurrences = classes.get(part);
			if (occurrences) occurrences.push(index);
			else classes.set(part, [index]);
		}
	}
	function pop() {
		parts.pop();
		while (parts[parts.length - 1] === "") parts.pop();
	}
	/** @param {any} value */
	function visit(value) {
		if (!value) return;
		if (typeof value === "string" || typeof value === "number") {
			if (parts.length) append(" ");
			for (var part of ("" + value).match(/[^ \t\n\r\f\v\u00a0\ufeff]+|[ \t\n\r\f\v\u00a0\ufeff]/g) || []) append(part);
		} else if (is_array(value)) for (var i = 0; i < value.length; i++) visit(value[i]);
		else if (typeof value === "object") for (var key in value) {
			var enabled = value[key];
			if (enabled && key) visit(key);
			else if (enabled === false) for (var name of key.split(whitespace)) {
				var occurrences = classes.get(name);
				if (!occurrences) continue;
				classes.delete(name);
				for (var index of occurrences) if (index < parts.length - 2) parts[index] = parts[index + 1] = "";
				else {
					pop();
					pop();
				}
			}
		}
	}
	visit(value);
	return parts.join("");
}
/**
* @param {string} classname
* @param {string} key
*/
function remove_class(classname, key) {
	var a = 0;
	while ((a = classname.indexOf(key, a)) >= 0) {
		var b = a + key.length;
		if ((a === 0 || whitespace.test(classname[a - 1])) && (b === classname.length || whitespace.test(classname[b]))) {
			if (b === classname.length) return classname.substring(0, a - 1);
			classname = classname.substring(0, a) + classname.substring(b + 1);
		} else a = b;
	}
	return classname;
}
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
		else if (classname.length) classname = remove_class(classname, key);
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
			value = String(value).trim();
			/** @type {boolean | '"' | "'"} */
			var in_str = false;
			var in_apo = 0;
			var reserved_names = [];
			if (normal_styles) reserved_names.push(...Object.keys(normal_styles).map(to_css_name));
			if (important_styles) reserved_names.push(...Object.keys(important_styles).map(to_css_name));
			var start_index = 0;
			var property = "";
			var name = null;
			const len = value.length;
			for (var i = 0; i <= len; i++) {
				var c = value[i];
				if (in_str) {
					if (in_str === c) in_str = false;
				} else if (c === "/" && value[i + 1] === "*") {
					var end = value.indexOf("*/", i + 2);
					if (end === -1) break;
					property += value.slice(start_index, i);
					i = end + 1;
					start_index = i + 1;
				} else if (c === "\"" || c === "'") in_str = c;
				else if (c === "(") in_apo++;
				else if (c === ")") in_apo--;
				else if (in_apo === 0) {
					if (c === ":" && name === null) name = to_css_name((property + value.slice(start_index, i)).trim());
					else if (c === ";" || i === len) {
						if (name !== null && !reserved_names.includes(name)) {
							property += value.slice(start_index, i);
							new_style += " " + property.trim() + ";";
						}
						start_index = i + 1;
						property = "";
						name = null;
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
	whitespace = /[ \t\n\r\f\v\u00a0\ufeff]+/;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/css-props.js
var init_css_props = __esmMin((() => {
	init_effects();
	init_hydration();
	init_operations();
	init_state();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/each.js
/**
* @param {any} _
* @param {number} i
*/
function index(_, i) {
	return i;
}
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
					var groups = /** @type {Set<EachOutroGroup>} */ (state.outrogroups);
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
			var anchor = /** @type {Element} */ (controlled_anchor);
			var parent_node = /** @type {Element} */ (get_parent_node(anchor));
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
			resume_effect(e);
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
		var parent_node = /** @type {Element} */ (node);
		anchor = hydrating ? set_hydrate_node(/* @__PURE__ */ get_first_child(parent_node)) /** @type {Text} */ : append_child(parent_node, create_anchor());
	}
	if (hydrating) hydrate_next();
	/** @type {Effect | null} */
	var fallback = null;
	var each_array = /* @__PURE__ */ derived_safe_equal(() => {
		var collection = get_collection();
		return is_array(collection) ? collection : collection == null ? [] : array_from(collection) /** @type {V[]} */;
	});
	/** @type {Map<Batch, Set<any>>} */
	var pending = /* @__PURE__ */ new Map();
	var runs = 0;
	/**
	* @param {Batch} batch
	*/
	function commit(batch) {
		if ((state.effect.f & 16384) !== 0) return;
		var previous_renderer = custom_renderers_flag ? push_renderer(renderer) : null;
		try {
			state.pending.delete(batch);
			if (runs === 1) return;
			var array = get(each_array);
			state.fallback = fallback;
			reconcile(state, array, anchor, flags, get_key);
			if (fallback !== null) {
				if (array.length === 0) {
					if ((fallback.f & 268435456) === 0) resume_effect(fallback);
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
	* or when its block runs again without it. `reconcile` leaves offscreen items alone.
	*/
	function destroy_unselected() {
		/** @type {Set<Effect> | undefined} */
		var selected;
		var effect = state.effect.last;
		while (effect !== null) {
			var prev = effect.prev;
			if ((effect.f & 32) !== 0 && effect !== fallback) {
				if ((effect.f & 268435456) === 0) break;
				selected ??= selected_effects(state);
				if (!selected.has(effect) && !is_outroing(state, effect)) destroy_effect(effect);
			}
			effect = prev;
		}
	}
	/** @type {EachState} */
	var state = {
		effect: block(() => {
			var first_run = ++runs === 1;
			var array = /** @type {V[]} */ (get(each_array));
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
			var batch = /** @type {Batch} */ (current_batch);
			var defer = should_defer_append() || false;
			for (var index = 0; index < length; index += 1) {
				if (hydrating && node_type(hydrate_node) === 8 && get_node_value(hydrate_node) === "]") {
					anchor = /** @type {Comment} */ (hydrate_node);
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
					if (!first_run) item.e.f |= EFFECT_OFFSCREEN;
					if (defer) batch.unskip_new_effect(item.e);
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
			if (length > keys.size) each_key_duplicate({
				a: "",
				b: "",
				value: ""
			});
			if (hydrating && length > 0) set_hydrate_node(skip_nodes());
			if (!first_run || defer) {
				pending.set(batch, keys);
				if (defer) {
					if (items.size !== keys.size) {
						for (const [key, item] of items) if (!keys.has(key)) batch.skip_effect(item.e);
					}
					batch.oncommit(commit);
					batch.ondiscard(discard);
				} else {
					commit(batch);
					if (batch !== null && batch.has_skipped_branches) {
						for (const key of keys) {
							var selected = items.get(key);
							if (selected !== void 0) batch.unskip_effect(selected.e);
						}
						if (length === 0 && fallback !== null) batch.unskip_effect(fallback);
					}
				}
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
		effect = /** @type {EachItem} */ items.get(key).e;
		if ((effect.f & 268435456) === 0) {
			effect.nodes?.a?.measure();
			(to_animate ??= /* @__PURE__ */ new Set()).add(effect);
		}
	}
	for (i = 0; i < length; i += 1) {
		value = array[i];
		key = get_key(value, i);
		effect = /** @type {EachItem} */ items.get(key).e;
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
		if ((effect.f & 268435456) !== 0) {
			effect.f ^= EFFECT_OFFSCREEN;
			if (is_animated) effect.nodes?.a?.unfix();
			if (effect === current) {
				move(effect, null, anchor);
				resume_effect(effect);
			} else {
				var next = prev ? prev.next : current;
				if (effect === state.effect.last) state.effect.last = effect.prev;
				if (effect.prev) effect.prev.next = effect.next;
				if (effect.next) effect.next.prev = effect.prev;
				link(state, prev, effect);
				link(state, effect, next);
				move(effect, next, anchor);
				resume_effect(effect);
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
		if ((effect.f & 268435456) === 0) matched.push(effect);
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
			if ((current.f & 268443648) === 0 && current !== state.fallback) to_destroy.push(current);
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
	var v = (flags & 1) !== 0 ? (flags & 16) === 0 ? /* @__PURE__ */ mutable_source(value, false, false) : source$1(value) : null;
	var i = (flags & 2) !== 0 ? source$1(index) : null;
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
	var dest = next && (next.f & 268435456) === 0 ? /** @type {EffectNodes} */ next.nodes.start : anchor;
	while (node !== null) {
		var next_node = /** @type {TemplateNode} */ (/* @__PURE__ */ get_next_sibling(node));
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
	/** @type {WeakMap<WeakKey, TemplateNode>} */
	offscreen_anchors = /* @__PURE__ */ new WeakMap();
	dom_weak_key = {};
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/html.js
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/slot.js
var init_slot = __esmMin((() => {
	init_elements();
	init_hydration();
	init_operations();
	init_template();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/svelte-component.js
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
			if (read_hydration_instruction(
				hydration_start_node
				/** @type {TemplateNode} */
			) === "[" !== (component !== null)) {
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/transitions.js
var init_transitions = __esmMin((() => {
	init_effects();
	init_runtime();
	init_render();
	init_constants();
	init_task();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/svelte-element.js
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
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/blocks/svelte-head.js
var init_svelte_head = __esmMin((() => {
	init_hydration();
	init_operations();
	init_effects();
	init_constants();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/css.js
var init_css = __esmMin((() => {
	init_css$1();
	init_effects();
	init_operations();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/actions.js
var init_actions = __esmMin((() => {
	init_constants();
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/attachments.js
/**
* @param {Element} node
* @param {() => (node: Element) => void} get_fn
*/
function attach(node, get_fn) {
	/** @type {false | undefined | ((node: Element) => void)} */
	var fn = void 0;
	/** @type {Effect | null} */
	var e;
	managed(() => {
		if (fn !== (fn = get_fn())) {
			if (e) {
				destroy_effect(e);
				e = null;
			}
			if (fn) e = branch(() => {
				effect(() => /** @type {(node: Element) => void} */ fn(node));
			});
		}
	});
}
var init_attachments = __esmMin((() => {
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/class.js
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
	var prev = /** @type {any} */ dom[CLASS_CACHE];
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
		if (prev_classes == null || is_present !== !!prev_classes[key]) class_list_toggle(
			dom,
			key,
			is_present
			/** @type {HTMLElement} */
		);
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/style.js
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
			if (next[key] == null) style_remove_property(
				dom,
				key
				/** @type {HTMLElement} */
			);
			else style_set_property(
				dom,
				key,
				value,
				priority
				/** @type {HTMLElement} */
			);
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
	var prev = /** @type {any} */ dom[STYLE_CACHE];
	if (hydrating || prev !== value || custom_renderers_flag && current_renderer !== null) {
		var next_style_attr = to_style(value, next_styles);
		if (!hydrating || next_style_attr !== get_attribute(dom, "style")) {
			if (next_style_attr == null) remove_attribute(dom, "style");
			else set_css_text(
				dom,
				next_style_attr
				/** @type {HTMLElement} */
			);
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/select.js
var init_select$1 = __esmMin((() => {
	init_effects();
	init_shared$1();
	init_proxy();
	init_batch();
	init_operations();
	init_state();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/attributes.js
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
	if (attributes.value === (attributes.value = value ?? void 0) || current_renderer == null && typeof value === "string" && 
	/** @type {any} */ element.value === value) return;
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
		if (attribute === "src" || attribute === "srcset" || attribute === "href" && node_name(element) === LINK_TAG) return;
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
	return (
	/** @type {any} */ element[ATTRIBUTES_CACHE] ??= {
		[IS_CUSTOM_ELEMENT]: node_name(element).includes("-"),
		[IS_HTML]: current_renderer == null && element.namespaceURI === "http://www.w3.org/1999/xhtml"
	}) /** @type {Record<string | symbol, unknown>} **/;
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
	/** @type {Map<string, Set<string>>} */
	setters_cache = /* @__PURE__ */ new Map();
	empty_setters = /* @__PURE__ */ new Set();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/customizable-select.js
var init_customizable_select = __esmMin((() => {
	init_hydration();
	init_operations();
	init_reconciler();
	init_attachments();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/window.js
var init_window = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/document.js
var init_document = __esmMin((() => {
	init_shared$1();
	init_window();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/input.js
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/media.js
var init_media = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/navigator.js
var init_navigator = __esmMin((() => {
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/props.js
var init_props$1 = __esmMin((() => {
	init_effects();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/size.js
var init_size = __esmMin((() => {
	init_effects();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/this.js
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
	var component_effect = /** @type {ComponentContext} */ component_context.r;
	var parent = /** @type {Effect} */ (active_effect);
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/elements/bindings/universal.js
var init_universal = __esmMin((() => {
	init_effects();
	init_shared$1();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/legacy/event-modifiers.js
var init_event_modifiers = __esmMin((() => {
	init_effects();
	init_events();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/legacy/lifecycle.js
/**
* Legacy-mode only: Call `onMount` callbacks and set up `beforeUpdate`/`afterUpdate` effects
* @param {boolean} [immutable]
*/
function init(immutable = false) {
	const context = /** @type {ComponentContextLegacy} */ (component_context);
	const callbacks = context.l.u;
	if (!callbacks) return;
	let props = () => deep_read_state(context.s);
	if (immutable) {
		let version = 0;
		let prev = /** @type {Record<string, any>} */ ({});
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
		const fns = untrack(() => callbacks.m.map(run$1));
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dom/legacy/misc.js
var init_misc = __esmMin((() => {
	init_sources();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/store/utils.js
var init_utils = __esmMin((() => {
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/store/shared/index.js
var init_shared = __esmMin((() => {
	init_utils();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/store.js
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
	init_runtime();
	init_effects();
	init_sources();
	/**
	* Whether or not the prop currently being read is a store binding, as in
	* `<Child bind:x={$y} />`. If it is, we treat the prop as mutable even in
	* runes mode, and skip `binding_property_non_reactive` validation
	*/
	is_store_binding = false;
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/reactivity/props.js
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
	var fallback_value = /** @type {V} */ (fallback);
	var fallback_dirty = true;
	var fallback_signal = /** @type {Derived<V> | undefined} */ (void 0);
	var get_fallback = () => {
		if (lazy && runes) {
			fallback_signal ??= /* @__PURE__ */ derived(
				fallback
				/** @type {() => V} */
			);
			return get(fallback_signal);
		}
		if (fallback_dirty) {
			fallback_dirty = false;
			fallback_value = lazy ? untrack(
				fallback
				/** @type {() => V} */
			) /** @type {V} */ : fallback;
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
	if (bindable) [initial_value, is_store_sub] = capture_store_binding(() => /** @type {V} */ (props[key]));
	else initial_value = /** @type {V} */ (props[key]);
	if (initial_value === void 0 && fallback !== void 0) {
		initial_value = get_fallback();
		if (setter) {
			if (runes) props_invalid_value({ key });
			setter(initial_value);
		}
	}
	/** @type {() => V} */
	var getter;
	if (runes) getter = () => {
		var value = /** @type {V} */ (props[key]);
		if (value === void 0) return get_fallback();
		fallback_dirty = true;
		return value;
	};
	else getter = () => {
		var value = /** @type {V} */ (props[key]);
		if (value !== void 0) fallback_value = /** @type {V} */ (void 0);
		return value === void 0 ? fallback_value : value;
	};
	if (runes && (flags & 4) === 0) return getter;
	if (setter) {
		var legacy_parent = props.$$legacy;
		return (function(/** @type {V} */ value, /** @type {boolean} */ mutation) {
			if (arguments.length > 0) {
				if (!runes || !mutation || legacy_parent || is_store_sub)
 /** @type {Function} */ setter(mutation ? getter() : value);
				return value;
			}
			return getter();
		}) /** @type {() => V} */;
	}
	var d = ((flags & 1) !== 0 ? derived : derived_safe_equal)(getter);
	if (bindable) get(d);
	var parent_effect = /** @type {Effect} */ (active_effect);
	return (function(/** @type {any} */ value, /** @type {boolean} */ mutation) {
		if (arguments.length > 0) {
			const new_value = mutation ? get(d) : runes && bindable ? proxy(value) : value;
			set(d, new_value);
			if (fallback_value !== void 0) fallback_value = new_value;
			return value;
		}
		if ((parent_effect.f & 16384) !== 0) return d.v;
		return get(d);
	}) /** @type {() => V} */;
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/validate.js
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
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/dev/console-log.js
var init_console_log = __esmMin((() => {
	init_constants();
	init_runtime();
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/client/index.js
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
	init_shared$1();
	init_size();
	init_this();
	init_universal();
	init_window();
	init_hydration();
	init_event_modifiers();
	init_lifecycle();
	init_misc();
	init_template();
	init_errors$1();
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
	init_utils$2();
	init_flags();
	init_esm_env();
	init_proxy();
	init_custom_element();
	init_operations();
	init_attributes$1();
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
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/version.js
var init_version = __esmMin((() => {}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/disclose-version.js
var init_disclose_version = __esmMin((() => {
	init_version();
	if (typeof window !== "undefined") ((globalThis.__svelte ??= {}).v ??= /* @__PURE__ */ new Set()).add("5");
}));
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/internal/flags/legacy.js
var init_legacy = __esmMin((() => {
	init_flags();
	enable_legacy_mode_flag();
}));
// ../../packages/tern/dist/runtime/state.svelte.js
function setPageSource(fn) {
	source = fn;
}
function cur$1() {
	return source?.() ?? base$1;
}
function setNavigating(n) {
	navigatingState.current = n;
}
/**
* Updates page state for a rendered payload: page's on the web, or a
* native screen's own (target).
*/
function applyPayloadToPage(p, url, state, data, target = base$1) {
	if (p.env) {
		for (const k of Object.keys(env$1)) delete env$1[k];
		Object.assign(env$1, p.env);
	}
	const page = target;
	page.url = url;
	page.params = p.params ?? {};
	page.route = { id: p.route ?? null };
	page.status = p.status;
	page.error = p.type === "error" ? p.error ?? { message: "Error" } : null;
	page.data = data[data.length - 1] ?? {};
	page.state = state;
	page.form = p.hasForm ? p.form ?? null : null;
	page.stale = p.cached != null;
	page.cachedAt = p.cached != null ? new Date(p.cached) : null;
}
var PageState, base$1, source, page$1, NavigatingState, navigatingState, env$1;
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
	base$1 = new PageState();
	source = null;
	page$1 = {
		get url() {
			return cur$1().url;
		},
		set url(v) {
			cur$1().url = v;
		},
		get params() {
			return cur$1().params;
		},
		set params(v) {
			cur$1().params = v;
		},
		get route() {
			return cur$1().route;
		},
		set route(v) {
			cur$1().route = v;
		},
		get status() {
			return cur$1().status;
		},
		set status(v) {
			cur$1().status = v;
		},
		get error() {
			return cur$1().error;
		},
		set error(v) {
			cur$1().error = v;
		},
		get data() {
			return cur$1().data;
		},
		set data(v) {
			cur$1().data = v;
		},
		get form() {
			return cur$1().form;
		},
		set form(v) {
			cur$1().form = v;
		},
		get state() {
			return cur$1().state;
		},
		set state(v) {
			cur$1().state = v;
		},
		get stale() {
			return cur$1().stale;
		},
		set stale(v) {
			cur$1().stale = v;
		},
		get cachedAt() {
			return cur$1().cachedAt;
		},
		set cachedAt(v) {
			cur$1().cachedAt = v;
		}
	};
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
	/**
	* The server's PUBLIC_ environment variables, read when it started:
	*
	* ```js
	* import { env } from '@ternkit/tern';
	* fetch(`${env.PUBLIC_API_URL}/status`);
	* ```
	*
	* Only variables whose names start with PUBLIC_ are sent to the browser.
	*/
	env$1 = {};
}));
// ../../packages/tern/dist/runtime/DefaultError.svelte
function DefaultError($$anchor, $$props) {
	if (is_crossing(renderer)) return cross(renderer, $$anchor, ($$anchor) => DefaultError($$anchor, $$props));
	var $$previous_renderer = push_renderer(renderer);
	try {
		push($$props, false);
		init();
		var main = root$9();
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
var root$9;
var init_DefaultError = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_legacy();
	init_each();
	init_state_svelte();
	root$9 = /* @__PURE__ */ from_tree([[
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
		untrack(() => $$props.register)?.();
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
		var fragment = root_1$5();
		var node = first_child(fragment);
		var consequent = ($$anchor) => {
			var p = root$8();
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
var root$8, root_1$5;
var init_Screen = __esmMin((() => {
	init_renderer();
	init_custom_renderer$1();
	init_disclose_version();
	init_each();
	init_index_client();
	init_Root();
	root$8 = /* @__PURE__ */ from_tree([[
		"p",
		{
			class: "tern-offline svelte-hlhfmx",
			role: "status"
		},
		" "
	]]);
	root_1$5 = /* @__PURE__ */ from_tree([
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
// ../../packages/tern/dist/server/intl-data.js
var CURRENCY_DIGITS, LOCALE_DATA;
var init_intl_data = __esmMin((() => {
	/** The currencies whose amounts have other than two fraction digits. */
	CURRENCY_DIGITS = {
		"JPY": 0,
		"KRW": 0
	};
	/** Each locale's data as JSON, with its parent (`p`) when it holds only what differs. */
	LOCALE_DATA = {
		"en": "{\"n\":{\"dec\":\".\",\"grp\":\",\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#%\",\"-#%\"],\"c\":[\"¤#\",\"-¤#\"],\"sym\":{\"USD\":\"$\",\"EUR\":\"€\",\"GBP\":\"£\",\"JPY\":\"¥\",\"CAD\":\"CA$\",\"AUD\":\"A$\",\"CNY\":\"CN¥\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"MX$\",\"KRW\":\"₩\"},\"nsym\":{\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,[3,{\"other\":\"#K\"}],[3,{\"other\":\"#K\"}],[3,{\"other\":\"#K\"}],[6,{\"other\":\"#M\"}],[6,{\"other\":\"#M\"}],[6,{\"other\":\"#M\"}],[9,{\"other\":\"#B\"}],[9,{\"other\":\"#B\"}],[9,{\"other\":\"#B\"}],[12,{\"other\":\"#T\"}],[12,{\"other\":\"#T\"}],[12,{\"other\":\"#T\"}]],\"l\":[0,0,0,[3,{\"other\":\"# thousand\"}],[3,{\"other\":\"# thousand\"}],[3,{\"other\":\"# thousand\"}],[6,{\"other\":\"# million\"}],[6,{\"other\":\"# million\"}],[6,{\"other\":\"# million\"}],[9,{\"other\":\"# billion\"}],[9,{\"other\":\"# billion\"}],[9,{\"other\":\"# billion\"}],[12,{\"other\":\"# trillion\"}],[12,{\"other\":\"# trillion\"}],[12,{\"other\":\"# trillion\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"Coordinated Universal Time\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"January\",\"February\",\"March\",\"April\",\"May\",\"June\",\"July\",\"August\",\"September\",\"October\",\"November\",\"December\"],\"s\":[\"Jan\",\"Feb\",\"Mar\",\"Apr\",\"May\",\"Jun\",\"Jul\",\"Aug\",\"Sep\",\"Oct\",\"Nov\",\"Dec\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"Sunday\",\"Monday\",\"Tuesday\",\"Wednesday\",\"Thursday\",\"Friday\",\"Saturday\"],\"s\":[\"Sun\",\"Mon\",\"Tue\",\"Wed\",\"Thu\",\"Fri\",\"Sat\"],\"n\":[\"S\",\"M\",\"T\",\"W\",\"T\",\"F\",\"S\"]},\"am\":\"AM\",\"pm\":\"PM\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"hm\":\"{EEEE} {0}\",\"Hm\":\"{EEEE} {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"hm\":\"{EEE} {0}\",\"Hm\":\"{EEE} {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE} {0}\",\"Hm\":\"{EEEEE} {0}\"}],\"wx\":{\"73\":\"{EEEE}, {h}:{mm} {a} {z}\",\"75\":\"{EEEE}, {h}:{mm} {a} {z}\",\"77\":\"{EEEE}, {HH}:{mm} {z}\",\"79\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"81\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"83\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"85\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"87\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"89\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"91\":\"{EEEE}, {h}:{mm} {a} {z}\",\"93\":\"{EEEE}, {h}:{mm} {a} {z}\",\"95\":\"{EEEE}, {HH}:{mm} {z}\",\"97\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"99\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"101\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"103\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"105\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"107\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"127\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"129\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"131\":\"{EEEE}, {HH}:{mm} {z}\",\"133\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"135\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"137\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"139\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"141\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"143\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"145\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"147\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"149\":\"{EEEE}, {HH}:{mm} {z}\",\"151\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"153\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"155\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"157\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"159\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"161\":\"{EEEE}, {HH}:{mm}:{ss} {z}\",\"235\":\"{EEE}, {h}:{mm} {a} {z}\",\"237\":\"{EEE}, {h}:{mm} {a} {z}\",\"239\":\"{EEE}, {HH}:{mm} {z}\",\"241\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"243\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"245\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"247\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"249\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"251\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"253\":\"{EEE}, {h}:{mm} {a} {z}\",\"255\":\"{EEE}, {h}:{mm} {a} {z}\",\"257\":\"{EEE}, {HH}:{mm} {z}\",\"259\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"261\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"263\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"265\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"267\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"269\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"289\":\"{EEE}, {hh}:{mm} {a} {z}\",\"291\":\"{EEE}, {hh}:{mm} {a} {z}\",\"293\":\"{EEE}, {HH}:{mm} {z}\",\"295\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"297\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"299\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"301\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"303\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"305\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"307\":\"{EEE}, {hh}:{mm} {a} {z}\",\"309\":\"{EEE}, {hh}:{mm} {a} {z}\",\"311\":\"{EEE}, {HH}:{mm} {z}\",\"313\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"315\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"317\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"319\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"321\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"323\":\"{EEE}, {HH}:{mm}:{ss} {z}\",\"397\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"399\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"401\":\"{EEEEE}, {HH}:{mm} {z}\",\"403\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"405\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"407\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"409\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"411\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"413\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"415\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"417\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"419\":\"{EEEEE}, {HH}:{mm} {z}\",\"421\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"423\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"425\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"427\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"429\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"431\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"451\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"453\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"455\":\"{EEEEE}, {HH}:{mm} {z}\",\"457\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"459\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"461\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"463\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"465\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"467\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"469\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"471\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"473\":\"{EEEEE}, {HH}:{mm} {z}\",\"475\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"477\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"479\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\",\"481\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"483\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"485\":\"{EEEEE}, {HH}:{mm}:{ss} {z}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{M}/{d}\",\"{M}/{dd}\",\"{MM}\",\"{MM}/{d}\",\"{MM}/{dd}\",\"{MMMM}\",\"{MMMM} {d}\",\"{MMMM} {dd}\",\"{MMM}\",\"{MMM} {d}\",\"{MMM} {dd}\",\"{MMMMM}\",\"{MMMMM} {d}\",\"{MMMMM} {dd}\",\"{y}\",\"{y} (day: {d})\",\"{y} (day: {dd})\",\"{M}/{y}\",\"{M}/{d}/{y}\",\"{M}/{dd}/{y}\",\"{MM}/{y}\",\"{MM}/{d}/{y}\",\"{MM}/{dd}/{y}\",\"{MMMM} {y}\",\"{MMMM} {d}, {y}\",\"{MMMM} {dd}, {y}\",\"{MMM} {y}\",\"{MMM} {d}, {y}\",\"{MMM} {dd}, {y}\",\"{MMMMM} {y}\",\"{MMMMM} {d}, {y}\",\"{MMMMM} {dd}, {y}\",\"{yy}\",\"{d} {yy}\",\"{yy} (day: {dd})\",\"{M}/{yy}\",\"{M}/{d}/{yy}\",\"{M}/{dd}/{yy}\",\"{MM}/{yy}\",\"{MM}/{d}/{yy}\",\"{MM}/{dd}/{yy}\",\"{MMMM} {yy}\",\"{MMMM} {d}, {yy}\",\"{MMMM} {dd}, {yy}\",\"{MMM} {yy}\",\"{MMM} {d}, {yy}\",\"{MMM} {dd}, {yy}\",\"{MMMMM} {yy}\",\"{MMMMM} {d}, {yy}\",\"{MMMMM} {dd}, {yy}\",\"{EEEE}\",\"{d} {EEEE}\",\"{dd} {EEEE}\",\"{M} {EEEE}\",\"{EEEE}, {M}/{d}\",\"{EEEE}, {M}/{dd}\",\"{MM} {EEEE}\",\"{EEEE}, {MM}/{d}\",\"{EEEE}, {MM}/{dd}\",\"{MMMM} {EEEE}\",\"{EEEE}, {MMMM} {d}\",\"{EEEE}, {MMMM} {dd}\",\"{MMM} {EEEE}\",\"{EEEE}, {MMM} {d}\",\"{EEEE}, {MMM} {dd}\",\"{EEEE} (month: {MMMMM})\",\"{EEEE}, {MMMMM} {d}\",\"{EEEE}, {MMMMM} {dd}\",\"{y} {EEEE}\",\"{d} {EEEE} {y}\",\"{dd} {EEEE} {y}\",\"{M}/{y} {EEEE}\",\"{EEEE}, {M}/{d}/{y}\",\"{EEEE}, {M}/{dd}/{y}\",\"{MM}/{y} {EEEE}\",\"{EEEE}, {MM}/{d}/{y}\",\"{EEEE}, {MM}/{dd}/{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE}, {MMMM} {d}, {y}\",\"{EEEE}, {MMMM} {dd}, {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE}, {MMM} {d}, {y}\",\"{EEEE}, {MMM} {dd}, {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE}, {MMMMM} {d}, {y}\",\"{EEEE}, {MMMMM} {dd}, {y}\",\"{yy} {EEEE}\",\"{d} {EEEE} {yy}\",\"{dd} {EEEE} {yy}\",\"{M}/{yy} {EEEE}\",\"{EEEE}, {M}/{d}/{yy}\",\"{EEEE}, {M}/{dd}/{yy}\",\"{MM}/{yy} {EEEE}\",\"{EEEE}, {MM}/{d}/{yy}\",\"{EEEE}, {MM}/{dd}/{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE}, {MMMM} {d}, {yy}\",\"{EEEE}, {MMMM} {dd}, {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE}, {MMM} {d}, {yy}\",\"{EEEE}, {MMM} {dd}, {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE}, {MMMMM} {d}, {yy}\",\"{EEEE}, {MMMMM} {dd}, {yy}\",\"{EEE}\",\"{d} {EEE}\",\"{dd} {EEE}\",\"{M} {EEE}\",\"{EEE}, {M}/{d}\",\"{EEE}, {M}/{dd}\",\"{EEE} (month: {MM})\",\"{EEE}, {MM}/{d}\",\"{EEE}, {MM}/{dd}\",\"{EEE} (month: {MMMM})\",\"{EEE}, {MMMM} {d}\",\"{EEE}, {MMMM} {dd}\",\"{MMM} {EEE}\",\"{EEE}, {MMM} {d}\",\"{EEE}, {MMM} {dd}\",\"{EEE} (month: {MMMMM})\",\"{EEE}, {MMMMM} {d}\",\"{EEE}, {MMMMM} {dd}\",\"{y} {EEE}\",\"{d} {EEE} {y}\",\"{dd} {EEE} {y}\",\"{M}/{y} {EEE}\",\"{EEE}, {M}/{d}/{y}\",\"{EEE}, {M}/{dd}/{y}\",\"{MM}/{y} {EEE}\",\"{EEE}, {MM}/{d}/{y}\",\"{EEE}, {MM}/{dd}/{y}\",\"{MMMM} {y} {EEE}\",\"{EEE}, {MMMM} {d}, {y}\",\"{EEE}, {MMMM} {dd}, {y}\",\"{MMM} {y} {EEE}\",\"{EEE}, {MMM} {d}, {y}\",\"{EEE}, {MMM} {dd}, {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE}, {MMMMM} {d}, {y}\",\"{EEE}, {MMMMM} {dd}, {y}\",\"{EEE} {yy}\",\"{d} {EEE} {yy}\",\"{dd} {EEE} {yy}\",\"{M}/{yy} {EEE}\",\"{EEE}, {M}/{d}/{yy}\",\"{EEE}, {M}/{dd}/{yy}\",\"{MM}/{yy} {EEE}\",\"{EEE}, {MM}/{d}/{yy}\",\"{EEE}, {MM}/{dd}/{yy}\",\"{MMMM} {yy} {EEE}\",\"{EEE}, {MMMM} {d}, {yy}\",\"{EEE}, {MMMM} {dd}, {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE}, {MMM} {d}, {yy}\",\"{EEE}, {MMM} {dd}, {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE}, {MMMMM} {d}, {yy}\",\"{EEE}, {MMMMM} {dd}, {yy}\",\"{EEEEE}\",\"{d} {EEEEE}\",\"{dd} {EEEEE}\",\"{M} {EEEEE}\",\"{EEEEE}, {M}/{d}\",\"{EEEEE}, {M}/{dd}\",\"{MM} {EEEEE}\",\"{EEEEE}, {MM}/{d}\",\"{EEEEE}, {MM}/{dd}\",\"{MMMM} {EEEEE}\",\"{EEEEE}, {MMMM} {d}\",\"{EEEEE}, {MMMM} {dd}\",\"{MMM} {EEEEE}\",\"{EEEEE}, {MMM} {d}\",\"{EEEEE}, {MMM} {dd}\",\"{MMMMM} {EEEEE}\",\"{EEEEE}, {MMMMM} {d}\",\"{EEEEE}, {MMMMM} {dd}\",\"{y} {EEEEE}\",\"{d} {EEEEE} {y}\",\"{dd} {EEEEE} {y}\",\"{M}/{y} {EEEEE}\",\"{EEEEE}, {M}/{d}/{y}\",\"{EEEEE}, {M}/{dd}/{y}\",\"{MM}/{y} {EEEEE}\",\"{EEEEE}, {MM}/{d}/{y}\",\"{EEEEE}, {MM}/{dd}/{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE}, {MMMM} {d}, {y}\",\"{EEEEE}, {MMMM} {dd}, {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE}, {MMM} {d}, {y}\",\"{EEEEE}, {MMM} {dd}, {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE}, {MMMMM} {d}, {y}\",\"{EEEEE}, {MMMMM} {dd}, {y}\",\"{yy} {EEEEE}\",\"{d} {EEEEE} {yy}\",\"{dd} {EEEEE} {yy}\",\"{M}/{yy} {EEEEE}\",\"{EEEEE}, {M}/{d}/{yy}\",\"{EEEEE}, {M}/{dd}/{yy}\",\"{MM}/{yy} {EEEEE}\",\"{EEEEE}, {MM}/{d}/{yy}\",\"{EEEEE}, {MM}/{dd}/{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE}, {MMMM} {d}, {yy}\",\"{EEEEE}, {MMMM} {dd}, {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE}, {MMM} {d}, {yy}\",\"{EEEEE}, {MMM} {dd}, {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE}, {MMMMM} {d}, {yy}\",\"{EEEEE}, {MMMMM} {dd}, {yy}\"],\"i\":\"2AAABACADAEAFAGAHAIAJAKALAMANAOAPAQARASATAUAVAWAXAYAZAaAbAcAdAeAfAgAhAiAjAkAlAmAnAoApAqArAsAtAuAvAwAxAyAzA0A1A2A3A4A5A6A7A8A9A+A/BABBBCBDBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBTBUBVBWBXBYBZBaBbBcBdBeBfBgBhBiBjBkBlBmBnBoBpBqBrBsBtBuBvBwBxByBzB0B1B2B3B4B5B6B7B8B9B+B/CACBCCCDCECFCGCHCICJCKCLCMCNCOCPCQCRCSCTCUCVCWCXCYCZCaCbCcCdCeCfCgChCiCjCkClCmCnCoCpCqCrCsCtCuCvCwCxCyCzC0C1C2C3C4C5C6C7C8C9C+C/DADBDCDDDEDFDGDHDIDJDKDLDMDNDODPDQDRDSDTDUDVDWDX\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH}\",\"{HH} {z}\",\"{h} {a} (second: {s})\",\"{HH} (second: {s})\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}:{ss} {z}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{hh} {a} (second: {s})\",\"{s} (hour: {HH})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJIJKLMMMMNNMMMMNNOPOPQRSTSTUVSTSTUVOPOPQRSTSTUVSTSTUVWXWXKLYYYYZZYYYYNNababQRcdcdUVcdcdUVababQRcdcdUVcdcdUV\"},\"g\":[\"{1}, {0}\",\"{1} at {0}\",\"{1} {0}\"],\"gi\":\"-00000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000\",\"ds\":[\"{EEEE}, {MMMM} {d}, {y}\",\"{MMMM} {d}, {y}\",\"{MMM} {d}, {y}\",\"{M}/{d}/{yy}\"],\"ts\":[\"{h}:{mm}:{ss} {a} {zzzz}\",\"{h}:{mm}:{ss} {a} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm} {a}\"],\"sg\":[\"{1} at {0}\",\"{1} at {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"in {0} year\",\"other\":\"in {0} years\"},\"p\":{\"one\":\"{0} year ago\",\"other\":\"{0} years ago\"},\"a\":{\"0\":\"this year\",\"1\":\"next year\",\"-1\":\"last year\"}},\"quarter\":{\"f\":{\"one\":\"in {0} quarter\",\"other\":\"in {0} quarters\"},\"p\":{\"one\":\"{0} quarter ago\",\"other\":\"{0} quarters ago\"},\"a\":{\"0\":\"this quarter\",\"1\":\"next quarter\",\"-1\":\"last quarter\"}},\"month\":{\"f\":{\"one\":\"in {0} month\",\"other\":\"in {0} months\"},\"p\":{\"one\":\"{0} month ago\",\"other\":\"{0} months ago\"},\"a\":{\"0\":\"this month\",\"1\":\"next month\",\"-1\":\"last month\"}},\"week\":{\"f\":{\"one\":\"in {0} week\",\"other\":\"in {0} weeks\"},\"p\":{\"one\":\"{0} week ago\",\"other\":\"{0} weeks ago\"},\"a\":{\"0\":\"this week\",\"1\":\"next week\",\"-1\":\"last week\"}},\"day\":{\"f\":{\"one\":\"in {0} day\",\"other\":\"in {0} days\"},\"p\":{\"one\":\"{0} day ago\",\"other\":\"{0} days ago\"},\"a\":{\"0\":\"today\",\"1\":\"tomorrow\",\"-1\":\"yesterday\"}},\"hour\":{\"f\":{\"one\":\"in {0} hour\",\"other\":\"in {0} hours\"},\"p\":{\"one\":\"{0} hour ago\",\"other\":\"{0} hours ago\"},\"a\":{\"0\":\"this hour\"}},\"minute\":{\"f\":{\"one\":\"in {0} minute\",\"other\":\"in {0} minutes\"},\"p\":{\"one\":\"{0} minute ago\",\"other\":\"{0} minutes ago\"},\"a\":{\"0\":\"this minute\"}},\"second\":{\"f\":{\"one\":\"in {0} second\",\"other\":\"in {0} seconds\"},\"p\":{\"one\":\"{0} second ago\",\"other\":\"{0} seconds ago\"},\"a\":{\"0\":\"now\"}}},\"s\":{\"year\":{\"f\":{\"other\":\"in {0} yr.\"},\"p\":{\"other\":\"{0} yr. ago\"},\"a\":{\"0\":\"this yr.\",\"1\":\"next yr.\",\"-1\":\"last yr.\"}},\"quarter\":{\"f\":{\"one\":\"in {0} qtr.\",\"other\":\"in {0} qtrs.\"},\"p\":{\"one\":\"{0} qtr. ago\",\"other\":\"{0} qtrs. ago\"},\"a\":{\"0\":\"this qtr.\",\"1\":\"next qtr.\",\"-1\":\"last qtr.\"}},\"month\":{\"f\":{\"other\":\"in {0} mo.\"},\"p\":{\"other\":\"{0} mo. ago\"},\"a\":{\"0\":\"this mo.\",\"1\":\"next mo.\",\"-1\":\"last mo.\"}},\"week\":{\"f\":{\"other\":\"in {0} wk.\"},\"p\":{\"other\":\"{0} wk. ago\"},\"a\":{\"0\":\"this wk.\",\"1\":\"next wk.\",\"-1\":\"last wk.\"}},\"day\":{\"f\":{\"one\":\"in {0} day\",\"other\":\"in {0} days\"},\"p\":{\"one\":\"{0} day ago\",\"other\":\"{0} days ago\"},\"a\":{\"0\":\"today\",\"1\":\"tomorrow\",\"-1\":\"yesterday\"}},\"hour\":{\"f\":{\"other\":\"in {0} hr.\"},\"p\":{\"other\":\"{0} hr. ago\"},\"a\":{\"0\":\"this hour\"}},\"minute\":{\"f\":{\"other\":\"in {0} min.\"},\"p\":{\"other\":\"{0} min. ago\"},\"a\":{\"0\":\"this minute\"}},\"second\":{\"f\":{\"other\":\"in {0} sec.\"},\"p\":{\"other\":\"{0} sec. ago\"},\"a\":{\"0\":\"now\"}}},\"n\":{\"year\":{\"f\":{\"other\":\"in {0}y\"},\"p\":{\"other\":\"{0}y ago\"},\"a\":{\"0\":\"this yr.\",\"1\":\"next yr.\",\"-1\":\"last yr.\"}},\"quarter\":{\"f\":{\"other\":\"in {0}q\"},\"p\":{\"other\":\"{0}q ago\"},\"a\":{\"0\":\"this qtr.\",\"1\":\"next qtr.\",\"-1\":\"last qtr.\"}},\"month\":{\"f\":{\"other\":\"in {0}mo\"},\"p\":{\"other\":\"{0}mo ago\"},\"a\":{\"0\":\"this mo.\",\"1\":\"next mo.\",\"-1\":\"last mo.\"}},\"week\":{\"f\":{\"other\":\"in {0}w\"},\"p\":{\"other\":\"{0}w ago\"},\"a\":{\"0\":\"this wk.\",\"1\":\"next wk.\",\"-1\":\"last wk.\"}},\"day\":{\"f\":{\"other\":\"in {0}d\"},\"p\":{\"other\":\"{0}d ago\"},\"a\":{\"0\":\"today\",\"1\":\"tomorrow\",\"-1\":\"yesterday\"}},\"hour\":{\"f\":{\"other\":\"in {0}h\"},\"p\":{\"other\":\"{0}h ago\"},\"a\":{\"0\":\"this hour\"}},\"minute\":{\"f\":{\"other\":\"in {0}m\"},\"p\":{\"other\":\"{0}m ago\"},\"a\":{\"0\":\"this minute\"}},\"second\":{\"f\":{\"other\":\"in {0}s\"},\"p\":{\"other\":\"{0}s ago\"},\"a\":{\"0\":\"now\"}}}},\"l\":{\"cl\":[\" and \",\", \",\", \",\", and \"],\"cs\":[\" & \",\", \",\", \",\", & \"],\"cn\":[\", \",\", \",\", \",\", \"],\"dl\":[\" or \",\", \",\", \",\", or \"],\"ds\":[\" or \",\", \",\", \",\", or \"],\"dn\":[\" or \",\", \",\", \",\", or \"],\"ul\":[\", \",\", \",\", \",\", \"],\"us\":[\", \",\", \",\", \",\", \"],\"un\":[\" \",\" \",\" \",\" \"]}}",
		"en-GB": "{\"p\":\"en\",\"n\":{\"sym\":{\"USD\":\"US$\",\"JPY\":\"JP¥\"},\"nsym\":{\"USD\":\"$\",\"JPY\":\"¥\"}},\"d\":{\"M\":{\"s\":[\"Jan\",\"Feb\",\"Mar\",\"Apr\",\"May\",\"Jun\",\"Jul\",\"Aug\",\"Sept\",\"Oct\",\"Nov\",\"Dec\"]},\"am\":\"am\",\"pm\":\"pm\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE} {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"Hm\":\"{EEE}, {0}\",\"hm\":\"{EEE} {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE} {0}\"}],\"wx\":{\"72\":\"{EEEE} {HH}:{mm}\",\"73\":null,\"76\":\"{EEEE} {HH}:{mm}\",\"77\":null,\"78\":\"{EEEE} {HH}:{mm}:{ss}\",\"79\":null,\"82\":\"{EEEE} {HH}:{mm}:{ss}\",\"83\":null,\"84\":\"{EEEE} {HH}:{mm}:{ss}\",\"85\":null,\"88\":\"{EEEE} {HH}:{mm}:{ss}\",\"89\":null,\"90\":\"{EEEE} {HH}:{mm}\",\"91\":null,\"94\":\"{EEEE} {HH}:{mm}\",\"95\":null,\"96\":\"{EEEE} {HH}:{mm}:{ss}\",\"97\":null,\"100\":\"{EEEE} {HH}:{mm}:{ss}\",\"101\":null,\"102\":\"{EEEE} {HH}:{mm}:{ss}\",\"103\":null,\"106\":\"{EEEE} {HH}:{mm}:{ss}\",\"107\":null,\"126\":\"{EEEE} {HH}:{mm}\",\"127\":null,\"130\":\"{EEEE} {HH}:{mm}\",\"131\":null,\"132\":\"{EEEE} {HH}:{mm}:{ss}\",\"133\":null,\"136\":\"{EEEE} {HH}:{mm}:{ss}\",\"137\":null,\"138\":\"{EEEE} {HH}:{mm}:{ss}\",\"139\":null,\"142\":\"{EEEE} {HH}:{mm}:{ss}\",\"143\":null,\"144\":\"{EEEE} {HH}:{mm}\",\"145\":null,\"148\":\"{EEEE} {HH}:{mm}\",\"149\":null,\"150\":\"{EEEE} {HH}:{mm}:{ss}\",\"151\":null,\"154\":\"{EEEE} {HH}:{mm}:{ss}\",\"155\":null,\"156\":\"{EEEE} {HH}:{mm}:{ss}\",\"157\":null,\"160\":\"{EEEE} {HH}:{mm}:{ss}\",\"161\":null,\"234\":\"{EEE} {HH}:{mm}\",\"235\":null,\"238\":\"{EEE} {HH}:{mm}\",\"239\":null,\"240\":\"{EEE} {HH}:{mm}:{ss}\",\"241\":null,\"244\":\"{EEE} {HH}:{mm}:{ss}\",\"245\":null,\"246\":\"{EEE} {HH}:{mm}:{ss}\",\"247\":null,\"250\":\"{EEE} {HH}:{mm}:{ss}\",\"251\":null,\"252\":\"{EEE} {HH}:{mm}\",\"253\":null,\"256\":\"{EEE} {HH}:{mm}\",\"257\":null,\"258\":\"{EEE} {HH}:{mm}:{ss}\",\"259\":null,\"262\":\"{EEE} {HH}:{mm}:{ss}\",\"263\":null,\"264\":\"{EEE} {HH}:{mm}:{ss}\",\"265\":null,\"268\":\"{EEE} {HH}:{mm}:{ss}\",\"269\":null,\"288\":\"{EEE} {HH}:{mm}\",\"289\":null,\"292\":\"{EEE} {HH}:{mm}\",\"293\":null,\"294\":\"{EEE} {HH}:{mm}:{ss}\",\"295\":null,\"298\":\"{EEE} {HH}:{mm}:{ss}\",\"299\":null,\"300\":\"{EEE} {HH}:{mm}:{ss}\",\"301\":null,\"304\":\"{EEE} {HH}:{mm}:{ss}\",\"305\":null,\"306\":\"{EEE} {HH}:{mm}\",\"307\":null,\"310\":\"{EEE} {HH}:{mm}\",\"311\":null,\"312\":\"{EEE} {HH}:{mm}:{ss}\",\"313\":null,\"316\":\"{EEE} {HH}:{mm}:{ss}\",\"317\":null,\"318\":\"{EEE} {HH}:{mm}:{ss}\",\"319\":null,\"322\":\"{EEE} {HH}:{mm}:{ss}\",\"323\":null,\"396\":\"{EEEEE} {HH}:{mm}\",\"397\":null,\"400\":\"{EEEEE} {HH}:{mm}\",\"401\":null,\"402\":\"{EEEEE} {HH}:{mm}:{ss}\",\"403\":null,\"406\":\"{EEEEE} {HH}:{mm}:{ss}\",\"407\":null,\"408\":\"{EEEEE} {HH}:{mm}:{ss}\",\"409\":null,\"412\":\"{EEEEE} {HH}:{mm}:{ss}\",\"413\":null,\"414\":\"{EEEEE} {HH}:{mm}\",\"415\":null,\"418\":\"{EEEEE} {HH}:{mm}\",\"419\":null,\"420\":\"{EEEEE} {HH}:{mm}:{ss}\",\"421\":null,\"424\":\"{EEEEE} {HH}:{mm}:{ss}\",\"425\":null,\"426\":\"{EEEEE} {HH}:{mm}:{ss}\",\"427\":null,\"430\":\"{EEEEE} {HH}:{mm}:{ss}\",\"431\":null,\"450\":\"{EEEEE} {HH}:{mm}\",\"451\":null,\"454\":\"{EEEEE} {HH}:{mm}\",\"455\":null,\"456\":\"{EEEEE} {HH}:{mm}:{ss}\",\"457\":null,\"460\":\"{EEEEE} {HH}:{mm}:{ss}\",\"461\":null,\"462\":\"{EEEEE} {HH}:{mm}:{ss}\",\"463\":null,\"466\":\"{EEEEE} {HH}:{mm}:{ss}\",\"467\":null,\"468\":\"{EEEEE} {HH}:{mm}\",\"469\":null,\"472\":\"{EEEEE} {HH}:{mm}\",\"473\":null,\"474\":\"{EEEEE} {HH}:{mm}:{ss}\",\"475\":null,\"478\":\"{EEEEE} {HH}:{mm}:{ss}\",\"479\":null,\"480\":\"{EEEEE} {HH}:{mm}:{ss}\",\"481\":null,\"484\":\"{EEEEE} {HH}:{mm}:{ss}\",\"485\":null},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{dd}/{MM}\",\"{dd}/{M}\",\"{MM}\",\"{d}/{MM}\",\"{MMMM}\",\"{d} {MMMM}\",\"{dd} {MMMM}\",\"{MMM}\",\"{d} {MMM}\",\"{dd} {MMM}\",\"{MMMMM}\",\"{d} {MMMMM}\",\"{dd} {MMMMM}\",\"{y}\",\"{y} (day: {d})\",\"{y} (day: {dd})\",\"{MM}/{y}\",\"{dd}/{MM}/{y}\",\"{dd}/{M}/{y}\",\"{d}/{MM}/{y}\",\"{MMMM} {y}\",\"{d} {MMMM} {y}\",\"{dd} {MMMM} {y}\",\"{MMM} {y}\",\"{d} {MMM} {y}\",\"{dd} {MMM} {y}\",\"{MMMMM} {y}\",\"{d} {MMMMM} {y}\",\"{dd} {MMMMM} {y}\",\"{yy}\",\"{d} {yy}\",\"{yy} (day: {dd})\",\"{MM}/{yy}\",\"{dd}/{MM}/{yy}\",\"{dd}/{M}/{yy}\",\"{d}/{MM}/{yy}\",\"{MMMM} {yy}\",\"{d} {MMMM} {yy}\",\"{dd} {MMMM} {yy}\",\"{MMM} {yy}\",\"{d} {MMM} {yy}\",\"{dd} {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d} {MMMMM} {yy}\",\"{dd} {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE} {d}\",\"{EEEE} {dd}\",\"{M} {EEEE}\",\"{EEEE} {dd}/{MM}\",\"{MM} {EEEE}\",\"{MMMM} {EEEE}\",\"{EEEE} {d} {MMMM}\",\"{EEEE} {dd} {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE} {d} {MMM}\",\"{EEEE} {dd} {MMM}\",\"{EEEE} (month: {MMMMM})\",\"{EEEE} {d} {MMMMM}\",\"{EEEE} {dd} {MMMMM}\",\"{y} {EEEE}\",\"{EEEE} {d} {y}\",\"{EEEE} {dd} {y}\",\"{MM}/{y} {EEEE}\",\"{EEEE}, {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE}, {d} {MMMM} {y}\",\"{EEEE}, {dd} {MMMM} {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE}, {d} {MMM} {y}\",\"{EEEE}, {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE}, {d} {MMMMM} {y}\",\"{EEEE}, {dd} {MMMMM} {y}\",\"{yy} {EEEE}\",\"{EEEE} {d} {yy}\",\"{EEEE} {dd} {yy}\",\"{MM}/{yy} {EEEE}\",\"{EEEE}, {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE}, {d} {MMMM} {yy}\",\"{EEEE}, {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE}, {d} {MMM} {yy}\",\"{EEEE}, {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE}, {d} {MMMMM} {yy}\",\"{EEEE}, {dd} {MMMMM} {yy}\",\"{EEE}\",\"{EEE} {d}\",\"{EEE} {dd}\",\"{M} {EEE}\",\"{EEE} {dd}/{MM}\",\"{EEE} (month: {MM})\",\"{EEE} (month: {MMMM})\",\"{EEE} {d} {MMMM}\",\"{EEE} {dd} {MMMM}\",\"{MMM} {EEE}\",\"{EEE} {d} {MMM}\",\"{EEE} {dd} {MMM}\",\"{EEE} (month: {MMMMM})\",\"{EEE} {d} {MMMMM}\",\"{EEE} {dd} {MMMMM}\",\"{y} {EEE}\",\"{EEE} {d} {y}\",\"{EEE} {dd} {y}\",\"{MM}/{y} {EEE}\",\"{EEE}, {dd}/{MM}/{y}\",\"{MMMM} {y} {EEE}\",\"{EEE}, {d} {MMMM} {y}\",\"{EEE}, {dd} {MMMM} {y}\",\"{MMM} {y} {EEE}\",\"{EEE}, {d} {MMM} {y}\",\"{EEE}, {dd} {MMM} {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE}, {d} {MMMMM} {y}\",\"{EEE}, {dd} {MMMMM} {y}\",\"{EEE} {yy}\",\"{EEE} {d} {yy}\",\"{EEE} {dd} {yy}\",\"{MM}/{yy} {EEE}\",\"{EEE}, {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEE}\",\"{EEE}, {d} {MMMM} {yy}\",\"{EEE}, {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE}, {d} {MMM} {yy}\",\"{EEE}, {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE}, {d} {MMMMM} {yy}\",\"{EEE}, {dd} {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE} {d}\",\"{EEEEE} {dd}\",\"{M} {EEEEE}\",\"{EEEEE} {dd}/{MM}\",\"{MM} {EEEEE}\",\"{MMMM} {EEEEE}\",\"{EEEEE} {d} {MMMM}\",\"{EEEEE} {dd} {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE} {d} {MMM}\",\"{EEEEE} {dd} {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE} {d} {MMMMM}\",\"{EEEEE} {dd} {MMMMM}\",\"{y} {EEEEE}\",\"{EEEEE} {d} {y}\",\"{EEEEE} {dd} {y}\",\"{MM}/{y} {EEEEE}\",\"{EEEEE}, {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE}, {d} {MMMM} {y}\",\"{EEEEE}, {dd} {MMMM} {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE}, {d} {MMM} {y}\",\"{EEEEE}, {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE}, {d} {MMMMM} {y}\",\"{EEEEE}, {dd} {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{EEEEE} {d} {yy}\",\"{EEEEE} {dd} {yy}\",\"{MM}/{yy} {EEEEE}\",\"{EEEEE}, {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE}, {d} {MMMM} {yy}\",\"{EEEEE}, {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE}, {d} {MMM} {yy}\",\"{EEEEE}, {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE}, {d} {MMMMM} {yy}\",\"{EEEEE}, {dd} {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAFAGAHAEAIAJAKALAMANAOAPAQARASATAUAVAWAUAXAVAYAZAaAbAcAdAeAfAgAhAiAjAkAlAmAkAnAlAoApAqArAsAtAuAvAwAxAyAzA0A1A1A2A1A1A3A4A5A6A7A8A9A+A/BABBBCBDBEBEBDBEBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBSBRBSBSBTBUBVBWBXBYBZBaBbBcBdBeBfBgBgBhBgBgBiBjBkBlBmBnBoBpBqBrBsBtBuBvBvBuBvBvBwBxByBzB0B1B2B3B4B5B6B7B8B9B9B8B9B9B+B/CACBCCCDCECFCGCHCICJCKCLCLCMCLCLCNCOCPCQCRCSCTCUCVCWCXCYCZCaCaCZCaCaCbCcCdCeCfCgChCiCjCkClCmCnCoCoCnCoCoCpCqCrCsCtCuCvCwCx\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH}\",\"{HH} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH} (second: {s})\",\"{h} {a} (second: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (hour: {HH})\",\"{hh} {a} (second: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1}, {0}\",\"{1} at {0}\",\"{1} 0{0}\"],\"ds\":[\"{EEEE}, {d} {MMMM} {y}\",\"{d} {MMMM} {y}\",\"{d} {MMM} {y}\",\"{dd}/{MM}/{y}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"]},\"r\":{\"s\":{\"year\":{\"f\":{\"other\":\"in {0} yr\"},\"p\":{\"other\":\"{0} yr ago\"},\"a\":{\"0\":\"this yr\",\"1\":\"next yr\",\"-1\":\"last yr\"}},\"quarter\":{\"f\":{\"other\":\"in {0} qtr\",\"one\":null},\"p\":{\"other\":\"{0} qtr ago\",\"one\":null}},\"month\":{\"f\":{\"other\":\"in {0} mo\"},\"p\":{\"other\":\"{0} mo ago\"},\"a\":{\"0\":\"this mo\",\"1\":\"next mo\",\"-1\":\"last mo\"}},\"week\":{\"f\":{\"other\":\"in {0} wk\"},\"p\":{\"other\":\"{0} wk ago\"},\"a\":{\"0\":\"this wk\",\"1\":\"next wk\",\"-1\":\"last wk\"}},\"hour\":{\"f\":{\"other\":\"in {0} hr\"},\"p\":{\"other\":\"{0} hr ago\"}},\"minute\":{\"f\":{\"other\":\"in {0} min\"},\"p\":{\"other\":\"{0} min ago\"}},\"second\":{\"f\":{\"other\":\"in {0} sec\"},\"p\":{\"other\":\"{0} sec ago\"}}},\"n\":null},\"l\":{\"cl\":[\" and \",\", \",\", \",\" and \"],\"cs\":[\" and \",\", \",\", \",\" and \"],\"dl\":[\" or \",\", \",\", \",\" or \"],\"ds\":[\" or \",\", \",\", \",\" or \"],\"dn\":[\" or \",\", \",\", \",\" or \"]}}",
		"de": "{\"n\":{\"dec\":\",\",\"grp\":\".\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#\xA0%\",\"-#\xA0%\"],\"c\":[\"#\xA0¤\",\"-#\xA0¤\"],\"sym\":{\"USD\":\"$\",\"EUR\":\"€\",\"GBP\":\"£\",\"JPY\":\"¥\",\"CAD\":\"CA$\",\"AUD\":\"AU$\",\"CNY\":\"CN¥\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"MX$\",\"KRW\":\"₩\"},\"nsym\":{\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,0,0,0,[6,{\"other\":\"#\xA0Mio.\"}],[6,{\"other\":\"#\xA0Mio.\"}],[6,{\"other\":\"#\xA0Mio.\"}],[9,{\"other\":\"#\xA0Mrd.\"}],[9,{\"other\":\"#\xA0Mrd.\"}],[9,{\"other\":\"#\xA0Mrd.\"}],[12,{\"other\":\"#\xA0Bio.\"}],[12,{\"other\":\"#\xA0Bio.\"}],[12,{\"other\":\"#\xA0Bio.\"}]],\"l\":[0,0,0,[3,{\"other\":\"# Tausend\"}],[3,{\"other\":\"# Tausend\"}],[3,{\"other\":\"# Tausend\"}],[6,{\"other\":\"# Millionen\",\"one\":\"# Million\"}],[6,{\"other\":\"# Millionen\"}],[6,{\"other\":\"# Millionen\"}],[9,{\"other\":\"# Milliarden\",\"one\":\"# Milliarde\"}],[9,{\"other\":\"# Milliarden\"}],[9,{\"other\":\"# Milliarden\"}],[12,{\"other\":\"# Billionen\",\"one\":\"# Billion\"}],[12,{\"other\":\"# Billionen\"}],[12,{\"other\":\"# Billionen\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"Koordinierte Weltzeit\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"Januar\",\"Februar\",\"März\",\"April\",\"Mai\",\"Juni\",\"Juli\",\"August\",\"September\",\"Oktober\",\"November\",\"Dezember\"],\"s\":[\"Jan.\",\"Feb.\",\"März\",\"Apr.\",\"Mai\",\"Juni\",\"Juli\",\"Aug.\",\"Sept.\",\"Okt.\",\"Nov.\",\"Dez.\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"L\":{\"l\":[\"Januar\",\"Februar\",\"März\",\"April\",\"Mai\",\"Juni\",\"Juli\",\"August\",\"September\",\"Oktober\",\"November\",\"Dezember\"],\"s\":[\"Jan\",\"Feb\",\"Mär\",\"Apr\",\"Mai\",\"Jun\",\"Jul\",\"Aug\",\"Sep\",\"Okt\",\"Nov\",\"Dez\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"Sonntag\",\"Montag\",\"Dienstag\",\"Mittwoch\",\"Donnerstag\",\"Freitag\",\"Samstag\"],\"s\":[\"So.\",\"Mo.\",\"Di.\",\"Mi.\",\"Do.\",\"Fr.\",\"Sa.\"],\"n\":[\"S\",\"M\",\"D\",\"M\",\"D\",\"F\",\"S\"]},\"c\":{\"l\":[\"Sonntag\",\"Montag\",\"Dienstag\",\"Mittwoch\",\"Donnerstag\",\"Freitag\",\"Samstag\"],\"s\":[\"So\",\"Mo\",\"Di\",\"Mi\",\"Do\",\"Fr\",\"Sa\"],\"n\":[\"S\",\"M\",\"D\",\"M\",\"D\",\"F\",\"S\"]},\"am\":\"AM\",\"pm\":\"PM\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE}, {0}\"},{\"-\":\"{ccc}, {0}\",\"-m\":\"{ccc}, {0}\",\"H\":\"{ccc}, {0}\",\"h\":\"{ccc}, {0}\",\"Hm\":\"{ccc}, {0}\",\"hm\":\"{ccc}, {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE}, {0}\"}],\"wx\":{\"74\":\"{EEEE} {h}:{mm} {a}\",\"90\":\"{EEEE}, {HH}:{mm}\",\"92\":\"{EEEE} {h}:{mm} {a}\",\"94\":\"{EEEE}, {HH}:{mm}\",\"102\":\"{EEEE}, {HH}:{mm}:{ss}\",\"106\":\"{EEEE}, {HH}:{mm}:{ss}\",\"128\":\"{EEEE} {hh}:{mm} {a}\",\"146\":\"{EEEE} {hh}:{mm} {a}\",\"234\":\"{EEE}, {HH}:{mm}\",\"236\":\"{EEE} {h}:{mm} {a}\",\"238\":\"{EEE}, {HH}:{mm}\",\"240\":\"{EEE}, {HH}:{mm}:{ss}\",\"242\":\"{EEE}, {h}:{mm}:{ss} {a}\",\"244\":\"{EEE}, {HH}:{mm}:{ss}\",\"246\":\"{EEE}, {HH}:{mm}:{ss}\",\"248\":\"{EEE}, {h}:{mm}:{ss} {a}\",\"250\":\"{EEE}, {HH}:{mm}:{ss}\",\"252\":\"{EEE}, {HH}:{mm}\",\"254\":\"{EEE} {h}:{mm} {a}\",\"256\":\"{EEE}, {HH}:{mm}\",\"258\":\"{EEE}, {HH}:{mm}:{ss}\",\"260\":\"{EEE}, {h}:{mm}:{ss} {a}\",\"262\":\"{EEE}, {HH}:{mm}:{ss}\",\"264\":\"{EEE}, {HH}:{mm}:{ss}\",\"266\":\"{EEE}, {h}:{mm}:{ss} {a}\",\"268\":\"{EEE}, {HH}:{mm}:{ss}\",\"288\":\"{EEE}, {HH}:{mm}\",\"290\":\"{EEE} {hh}:{mm} {a}\",\"292\":\"{EEE}, {HH}:{mm}\",\"294\":\"{EEE}, {HH}:{mm}:{ss}\",\"296\":\"{EEE}, {hh}:{mm}:{ss} {a}\",\"298\":\"{EEE}, {HH}:{mm}:{ss}\",\"300\":\"{EEE}, {HH}:{mm}:{ss}\",\"302\":\"{EEE}, {hh}:{mm}:{ss} {a}\",\"304\":\"{EEE}, {HH}:{mm}:{ss}\",\"306\":\"{EEE}, {HH}:{mm}\",\"308\":\"{EEE} {hh}:{mm} {a}\",\"310\":\"{EEE}, {HH}:{mm}\",\"312\":\"{EEE}, {HH}:{mm}:{ss}\",\"314\":\"{EEE}, {hh}:{mm}:{ss} {a}\",\"316\":\"{EEE}, {HH}:{mm}:{ss}\",\"318\":\"{EEE}, {HH}:{mm}:{ss}\",\"320\":\"{EEE}, {hh}:{mm}:{ss} {a}\",\"322\":\"{EEE}, {HH}:{mm}:{ss}\",\"398\":\"{EEEEE} {h}:{mm} {a}\",\"414\":\"{EEEEE}, {HH}:{mm}\",\"416\":\"{EEEEE} {h}:{mm} {a}\",\"418\":\"{EEEEE}, {HH}:{mm}\",\"426\":\"{EEEEE}, {HH}:{mm}:{ss}\",\"430\":\"{EEEEE}, {HH}:{mm}:{ss}\",\"452\":\"{EEEEE} {hh}:{mm} {a}\",\"470\":\"{EEEEE} {hh}:{mm} {a}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{d}.{M}.\",\"{dd}.{M}.\",\"{MM}\",\"{d}.{MM}.\",\"{dd}.{MM}.\",\"{MMMM}\",\"{d}. {MMMM}\",\"{dd}. {MMMM}\",\"{LLL}\",\"{d}. {MMM}\",\"{dd}. {MMM}\",\"{MMMMM}\",\"{d}. {MMMMM}\",\"{dd}. {MMMMM}\",\"{y}\",\"{y} (Tag: {d})\",\"{y} (Tag: {dd})\",\"{M}/{y}\",\"{d}.{M}.{y}\",\"{dd}.{M}.{y}\",\"{MM}.{y}\",\"{d}.{MM}.{y}\",\"{dd}.{MM}.{y}\",\"{MMMM} {y}\",\"{d}. {MMMM} {y}\",\"{dd}. {MMMM} {y}\",\"{MMM} {y}\",\"{d}. {MMM} {y}\",\"{dd}. {MMM} {y}\",\"{MMMMM} {y}\",\"{d}. {MMMMM} {y}\",\"{dd}. {MMMMM} {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (Tag: {dd})\",\"{M}/{yy}\",\"{d}.{M}.{yy}\",\"{dd}.{M}.{yy}\",\"{MM}.{yy}\",\"{d}.{MM}.{yy}\",\"{dd}.{MM}.{yy}\",\"{MMMM} {yy}\",\"{d}. {MMMM} {yy}\",\"{dd}. {MMMM} {yy}\",\"{MMM} {yy}\",\"{d}. {MMM} {yy}\",\"{dd}. {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d}. {MMMMM} {yy}\",\"{dd}. {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE}, {d}.\",\"{EEEE}, {dd}.\",\"{M} {EEEE}\",\"{EEEE}, {d}.{M}.\",\"{EEEE}, {dd}.{M}.\",\"{MM} {EEEE}\",\"{EEEE}, {d}.{MM}.\",\"{EEEE}, {dd}.{MM}.\",\"{MMMM} {EEEE}\",\"{EEEE}, {d}. {MMMM}\",\"{EEEE}, {dd}. {MMMM}\",\"{LLL} {EEEE}\",\"{EEEE}, {d}. {MMM}\",\"{EEEE}, {dd}. {MMM}\",\"{EEEE} (Monat: {MMMMM})\",\"{EEEE}, {d}. {MMMMM}\",\"{EEEE}, {dd}. {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE}, {d}.\",\"{y} {EEEE}, {dd}.\",\"{M}/{y} {EEEE}\",\"{EEEE}, {d}.{M}.{y}\",\"{EEEE}, {dd}.{M}.{y}\",\"{MM}.{y} {EEEE}\",\"{EEEE}, {d}.{MM}.{y}\",\"{EEEE}, {dd}.{MM}.{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE}, {d}. {MMMM} {y}\",\"{EEEE}, {dd}. {MMMM} {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE}, {d}. {MMM} {y}\",\"{EEEE}, {dd}. {MMM} {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE}, {d}. {MMMMM} {y}\",\"{EEEE}, {dd}. {MMMMM} {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE}, {d}.\",\"{yy} {EEEE}, {dd}.\",\"{M}/{yy} {EEEE}\",\"{EEEE}, {d}.{M}.{yy}\",\"{EEEE}, {dd}.{M}.{yy}\",\"{MM}.{yy} {EEEE}\",\"{EEEE}, {d}.{MM}.{yy}\",\"{EEEE}, {dd}.{MM}.{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE}, {d}. {MMMM} {yy}\",\"{EEEE}, {dd}. {MMMM} {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE}, {d}. {MMM} {yy}\",\"{EEEE}, {dd}. {MMM} {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE}, {d}. {MMMMM} {yy}\",\"{EEEE}, {dd}. {MMMMM} {yy}\",\"{ccc}\",\"{EEE}, {d}.\",\"{EEE}, {dd}.\",\"{M} {ccc}\",\"{EEE}, {d}.{M}.\",\"{EEE}, {dd}.{M}.\",\"{ccc} (Monat: {MM})\",\"{EEE}, {d}.{MM}.\",\"{EEE}, {dd}.{MM}.\",\"{ccc} (Monat: {MMMM})\",\"{EEE}, {d}. {MMMM}\",\"{EEE}, {dd}. {MMMM}\",\"{LLL} {ccc}\",\"{EEE}, {d}. {MMM}\",\"{EEE}, {dd}. {MMM}\",\"{ccc} (Monat: {MMMMM})\",\"{EEE}, {d}. {MMMMM}\",\"{EEE}, {dd}. {MMMMM}\",\"{y} {ccc}\",\"{y} {EEE}, {d}.\",\"{y} {EEE}, {dd}.\",\"{M}/{y} {ccc}\",\"{EEE}, {d}.{M}.{y}\",\"{EEE}, {dd}.{M}.{y}\",\"{MM}.{y} {ccc}\",\"{EEE}, {d}.{MM}.{y}\",\"{EEE}, {dd}.{MM}.{y}\",\"{MMMM} {y} {ccc}\",\"{EEE}, {d}. {MMMM} {y}\",\"{EEE}, {dd}. {MMMM} {y}\",\"{MMM} {y} {ccc}\",\"{EEE}, {d}. {MMM} {y}\",\"{EEE}, {dd}. {MMM} {y}\",\"{MMMMM} {y} {ccc}\",\"{EEE}, {d}. {MMMMM} {y}\",\"{EEE}, {dd}. {MMMMM} {y}\",\"{yy} {ccc}\",\"{yy} {EEE}, {d}.\",\"{yy} {EEE}, {dd}.\",\"{M}/{yy} {ccc}\",\"{EEE}, {d}.{M}.{yy}\",\"{EEE}, {dd}.{M}.{yy}\",\"{MM}.{yy} {ccc}\",\"{EEE}, {d}.{MM}.{yy}\",\"{EEE}, {dd}.{MM}.{yy}\",\"{MMMM} {yy} {ccc}\",\"{EEE}, {d}. {MMMM} {yy}\",\"{EEE}, {dd}. {MMMM} {yy}\",\"{MMM} {yy} {ccc}\",\"{EEE}, {d}. {MMM} {yy}\",\"{EEE}, {dd}. {MMM} {yy}\",\"{MMMMM} {yy} {ccc}\",\"{EEE}, {d}. {MMMMM} {yy}\",\"{EEE}, {dd}. {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE}, {d}.\",\"{EEEEE}, {dd}.\",\"{M} {EEEEE}\",\"{EEEEE}, {d}.{M}.\",\"{EEEEE}, {dd}.{M}.\",\"{MM} {EEEEE}\",\"{EEEEE}, {d}.{MM}.\",\"{EEEEE}, {dd}.{MM}.\",\"{MMMM} {EEEEE}\",\"{EEEEE}, {d}. {MMMM}\",\"{EEEEE}, {dd}. {MMMM}\",\"{LLL} {EEEEE}\",\"{EEEEE}, {d}. {MMM}\",\"{EEEEE}, {dd}. {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE}, {d}. {MMMMM}\",\"{EEEEE}, {dd}. {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE}, {d}.\",\"{y} {EEEEE}, {dd}.\",\"{M}/{y} {EEEEE}\",\"{EEEEE}, {d}.{M}.{y}\",\"{EEEEE}, {dd}.{M}.{y}\",\"{MM}.{y} {EEEEE}\",\"{EEEEE}, {d}.{MM}.{y}\",\"{EEEEE}, {dd}.{MM}.{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE}, {d}. {MMMM} {y}\",\"{EEEEE}, {dd}. {MMMM} {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE}, {d}. {MMM} {y}\",\"{EEEEE}, {dd}. {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE}, {d}. {MMMMM} {y}\",\"{EEEEE}, {dd}. {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE}, {d}.\",\"{yy} {EEEEE}, {dd}.\",\"{M}/{yy} {EEEEE}\",\"{EEEEE}, {d}.{M}.{yy}\",\"{EEEEE}, {dd}.{M}.{yy}\",\"{MM}.{yy} {EEEEE}\",\"{EEEEE}, {d}.{MM}.{yy}\",\"{EEEEE}, {dd}.{MM}.{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE}, {d}. {MMMM} {yy}\",\"{EEEEE}, {dd}. {MMMM} {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE}, {d}. {MMM} {yy}\",\"{EEEEE}, {dd}. {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE}, {d}. {MMMMM} {yy}\",\"{EEEEE}, {dd}. {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAFAGAHAIAJAKALAMANAOAPAQARASATAUAVAWAXAYAZAaAbAcAdAeAfAgAhAiAjAkAlAmAnAoApAqArAsAtAuAvAwAxAyAzA0A1A2A3A4A5A6A7A8A9A+A/BABBBCBDBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBTBUBVBWBXBYBZBaBbBcBdBeBfBgBhBiBjBkBlBmBnBoBpBqBrBsBtBuBvBwBxByBzB0B1B2B3B4B5B6B7B8B9B+B/CACBCCCDCECFCGCHCICJCKCLCMCNCOCPCQCRCSCTCUCVCWCXCYCZCaCbCcCdCeCfCgChCiCjCkClCmCnCoCpCqCrCsCtCuCvCwCxCyCzC0C1C2C3C4C5C6C7C8C9C+C/DADBDCDDDEDFDGDHDIDJDKDLDMDNDODPDQDRDSDTDUDVDWDX\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH} Uhr\",\"{HH} Uhr {z}\",\"{h} Uhr {a}\",\"{h} Uhr {a} {z}\",\"{HH} Uhr (Sekunde: {s})\",\"{h} Uhr {a} (Sekunde: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} Uhr {a}\",\"{hh} Uhr {a} {z}\",\"{s} (Stunde: {HH} Uhr)\",\"{hh} Uhr {a} (Sekunde: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1}, {0}\",\"{1} um {0}\",\"{1}, 0{0}\",\"{1}., 0{0}\"],\"gi\":\"-00000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000300000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000\",\"ds\":[\"{EEEE}, {d}. {MMMM} {y}\",\"{d}. {MMMM} {y}\",\"{dd}.{MM}.{y}\",\"{dd}.{MM}.{yy}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"],\"sg\":[\"{1} um {0}\",\"{1} um {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"in {0} Jahr\",\"other\":\"in {0} Jahren\"},\"p\":{\"one\":\"vor {0} Jahr\",\"other\":\"vor {0} Jahren\"},\"a\":{\"0\":\"dieses Jahr\",\"1\":\"nächstes Jahr\",\"-1\":\"letztes Jahr\"}},\"quarter\":{\"f\":{\"one\":\"in {0} Quartal\",\"other\":\"in {0} Quartalen\"},\"p\":{\"one\":\"vor {0} Quartal\",\"other\":\"vor {0} Quartalen\"},\"a\":{\"0\":\"dieses Quartal\",\"1\":\"nächstes Quartal\",\"-1\":\"letztes Quartal\"}},\"month\":{\"f\":{\"one\":\"in {0} Monat\",\"other\":\"in {0} Monaten\"},\"p\":{\"one\":\"vor {0} Monat\",\"other\":\"vor {0} Monaten\"},\"a\":{\"0\":\"diesen Monat\",\"1\":\"nächsten Monat\",\"-1\":\"letzten Monat\"}},\"week\":{\"f\":{\"one\":\"in {0} Woche\",\"other\":\"in {0} Wochen\"},\"p\":{\"one\":\"vor {0} Woche\",\"other\":\"vor {0} Wochen\"},\"a\":{\"0\":\"diese Woche\",\"1\":\"nächste Woche\",\"-1\":\"letzte Woche\"}},\"day\":{\"f\":{\"one\":\"in {0} Tag\",\"other\":\"in {0} Tagen\"},\"p\":{\"one\":\"vor {0} Tag\",\"other\":\"vor {0} Tagen\"},\"a\":{\"0\":\"heute\",\"1\":\"morgen\",\"2\":\"übermorgen\",\"-2\":\"vorgestern\",\"-1\":\"gestern\"}},\"hour\":{\"f\":{\"one\":\"in {0} Stunde\",\"other\":\"in {0} Stunden\"},\"p\":{\"one\":\"vor {0} Stunde\",\"other\":\"vor {0} Stunden\"},\"a\":{\"0\":\"in dieser Stunde\"}},\"minute\":{\"f\":{\"one\":\"in {0} Minute\",\"other\":\"in {0} Minuten\"},\"p\":{\"one\":\"vor {0} Minute\",\"other\":\"vor {0} Minuten\"},\"a\":{\"0\":\"in dieser Minute\"}},\"second\":{\"f\":{\"one\":\"in {0} Sekunde\",\"other\":\"in {0} Sekunden\"},\"p\":{\"one\":\"vor {0} Sekunde\",\"other\":\"vor {0} Sekunden\"},\"a\":{\"0\":\"jetzt\"}}},\"s\":{\"year\":{\"f\":{\"one\":\"in {0} Jahr\",\"other\":\"in {0} Jahren\"},\"p\":{\"one\":\"vor {0} Jahr\",\"other\":\"vor {0} Jahren\"},\"a\":{\"0\":\"dieses Jahr\",\"1\":\"nächstes Jahr\",\"-1\":\"letztes Jahr\"}},\"quarter\":{\"f\":{\"other\":\"in {0} Quart.\"},\"p\":{\"other\":\"vor {0} Quart.\"},\"a\":{\"0\":\"dieses Quartal\",\"1\":\"nächstes Quartal\",\"-1\":\"letztes Quartal\"}},\"month\":{\"f\":{\"one\":\"in {0} Monat\",\"other\":\"in {0} Monaten\"},\"p\":{\"one\":\"vor {0} Monat\",\"other\":\"vor {0}\xA0Monaten\"},\"a\":{\"0\":\"diesen Monat\",\"1\":\"nächsten Monat\",\"-1\":\"letzten Monat\"}},\"week\":{\"f\":{\"one\":\"in {0} Woche\",\"other\":\"in {0} Wochen\"},\"p\":{\"one\":\"vor {0} Woche\",\"other\":\"vor {0} Wochen\"},\"a\":{\"0\":\"diese Woche\",\"1\":\"nächste Woche\",\"-1\":\"letzte Woche\"}},\"day\":{\"f\":{\"one\":\"in {0} Tag\",\"other\":\"in {0} Tagen\"},\"p\":{\"one\":\"vor {0} Tag\",\"other\":\"vor {0} Tagen\"},\"a\":{\"0\":\"heute\",\"1\":\"morgen\",\"2\":\"übermorgen\",\"-2\":\"vorgestern\",\"-1\":\"gestern\"}},\"hour\":{\"f\":{\"other\":\"in {0} Std.\"},\"p\":{\"other\":\"vor {0} Std.\"},\"a\":{\"0\":\"in dieser Stunde\"}},\"minute\":{\"f\":{\"other\":\"in {0} Min.\"},\"p\":{\"other\":\"vor {0} Min.\"},\"a\":{\"0\":\"in dieser Minute\"}},\"second\":{\"f\":{\"other\":\"in {0} Sek.\"},\"p\":{\"other\":\"vor {0} Sek.\"},\"a\":{\"0\":\"jetzt\"}}},\"n\":{\"year\":{\"f\":{\"one\":\"in {0} Jahr\",\"other\":\"in {0} Jahren\"},\"p\":{\"one\":\"vor {0} Jahr\",\"other\":\"vor {0} Jahren\"},\"a\":{\"0\":\"dieses Jahr\",\"1\":\"nächstes Jahr\",\"-1\":\"letztes Jahr\"}},\"quarter\":{\"f\":{\"other\":\"in {0} Q\"},\"p\":{\"other\":\"vor {0} Q\"},\"a\":{\"0\":\"dieses Quartal\",\"1\":\"nächstes Quartal\",\"-1\":\"letztes Quartal\"}},\"month\":{\"f\":{\"one\":\"in {0} Monat\",\"other\":\"in {0} Monaten\"},\"p\":{\"one\":\"vor {0}\xA0Monat\",\"other\":\"vor {0} Monaten\"},\"a\":{\"0\":\"diesen Monat\",\"1\":\"nächsten Monat\",\"-1\":\"letzten Monat\"}},\"week\":{\"f\":{\"other\":\"in {0} Wo.\"},\"p\":{\"other\":\"vor {0} Wo.\"},\"a\":{\"0\":\"diese Woche\",\"1\":\"nächste Woche\",\"-1\":\"letzte Woche\"}},\"day\":{\"f\":{\"one\":\"in {0} Tag\",\"other\":\"in {0} Tagen\"},\"p\":{\"one\":\"vor {0} Tag\",\"other\":\"vor {0} Tagen\"},\"a\":{\"0\":\"heute\",\"1\":\"morgen\",\"2\":\"übermorgen\",\"-2\":\"vorgestern\",\"-1\":\"gestern\"}},\"hour\":{\"f\":{\"other\":\"in {0} Std.\"},\"p\":{\"other\":\"vor {0} Std.\"},\"a\":{\"0\":\"in dieser Stunde\"}},\"minute\":{\"f\":{\"other\":\"in {0} m\"},\"p\":{\"other\":\"vor {0} m\"},\"a\":{\"0\":\"in dieser Minute\"}},\"second\":{\"f\":{\"other\":\"in {0} s\"},\"p\":{\"other\":\"vor {0} s\"},\"a\":{\"0\":\"jetzt\"}}}},\"l\":{\"cl\":[\" und \",\", \",\", \",\" und \"],\"cs\":[\" und \",\", \",\", \",\" und \"],\"cn\":[\" und \",\", \",\", \",\" und \"],\"dl\":[\" oder \",\", \",\", \",\" oder \"],\"ds\":[\" oder \",\", \",\", \",\" oder \"],\"dn\":[\" oder \",\", \",\", \",\" oder \"],\"ul\":[\", \",\", \",\", \",\" und \"],\"us\":[\", \",\", \",\", \",\" und \"],\"un\":[\", \",\", \",\", \",\" und \"]}}",
		"de-AT": "{\"p\":\"de\",\"n\":{\"grp\":\"\xA0\",\"cgrp\":\".\",\"c\":[\"¤\xA0#\",\"-¤\xA0#\"]},\"d\":{\"M\":{\"l\":[\"Jänner\",\"Februar\",\"März\",\"April\",\"Mai\",\"Juni\",\"Juli\",\"August\",\"September\",\"Oktober\",\"November\",\"Dezember\"],\"s\":[\"Jän.\",\"Feb.\",\"März\",\"Apr.\",\"Mai\",\"Juni\",\"Juli\",\"Aug.\",\"Sep.\",\"Okt.\",\"Nov.\",\"Dez.\"]},\"L\":{\"l\":[\"Jänner\",\"Februar\",\"März\",\"April\",\"Mai\",\"Juni\",\"Juli\",\"August\",\"September\",\"Oktober\",\"November\",\"Dezember\"],\"s\":[\"Jän\",\"Feb\",\"Mär\",\"Apr\",\"Mai\",\"Jun\",\"Jul\",\"Aug\",\"Sep\",\"Okt\",\"Nov\",\"Dez\"]}}}",
		"de-CH": "{\"p\":\"de\",\"n\":{\"dec\":\".\",\"grp\":\"’\",\"p\":[\"#%\",\"-#%\"],\"c\":[\"¤\xA0#\",\"¤-#\"],\"sym\":{\"EUR\":null}}}",
		"fr": "{\"n\":{\"dec\":\",\",\"grp\":\" \",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#\xA0%\",\"-#\xA0%\"],\"c\":[\"#\xA0¤\",\"-#\xA0¤\"],\"sym\":{\"USD\":\"$US\",\"EUR\":\"€\",\"GBP\":\"£GB\",\"CAD\":\"$CA\",\"AUD\":\"$AU\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"$MX\",\"KRW\":\"₩\"},\"nsym\":{\"USD\":\"$\",\"GBP\":\"£\",\"JPY\":\"¥\",\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,[3,{\"other\":\"#\xA0k\"}],[3,{\"other\":\"#\xA0k\"}],[3,{\"other\":\"#\xA0k\"}],[6,{\"other\":\"#\xA0M\"}],[6,{\"other\":\"#\xA0M\"}],[6,{\"other\":\"#\xA0M\"}],[9,{\"other\":\"#\xA0Md\"}],[9,{\"other\":\"#\xA0Md\"}],[9,{\"other\":\"#\xA0Md\"}],[12,{\"other\":\"#\xA0Bn\"}],[12,{\"other\":\"#\xA0Bn\"}],[12,{\"other\":\"#\xA0Bn\"}]],\"l\":[0,0,0,[3,{\"other\":\"# mille\",\"one\":\"# millier\",\"=1\":\"mille\"}],[3,{\"other\":\"# mille\"}],[3,{\"other\":\"# mille\"}],[6,{\"other\":\"# millions\",\"one\":\"# million\"}],[6,{\"other\":\"# millions\"}],[6,{\"other\":\"# millions\"}],[9,{\"other\":\"# milliards\",\"one\":\"# milliard\"}],[9,{\"other\":\"# milliards\"}],[9,{\"other\":\"# milliards\"}],[12,{\"other\":\"# billions\",\"one\":\"# billion\"}],[12,{\"other\":\"# billions\"}],[12,{\"other\":\"# billions\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"temps universel coordonné\",\"gmt\":\"UTC{0}\",\"gmt0\":\"UTC\",\"gmtl\":\"UTC{0}\",\"M\":{\"l\":[\"janvier\",\"février\",\"mars\",\"avril\",\"mai\",\"juin\",\"juillet\",\"août\",\"septembre\",\"octobre\",\"novembre\",\"décembre\"],\"s\":[\"janv.\",\"févr.\",\"mars\",\"avr.\",\"mai\",\"juin\",\"juil.\",\"août\",\"sept.\",\"oct.\",\"nov.\",\"déc.\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"dimanche\",\"lundi\",\"mardi\",\"mercredi\",\"jeudi\",\"vendredi\",\"samedi\"],\"s\":[\"dim.\",\"lun.\",\"mar.\",\"mer.\",\"jeu.\",\"ven.\",\"sam.\"],\"n\":[\"D\",\"L\",\"M\",\"M\",\"J\",\"V\",\"S\"]},\"am\":\"AM\",\"pm\":\"PM\",\"wg\":[{\"-\":\"{EEEE} {0}\",\"-m\":\"{EEEE} {0}\",\"H\":\"{EEEE} {0}\",\"h\":\"{EEEE} {0}\",\"Hm\":\"{EEEE} {0}\",\"hm\":\"{EEEE} {0}\"},{\"-\":\"{EEE} {0}\",\"-m\":\"{EEE} {0}\",\"H\":\"{EEE} {0}\",\"h\":\"{EEE} {0}\",\"Hm\":\"{EEE} {0}\",\"hm\":\"{EEE} {0}\"},{\"-\":\"{EEEEE} {0}\",\"-m\":\"{EEEEE} {0}\",\"H\":\"{EEEEE} {0}\",\"h\":\"{EEEEE} {0}\",\"Hm\":\"{EEEEE} {0}\",\"hm\":\"{EEEEE} {0}\"}],\"wx\":{\"90\":\"{EEEE} {HH}:{mm}\",\"94\":\"{EEEE} {HH}:{mm}\",\"102\":\"{EEEE} {HH}:{mm}:{ss}\",\"106\":\"{EEEE} {HH}:{mm}:{ss}\",\"252\":\"{EEE} {HH}:{mm}\",\"256\":\"{EEE} {HH}:{mm}\",\"264\":\"{EEE} {HH}:{mm}:{ss}\",\"268\":\"{EEE} {HH}:{mm}:{ss}\",\"414\":\"{EEEEE} {HH}:{mm}\",\"418\":\"{EEEEE} {HH}:{mm}\",\"426\":\"{EEEEE} {HH}:{mm}:{ss}\",\"430\":\"{EEEEE} {HH}:{mm}:{ss}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{dd}/{MM}\",\"{MM}\",\"{MMMM}\",\"{d} {MMMM}\",\"{dd} {MMMM}\",\"{MMM}\",\"{d} {MMM}\",\"{dd} {MMM}\",\"{MMMMM}\",\"{d} {MMMMM}\",\"{dd} {MMMMM}\",\"{y}\",\"{y} (jour: {d})\",\"{y} (jour: {dd})\",\"{MM}/{y}\",\"{dd}/{MM}/{y}\",\"{dd}/{M}/{y}\",\"{d}/{MM}/{y}\",\"{MMMM} {y}\",\"{d} {MMMM} {y}\",\"{dd} {MMMM} {y}\",\"{MMM} {y}\",\"{d} {MMM} {y}\",\"{dd} {MMM} {y}\",\"{MMMMM} {y}\",\"{d} {MMMMM} {y}\",\"{dd} {MMMMM} {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (jour: {dd})\",\"{MM}/{yy}\",\"{dd}/{MM}/{yy}\",\"{dd}/{M}/{yy}\",\"{d}/{MM}/{yy}\",\"{MMMM} {yy}\",\"{d} {MMMM} {yy}\",\"{dd} {MMMM} {yy}\",\"{MMM} {yy}\",\"{d} {MMM} {yy}\",\"{dd} {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d} {MMMMM} {yy}\",\"{dd} {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE} {d}\",\"{EEEE} {dd}\",\"{M} {EEEE}\",\"{EEEE} {dd}/{MM}\",\"{MM} {EEEE}\",\"{MMMM} {EEEE}\",\"{EEEE} {d} {MMMM}\",\"{EEEE} {dd} {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE} {d} {MMM}\",\"{EEEE} {dd} {MMM}\",\"{EEEE} (mois: {MMMMM})\",\"{EEEE} {d} {MMMMM}\",\"{EEEE} {dd} {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE} {d}\",\"{y} {EEEE} {dd}\",\"{MM}/{y} {EEEE}\",\"{EEEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMM} {y}\",\"{EEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE} {d} {MMM} {y}\",\"{EEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMMM} {y}\",\"{EEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE} {d}\",\"{yy} {EEEE} {dd}\",\"{MM}/{yy} {EEEE}\",\"{EEEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMM} {yy}\",\"{EEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE} {d} {MMM} {yy}\",\"{EEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMMM} {yy}\",\"{EEEE} {dd} {MMMMM} {yy}\",\"{EEE}\",\"{EEE} {d}\",\"{EEE} {dd}\",\"{M} {EEE}\",\"{EEE} {dd}/{MM}\",\"{EEE} (mois: {MM})\",\"{EEE} (mois: {MMMM})\",\"{EEE} {d} {MMMM}\",\"{EEE} {dd} {MMMM}\",\"{MMM} {EEE}\",\"{EEE} {d} {MMM}\",\"{EEE} {dd} {MMM}\",\"{EEE} (mois: {MMMMM})\",\"{EEE} {d} {MMMMM}\",\"{EEE} {dd} {MMMMM}\",\"{y} {EEE}\",\"{y} {EEE} {d}\",\"{y} {EEE} {dd}\",\"{MM}/{y} {EEE}\",\"{EEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEE}\",\"{EEE} {d} {MMMM} {y}\",\"{EEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEE}\",\"{EEE} {d} {MMM} {y}\",\"{EEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE} {d} {MMMMM} {y}\",\"{EEE} {dd} {MMMMM} {y}\",\"{yy} {EEE}\",\"{yy} {EEE} {d}\",\"{yy} {EEE} {dd}\",\"{MM}/{yy} {EEE}\",\"{EEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEE}\",\"{EEE} {d} {MMMM} {yy}\",\"{EEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE} {d} {MMM} {yy}\",\"{EEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE} {d} {MMMMM} {yy}\",\"{EEE} {dd} {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE} {d}\",\"{EEEEE} {dd}\",\"{M} {EEEEE}\",\"{EEEEE} {dd}/{MM}\",\"{MM} {EEEEE}\",\"{MMMM} {EEEEE}\",\"{EEEEE} {d} {MMMM}\",\"{EEEEE} {dd} {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE} {d} {MMM}\",\"{EEEEE} {dd} {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE} {d} {MMMMM}\",\"{EEEEE} {dd} {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE} {d}\",\"{y} {EEEEE} {dd}\",\"{MM}/{y} {EEEEE}\",\"{EEEEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMM} {y}\",\"{EEEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMM} {y}\",\"{EEEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {y}\",\"{EEEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE} {d}\",\"{yy} {EEEEE} {dd}\",\"{MM}/{yy} {EEEEE}\",\"{EEEEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMM} {yy}\",\"{EEEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMM} {yy}\",\"{EEEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {yy}\",\"{EEEEE} {dd} {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAEAFAEAEAGAHAIAJAKALAMANAOAPAQARASATAUASAVATAWAXAYAZAaAbAcAdAeAfAgAhAiAjAkAiAlAjAmAnAoApAqArAsAtAuAvAwAxAyAzAzA0AzAzA1A2A3A4A5A6A7A8A9A+A/BABBBCBCBBBCBCBDBEBFBGBHBIBJBKBLBMBNBOBPBQBQBPBQBQBRBSBTBUBVBWBXBYBZBaBbBcBdBeBeBfBeBeBgBhBiBjBkBlBmBnBoBpBqBrBsBtBtBsBtBtBuBvBwBxByBzB0B1B2B3B4B5B6B7B7B6B7B7B8B9B+B/CACBCCCDCECFCGCHCICJCJCKCJCJCLCMCNCOCPCQCRCSCTCUCVCWCXCYCYCXCYCYCZCaCbCcCdCeCfCgChCiCjCkClCmCmClCmCmCnCoCpCqCrCsCtCuCv\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH} h\",\"{HH} h {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH} h (seconde: {s})\",\"{h} {a} (seconde: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (heure: {HH} h)\",\"{hh} {a} (seconde: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1} {0}\",\"{1} à {0}\",\"{1}, {0}\",\"{1} 0{0}\"],\"gi\":\"-00000000111222000000000000111222000000000000111222000300000000111222000000000000111222000000000000111222000300000000111222000000000000111222000000000000111222000300000000111222000000000000111222000000000000111222000\",\"ds\":[\"{EEEE} {d} {MMMM} {y}\",\"{d} {MMMM} {y}\",\"{d} {MMM} {y}\",\"{dd}/{MM}/{y}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"],\"sg\":[\"{1} à {0}\",\"{1} à {0}\",\"{1}, {0}\",\"{1} {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"dans {0} an\",\"other\":\"dans {0} ans\"},\"p\":{\"one\":\"il y a {0} an\",\"other\":\"il y a {0} ans\"},\"a\":{\"0\":\"cette année\",\"1\":\"l’année prochaine\",\"-1\":\"l’année dernière\"}},\"quarter\":{\"f\":{\"one\":\"dans {0} trimestre\",\"other\":\"dans {0} trimestres\"},\"p\":{\"one\":\"il y a {0} trimestre\",\"other\":\"il y a {0} trimestres\"},\"a\":{\"0\":\"ce trimestre\",\"1\":\"le trimestre prochain\",\"-1\":\"le trimestre dernier\"}},\"month\":{\"f\":{\"other\":\"dans {0} mois\"},\"p\":{\"other\":\"il y a {0} mois\"},\"a\":{\"0\":\"ce mois-ci\",\"1\":\"le mois prochain\",\"-1\":\"le mois dernier\"}},\"week\":{\"f\":{\"one\":\"dans {0} semaine\",\"other\":\"dans {0} semaines\"},\"p\":{\"one\":\"il y a {0} semaine\",\"other\":\"il y a {0} semaines\"},\"a\":{\"0\":\"cette semaine\",\"1\":\"la semaine prochaine\",\"-1\":\"la semaine dernière\"}},\"day\":{\"f\":{\"one\":\"dans {0} jour\",\"other\":\"dans {0} jours\"},\"p\":{\"one\":\"il y a {0} jour\",\"other\":\"il y a {0} jours\"},\"a\":{\"0\":\"aujourd’hui\",\"1\":\"demain\",\"2\":\"après-demain\",\"-2\":\"avant-hier\",\"-1\":\"hier\"}},\"hour\":{\"f\":{\"one\":\"dans {0} heure\",\"other\":\"dans {0} heures\"},\"p\":{\"one\":\"il y a {0} heure\",\"other\":\"il y a {0} heures\"},\"a\":{\"0\":\"cette heure-ci\"}},\"minute\":{\"f\":{\"one\":\"dans {0} minute\",\"other\":\"dans {0} minutes\"},\"p\":{\"one\":\"il y a {0} minute\",\"other\":\"il y a {0} minutes\"},\"a\":{\"0\":\"cette minute-ci\"}},\"second\":{\"f\":{\"one\":\"dans {0} seconde\",\"other\":\"dans {0} secondes\"},\"p\":{\"one\":\"il y a {0} seconde\",\"other\":\"il y a {0} secondes\"},\"a\":{\"0\":\"maintenant\"}}},\"s\":{\"year\":{\"f\":{\"other\":\"dans {0} a\"},\"p\":{\"other\":\"il y a {0} a\"},\"a\":{\"0\":\"cette année\",\"1\":\"l’année prochaine\",\"-1\":\"l’année dernière\"}},\"quarter\":{\"f\":{\"other\":\"dans {0} trim.\"},\"p\":{\"other\":\"il y a {0} trim.\"},\"a\":{\"0\":\"ce trimestre\",\"1\":\"le trimestre prochain\",\"-1\":\"le trimestre dernier\"}},\"month\":{\"f\":{\"other\":\"dans {0} m.\"},\"p\":{\"other\":\"il y a {0} m.\"},\"a\":{\"0\":\"ce mois-ci\",\"1\":\"le mois prochain\",\"-1\":\"le mois dernier\"}},\"week\":{\"f\":{\"other\":\"dans {0} sem.\"},\"p\":{\"other\":\"il y a {0} sem.\"},\"a\":{\"0\":\"cette semaine\",\"1\":\"la semaine prochaine\",\"-1\":\"la semaine dernière\"}},\"day\":{\"f\":{\"other\":\"dans {0}\xA0j\"},\"p\":{\"other\":\"il y a {0}\xA0j\"},\"a\":{\"0\":\"aujourd’hui\",\"1\":\"demain\",\"2\":\"après-demain\",\"-2\":\"avant-hier\",\"-1\":\"hier\"}},\"hour\":{\"f\":{\"other\":\"dans {0}\xA0h\"},\"p\":{\"other\":\"il y a {0}\xA0h\"},\"a\":{\"0\":\"cette heure-ci\"}},\"minute\":{\"f\":{\"other\":\"dans {0}\xA0min\"},\"p\":{\"other\":\"il y a {0}\xA0min\"},\"a\":{\"0\":\"cette minute-ci\"}},\"second\":{\"f\":{\"other\":\"dans {0}\xA0s\"},\"p\":{\"other\":\"il y a {0}\xA0s\"},\"a\":{\"0\":\"maintenant\"}}},\"n\":{\"year\":{\"f\":{\"other\":\"+{0} a\"},\"p\":{\"other\":\"-{0} a\"},\"a\":{\"0\":\"cette année\",\"1\":\"l’année prochaine\",\"-1\":\"l’année dernière\"}},\"quarter\":{\"f\":{\"other\":\"+{0} trim.\"},\"p\":{\"other\":\"-{0} trim.\"},\"a\":{\"0\":\"ce trimestre\",\"1\":\"le trimestre prochain\",\"-1\":\"le trimestre dernier\"}},\"month\":{\"f\":{\"other\":\"+{0} m.\"},\"p\":{\"other\":\"-{0} m.\"},\"a\":{\"0\":\"ce mois-ci\",\"1\":\"le mois prochain\",\"-1\":\"le mois dernier\"}},\"week\":{\"f\":{\"other\":\"+{0} sem.\"},\"p\":{\"other\":\"-{0} sem.\"},\"a\":{\"0\":\"cette semaine\",\"1\":\"la semaine prochaine\",\"-1\":\"la semaine dernière\"}},\"day\":{\"f\":{\"other\":\"+{0} j\"},\"p\":{\"other\":\"-{0} j\"},\"a\":{\"0\":\"aujourd’hui\",\"1\":\"demain\",\"2\":\"après-demain\",\"-2\":\"avant-hier\",\"-1\":\"hier\"}},\"hour\":{\"f\":{\"other\":\"+{0} h\"},\"p\":{\"other\":\"-{0} h\"},\"a\":{\"0\":\"cette heure-ci\"}},\"minute\":{\"f\":{\"other\":\"+{0} min\"},\"p\":{\"other\":\"-{0} min\"},\"a\":{\"0\":\"cette minute-ci\"}},\"second\":{\"f\":{\"other\":\"+{0} s\"},\"p\":{\"other\":\"-{0} s\"},\"a\":{\"0\":\"maintenant\"}}}},\"l\":{\"cl\":[\" et \",\", \",\", \",\" et \"],\"cs\":[\" et \",\", \",\", \",\" et \"],\"cn\":[\", \",\", \",\", \",\", \"],\"dl\":[\" ou \",\", \",\", \",\" ou \"],\"ds\":[\" ou \",\", \",\", \",\" ou \"],\"dn\":[\" ou \",\", \",\", \",\" ou \"],\"ul\":[\" et \",\", \",\", \",\" et \"],\"us\":[\" et \",\", \",\", \",\" et \"],\"un\":[\" \",\" \",\" \",\" \"]}}",
		"es": "{\"n\":{\"dec\":\",\",\"grp\":\".\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":2,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#\xA0%\",\"-#\xA0%\"],\"c\":[\"#\xA0¤\",\"-#\xA0¤\"],\"sym\":{\"USD\":\"US$\",\"EUR\":\"€\"},\"nsym\":{\"USD\":\"$\",\"GBP\":\"£\",\"JPY\":\"¥\",\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"$\",\"TRY\":\"₺\",\"KRW\":\"₩\"},\"k\":{\"s\":[0,0,0,[3,{\"other\":\"#\xA0mil\"}],[3,{\"other\":\"#\xA0mil\"}],[3,{\"other\":\"#\xA0mil\"}],[6,{\"other\":\"#\xA0M\"}],[6,{\"other\":\"#\xA0M\"}],[6,{\"other\":\"#\xA0M\"}],[6,{\"other\":\"#\xA0M\"}],[9,{\"other\":\"#\xA0mil\xA0M\"}],[9,{\"other\":\"#\xA0mil\xA0M\"}],[12,{\"other\":\"#\xA0B\"}],[12,{\"other\":\"#\xA0B\"}],[12,{\"other\":\"#\xA0B\"}]],\"l\":[0,0,0,[3,{\"other\":\"# mil\"}],[3,{\"other\":\"# mil\"}],[3,{\"other\":\"# mil\"}],[6,{\"other\":\"# millones\",\"one\":\"# millón\"}],[6,{\"other\":\"# millones\"}],[6,{\"other\":\"# millones\"}],[9,{\"other\":\"# mil millones\"}],[9,{\"other\":\"# mil millones\"}],[9,{\"other\":\"# mil millones\"}],[12,{\"other\":\"# billones\",\"one\":\"# billón\"}],[12,{\"other\":\"# billones\"}],[12,{\"other\":\"# billones\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"tiempo universal coordinado\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"enero\",\"febrero\",\"marzo\",\"abril\",\"mayo\",\"junio\",\"julio\",\"agosto\",\"septiembre\",\"octubre\",\"noviembre\",\"diciembre\"],\"s\":[\"ene\",\"feb\",\"mar\",\"abr\",\"may\",\"jun\",\"jul\",\"ago\",\"sept\",\"oct\",\"nov\",\"dic\"],\"n\":[\"E\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"domingo\",\"lunes\",\"martes\",\"miércoles\",\"jueves\",\"viernes\",\"sábado\"],\"s\":[\"dom\",\"lun\",\"mar\",\"mié\",\"jue\",\"vie\",\"sáb\"],\"n\":[\"D\",\"L\",\"M\",\"X\",\"J\",\"V\",\"S\"]},\"am\":\"a.\xA0m.\",\"pm\":\"p.\xA0m.\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE}, {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"Hm\":\"{EEE}, {0}\",\"hm\":\"{EEE}, {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE}, {0}\"}],\"wx\":{},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{d}/{M}\",\"{MM}\",\"{MMMM}\",\"{d} de {MMMM}\",\"{dd} de {MMMM}\",\"{MMM}\",\"{d} {MMM}\",\"{dd} {MMM}\",\"{MMMMM}\",\"{d} {MMMMM}\",\"{dd} {MMMMM}\",\"{y}\",\"{y} (día: {d})\",\"{y} (día: {dd})\",\"{M}/{y}\",\"{d}/{M}/{y}\",\"{dd}/{M}/{y}\",\"{d}/{MM}/{y}\",\"{dd}/{MM}/{y}\",\"{MMMM} de {y}\",\"{d} de {MMMM} de {y}\",\"{dd} de {MMMM} de {y}\",\"{MMM} {y}\",\"{d} {MMM} {y}\",\"{dd} {MMM} {y}\",\"{MMMMM} {y}\",\"{d} {MMMMM} {y}\",\"{dd} {MMMMM} {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (día: {dd})\",\"{M}/{yy}\",\"{d}/{M}/{yy}\",\"{dd}/{M}/{yy}\",\"{d}/{MM}/{yy}\",\"{dd}/{MM}/{yy}\",\"{MMMM} de {yy}\",\"{d} de {MMMM} de {yy}\",\"{dd} de {MMMM} de {yy}\",\"{MMM} {yy}\",\"{d} {MMM} {yy}\",\"{dd} {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d} {MMMMM} {yy}\",\"{dd} {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE} {d}\",\"{EEEE} {dd}\",\"{M} {EEEE}\",\"{EEEE}, {d}/{M}\",\"{EEEE}, {dd}/{M}\",\"{MM} {EEEE}\",\"{EEEE}, {d}/{MM}\",\"{EEEE}, {dd}/{MM}\",\"{MMMM} {EEEE}\",\"{EEEE}, {d} de {MMMM}\",\"{EEEE}, {dd} de {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE}, {d} {MMM}\",\"{EEEE}, {dd} {MMM}\",\"{EEEE} (mes: {MMMMM})\",\"{EEEE}, {d} {MMMMM}\",\"{EEEE}, {dd} {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE} {d}\",\"{y} {EEEE} {dd}\",\"{M}/{y} {EEEE}\",\"{EEEE}, {d}/{M}/{y}\",\"{EEEE}, {dd}/{M}/{y}\",\"{EEEE}, {d}/{MM}/{y}\",\"{EEEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEEE}\",\"{EEEE}, {d} de {MMMM} de {y}\",\"{EEEE}, {dd} de {MMMM} de {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE}, {d} de {MMM} de {y}\",\"{EEEE}, {dd} de {MMM} de {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE}, {d} de {MMMMM} de {y}\",\"{EEEE}, {dd} de {MMMMM} de {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE} {d}\",\"{yy} {EEEE} {dd}\",\"{M}/{yy} {EEEE}\",\"{EEEE}, {d}/{M}/{yy}\",\"{EEEE}, {dd}/{M}/{yy}\",\"{EEEE}, {d}/{MM}/{yy}\",\"{EEEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEEE}\",\"{EEEE}, {d} de {MMMM} de {yy}\",\"{EEEE}, {dd} de {MMMM} de {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE}, {d} de {MMM} de {yy}\",\"{EEEE}, {dd} de {MMM} de {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE}, {d} de {MMMMM} de {yy}\",\"{EEEE}, {dd} de {MMMMM} de {yy}\",\"{EEE}\",\"{EEE} {d}\",\"{EEE} {dd}\",\"{M} {EEE}\",\"{EEE}, {d}/{M}\",\"{EEE}, {dd}/{M}\",\"{EEE} (mes: {MM})\",\"{EEE}, {d}/{MM}\",\"{EEE}, {dd}/{MM}\",\"{EEE} (mes: {MMMM})\",\"{EEE}, {d} de {MMMM}\",\"{EEE}, {dd} de {MMMM}\",\"{MMM} {EEE}\",\"{EEE}, {d} {MMM}\",\"{EEE}, {dd} {MMM}\",\"{EEE} (mes: {MMMMM})\",\"{EEE}, {d} {MMMMM}\",\"{EEE}, {dd} {MMMMM}\",\"{y} {EEE}\",\"{y} {EEE} {d}\",\"{y} {EEE} {dd}\",\"{M}/{y} {EEE}\",\"{EEE}, {d}/{M}/{y}\",\"{EEE}, {dd}/{M}/{y}\",\"{EEE}, {d}/{MM}/{y}\",\"{EEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEE}\",\"{EEE}, {d} de {MMMM} de {y}\",\"{EEE}, {dd} de {MMMM} de {y}\",\"{MMM} {y} {EEE}\",\"{EEE}, {d} {MMM} {y}\",\"{EEE}, {dd} {MMM} {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE}, {d} {MMMMM} {y}\",\"{EEE}, {dd} {MMMMM} {y}\",\"{yy} {EEE}\",\"{yy} {EEE} {d}\",\"{yy} {EEE} {dd}\",\"{M}/{yy} {EEE}\",\"{EEE}, {d}/{M}/{yy}\",\"{EEE}, {dd}/{M}/{yy}\",\"{EEE}, {d}/{MM}/{yy}\",\"{EEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEE}\",\"{EEE}, {d} de {MMMM} de {yy}\",\"{EEE}, {dd} de {MMMM} de {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE}, {d} {MMM} {yy}\",\"{EEE}, {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE}, {d} {MMMMM} {yy}\",\"{EEE}, {dd} {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE} {d}\",\"{EEEEE} {dd}\",\"{M} {EEEEE}\",\"{EEEEE}, {d}/{M}\",\"{EEEEE}, {dd}/{M}\",\"{MM} {EEEEE}\",\"{EEEEE}, {d}/{MM}\",\"{EEEEE}, {dd}/{MM}\",\"{MMMM} {EEEEE}\",\"{EEEEE}, {d} de {MMMM}\",\"{EEEEE}, {dd} de {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE}, {d} {MMM}\",\"{EEEEE}, {dd} {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE}, {d} {MMMMM}\",\"{EEEEE}, {dd} {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE} {d}\",\"{y} {EEEEE} {dd}\",\"{M}/{y} {EEEEE}\",\"{EEEEE}, {d}/{M}/{y}\",\"{EEEEE}, {dd}/{M}/{y}\",\"{EEEEE}, {d}/{MM}/{y}\",\"{EEEEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEEEE}\",\"{EEEEE}, {d} de {MMMM} de {y}\",\"{EEEEE}, {dd} de {MMMM} de {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE}, {d} {MMM} {y}\",\"{EEEEE}, {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE}, {d} {MMMMM} {y}\",\"{EEEEE}, {dd} {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE} {d}\",\"{yy} {EEEEE} {dd}\",\"{M}/{yy} {EEEEE}\",\"{EEEEE}, {d}/{M}/{yy}\",\"{EEEEE}, {dd}/{M}/{yy}\",\"{EEEEE}, {d}/{MM}/{yy}\",\"{EEEEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEEEE}\",\"{EEEEE}, {d} de {MMMM} de {yy}\",\"{EEEEE}, {dd} de {MMMM} de {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE}, {d} {MMM} {yy}\",\"{EEEEE}, {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE}, {d} {MMMMM} {yy}\",\"{EEEEE}, {dd} {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAEAFAEAEAGAHAIAJAKALAMANAOAPAQARASATAUASAVAWAXAYAZAaAbAcAdAeAfAgAhAiAjAkAlAjAmAnAoApAqArAsAtAuAvAwAxAyAzA0A1A2A3A4A5A6A7A8A9A+A/BABBBCBDBEBFBGBHBIBGBJBKBLBMBNBOBPBQBRBSBTBUBVBWBXBYBZBXBaBbBcBdBeBfBgBhBiBjBkBlBmBnBoBpBqBrBsBtBuBvBwBxByBzB0B1B2B3B4B5B6B7B8B6B9B+B/CACBCCCDCECFCGCHCICJCKCLCMCNCLCOCPCQCRCSCTCUCVCWCXCYCZCaCbCcCdCeCfCgChCiCjCkClCmCnCoCpCqCrCsCtCuCvCwCuCxCyCzC0C1C2C3C4C5C6C7C8C9C+C/DADBC/DCDDDEDFDGDHDIDJDKDLDM\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{H}\",\"{H} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{H} (segundo: {s})\",\"{h} {a} (segundo: {s})\",\"{H}:{mm}\",\"{H}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{H}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{HH}\",\"{HH} {z}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (hora: {HH})\",\"{hh} {a} (segundo: {s})\",\"{HH} (segundo: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTOPQROPSTUVSTSTUVSTWXYZWXaabbaaccbbccdefgdehijkhihijkhidefgdehijkhihijkhi\"},\"g\":[\"{1}, {0}\"],\"gi\":\"-00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\",\"ds\":[\"{EEEE}, {d} de {MMMM} de {y}\",\"{d} de {MMMM} de {y}\",\"{d} {MMM} {y}\",\"{d}/{M}/{yy}\"],\"ts\":[\"{H}:{mm}:{ss} ({zzzz})\",\"{H}:{mm}:{ss} {z}\",\"{H}:{mm}:{ss}\",\"{H}:{mm}\"],\"sg\":[\"{1}, {0}\",\"{1}, {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"dentro de {0} año\",\"other\":\"dentro de {0} años\"},\"p\":{\"one\":\"hace {0} año\",\"other\":\"hace {0} años\"},\"a\":{\"0\":\"este año\",\"1\":\"el próximo año\",\"-1\":\"el año pasado\"}},\"quarter\":{\"f\":{\"one\":\"dentro de {0} trimestre\",\"other\":\"dentro de {0} trimestres\"},\"p\":{\"one\":\"hace {0} trimestre\",\"other\":\"hace {0} trimestres\"},\"a\":{\"0\":\"este trimestre\",\"1\":\"el próximo trimestre\",\"-1\":\"el trimestre pasado\"}},\"month\":{\"f\":{\"one\":\"dentro de {0} mes\",\"other\":\"dentro de {0} meses\"},\"p\":{\"one\":\"hace {0} mes\",\"other\":\"hace {0} meses\"},\"a\":{\"0\":\"este mes\",\"1\":\"el próximo mes\",\"-1\":\"el mes pasado\"}},\"week\":{\"f\":{\"one\":\"dentro de {0} semana\",\"other\":\"dentro de {0} semanas\"},\"p\":{\"one\":\"hace {0} semana\",\"other\":\"hace {0} semanas\"},\"a\":{\"0\":\"esta semana\",\"1\":\"la próxima semana\",\"-1\":\"la semana pasada\"}},\"day\":{\"f\":{\"one\":\"dentro de {0} día\",\"other\":\"dentro de {0} días\"},\"p\":{\"one\":\"hace {0} día\",\"other\":\"hace {0} días\"},\"a\":{\"0\":\"hoy\",\"1\":\"mañana\",\"2\":\"pasado mañana\",\"-2\":\"anteayer\",\"-1\":\"ayer\"}},\"hour\":{\"f\":{\"one\":\"dentro de {0} hora\",\"other\":\"dentro de {0} horas\"},\"p\":{\"one\":\"hace {0} hora\",\"other\":\"hace {0} horas\"},\"a\":{\"0\":\"esta hora\"}},\"minute\":{\"f\":{\"one\":\"dentro de {0} minuto\",\"other\":\"dentro de {0} minutos\"},\"p\":{\"one\":\"hace {0} minuto\",\"other\":\"hace {0} minutos\"},\"a\":{\"0\":\"este minuto\"}},\"second\":{\"f\":{\"one\":\"dentro de {0} segundo\",\"other\":\"dentro de {0} segundos\"},\"p\":{\"one\":\"hace {0} segundo\",\"other\":\"hace {0} segundos\"},\"a\":{\"0\":\"ahora\"}}},\"s\":{\"year\":{\"f\":{\"other\":\"dentro de {0} a\"},\"p\":{\"other\":\"hace {0} a\"},\"a\":{\"0\":\"este año\",\"1\":\"el próximo año\",\"-1\":\"el año pasado\"}},\"quarter\":{\"f\":{\"other\":\"dentro de {0} trim.\"},\"p\":{\"other\":\"hace {0} trim.\"},\"a\":{\"0\":\"este trimestre\",\"1\":\"el próximo trimestre\",\"-1\":\"el trimestre pasado\"}},\"month\":{\"f\":{\"other\":\"dentro de {0} m\"},\"p\":{\"other\":\"hace {0} m\"},\"a\":{\"0\":\"este mes\",\"1\":\"el próximo mes\",\"-1\":\"el mes pasado\"}},\"week\":{\"f\":{\"other\":\"dentro de {0} sem.\"},\"p\":{\"other\":\"hace {0} sem.\"},\"a\":{\"0\":\"esta sem.\",\"1\":\"próx. sem.\",\"-1\":\"sem. ant.\"}},\"day\":{\"f\":{\"other\":\"dentro de {0} d\"},\"p\":{\"other\":\"hace {0} d\"},\"a\":{\"0\":\"hoy\",\"1\":\"mañana\",\"2\":\"pasado mañana\",\"-2\":\"anteayer\",\"-1\":\"ayer\"}},\"hour\":{\"f\":{\"other\":\"dentro de {0} h\"},\"p\":{\"other\":\"hace {0} h\"},\"a\":{\"0\":\"esta hora\"}},\"minute\":{\"f\":{\"other\":\"dentro de {0} min\"},\"p\":{\"other\":\"hace {0} min\"},\"a\":{\"0\":\"este minuto\"}},\"second\":{\"f\":{\"other\":\"dentro de {0} s\"},\"p\":{\"other\":\"hace {0} s\"},\"a\":{\"0\":\"ahora\"}}}},\"l\":{\"cl\":[\" y \",\", \",\", \",\" y \"],\"cs\":[\" y \",\", \",\", \",\" y \"],\"cn\":[\" y \",\", \",\", \",\" y \"],\"dl\":[\" o \",\", \",\", \",\" o \"],\"ds\":[\" o \",\", \",\", \",\" o \"],\"dn\":[\" o \",\", \",\", \",\" o \"],\"ul\":[\" y \",\", \",\", \",\" y \"],\"us\":[\" y \",\", \",\", \",\", \"],\"un\":[\" \",\" \",\" \",\" \"]}}",
		"it": "{\"n\":{\"dec\":\",\",\"grp\":\".\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":2,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#%\",\"-#%\"],\"c\":[\"#\xA0¤\",\"-#\xA0¤\"],\"sym\":{\"EUR\":\"€\",\"GBP\":\"£\",\"CAD\":\"CA$\",\"AUD\":\"A$\",\"CNY\":\"CN¥\"},\"nsym\":{\"USD\":\"$\",\"JPY\":\"¥\",\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"NKr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"$\",\"TRY\":\"₺\",\"KRW\":\"₩\"},\"k\":{\"s\":[0,0,0,0,0,0,[6,{\"other\":\"#\xA0Mln\"}],[6,{\"other\":\"#\xA0Mln\"}],[6,{\"other\":\"#\xA0Mln\"}],[9,{\"other\":\"#\xA0Mld\"}],[9,{\"other\":\"#\xA0Mld\"}],[9,{\"other\":\"#\xA0Mld\"}],[12,{\"other\":\"#\xA0Bln\"}],[12,{\"other\":\"#\xA0Bln\"}],[12,{\"other\":\"#\xA0Bln\"}]],\"l\":[0,0,0,[3,{\"other\":\"# mila\",\"one\":\"mille\"}],[3,{\"other\":\"# mila\"}],[3,{\"other\":\"# mila\"}],[6,{\"other\":\"# milioni\",\"one\":\"# milione\"}],[6,{\"other\":\"# milioni\"}],[6,{\"other\":\"# milioni\"}],[9,{\"other\":\"# miliardi\",\"one\":\"# miliardo\"}],[9,{\"other\":\"# miliardi\"}],[9,{\"other\":\"# miliardi\"}],[12,{\"other\":\"# mila miliardi\",\"one\":\"# mille miliardi\"}],[12,{\"other\":\"# mila miliardi\"}],[12,{\"other\":\"# mila miliardi\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"Tempo coordinato universale\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"gennaio\",\"febbraio\",\"marzo\",\"aprile\",\"maggio\",\"giugno\",\"luglio\",\"agosto\",\"settembre\",\"ottobre\",\"novembre\",\"dicembre\"],\"s\":[\"gen\",\"feb\",\"mar\",\"apr\",\"mag\",\"giu\",\"lug\",\"ago\",\"set\",\"ott\",\"nov\",\"dic\"],\"n\":[\"G\",\"F\",\"M\",\"A\",\"M\",\"G\",\"L\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"domenica\",\"lunedì\",\"martedì\",\"mercoledì\",\"giovedì\",\"venerdì\",\"sabato\"],\"s\":[\"dom\",\"lun\",\"mar\",\"mer\",\"gio\",\"ven\",\"sab\"],\"n\":[\"D\",\"L\",\"M\",\"M\",\"G\",\"V\",\"S\"]},\"am\":\"AM\",\"pm\":\"PM\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE} {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"Hm\":\"{EEE}, {0}\",\"hm\":\"{EEE} {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE} {0}\"}],\"wx\":{\"72\":\"{EEEE} {HH}:{mm}\",\"75\":\"{EEEE}, {h}:{mm} {a} {z}\",\"76\":\"{EEEE} {HH}:{mm}\",\"78\":\"{EEEE} {HH}:{mm}:{ss}\",\"81\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"82\":\"{EEEE} {HH}:{mm}:{ss}\",\"84\":\"{EEEE} {HH}:{mm}:{ss}\",\"87\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"88\":\"{EEEE} {HH}:{mm}:{ss}\",\"90\":\"{EEEE} {HH}:{mm}\",\"93\":\"{EEEE}, {h}:{mm} {a} {z}\",\"94\":\"{EEEE} {HH}:{mm}\",\"96\":\"{EEEE} {HH}:{mm}:{ss}\",\"99\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"100\":\"{EEEE} {HH}:{mm}:{ss}\",\"102\":\"{EEEE} {HH}:{mm}:{ss}\",\"105\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"106\":\"{EEEE} {HH}:{mm}:{ss}\",\"126\":\"{EEEE} {HH}:{mm}\",\"129\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"130\":\"{EEEE} {HH}:{mm}\",\"132\":\"{EEEE} {HH}:{mm}:{ss}\",\"135\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"136\":\"{EEEE} {HH}:{mm}:{ss}\",\"138\":\"{EEEE} {HH}:{mm}:{ss}\",\"141\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"142\":\"{EEEE} {HH}:{mm}:{ss}\",\"144\":\"{EEEE} {HH}:{mm}\",\"147\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"148\":\"{EEEE} {HH}:{mm}\",\"150\":\"{EEEE} {HH}:{mm}:{ss}\",\"153\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"154\":\"{EEEE} {HH}:{mm}:{ss}\",\"156\":\"{EEEE} {HH}:{mm}:{ss}\",\"159\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"160\":\"{EEEE} {HH}:{mm}:{ss}\",\"234\":\"{EEE} {HH}:{mm}\",\"237\":\"{EEE}, {h}:{mm} {a} {z}\",\"238\":\"{EEE} {HH}:{mm}\",\"240\":\"{EEE} {HH}:{mm}:{ss}\",\"243\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"244\":\"{EEE} {HH}:{mm}:{ss}\",\"246\":\"{EEE} {HH}:{mm}:{ss}\",\"249\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"250\":\"{EEE} {HH}:{mm}:{ss}\",\"252\":\"{EEE} {HH}:{mm}\",\"255\":\"{EEE}, {h}:{mm} {a} {z}\",\"256\":\"{EEE} {HH}:{mm}\",\"258\":\"{EEE} {HH}:{mm}:{ss}\",\"261\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"262\":\"{EEE} {HH}:{mm}:{ss}\",\"264\":\"{EEE} {HH}:{mm}:{ss}\",\"267\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"268\":\"{EEE} {HH}:{mm}:{ss}\",\"288\":\"{EEE} {HH}:{mm}\",\"291\":\"{EEE}, {hh}:{mm} {a} {z}\",\"292\":\"{EEE} {HH}:{mm}\",\"294\":\"{EEE} {HH}:{mm}:{ss}\",\"297\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"298\":\"{EEE} {HH}:{mm}:{ss}\",\"300\":\"{EEE} {HH}:{mm}:{ss}\",\"303\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"304\":\"{EEE} {HH}:{mm}:{ss}\",\"306\":\"{EEE} {HH}:{mm}\",\"309\":\"{EEE}, {hh}:{mm} {a} {z}\",\"310\":\"{EEE} {HH}:{mm}\",\"312\":\"{EEE} {HH}:{mm}:{ss}\",\"315\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"316\":\"{EEE} {HH}:{mm}:{ss}\",\"318\":\"{EEE} {HH}:{mm}:{ss}\",\"321\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"322\":\"{EEE} {HH}:{mm}:{ss}\",\"396\":\"{EEEEE} {HH}:{mm}\",\"399\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"400\":\"{EEEEE} {HH}:{mm}\",\"402\":\"{EEEEE} {HH}:{mm}:{ss}\",\"405\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"406\":\"{EEEEE} {HH}:{mm}:{ss}\",\"408\":\"{EEEEE} {HH}:{mm}:{ss}\",\"411\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"412\":\"{EEEEE} {HH}:{mm}:{ss}\",\"414\":\"{EEEEE} {HH}:{mm}\",\"417\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"418\":\"{EEEEE} {HH}:{mm}\",\"420\":\"{EEEEE} {HH}:{mm}:{ss}\",\"423\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"424\":\"{EEEEE} {HH}:{mm}:{ss}\",\"426\":\"{EEEEE} {HH}:{mm}:{ss}\",\"429\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"430\":\"{EEEEE} {HH}:{mm}:{ss}\",\"450\":\"{EEEEE} {HH}:{mm}\",\"453\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"454\":\"{EEEEE} {HH}:{mm}\",\"456\":\"{EEEEE} {HH}:{mm}:{ss}\",\"459\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"460\":\"{EEEEE} {HH}:{mm}:{ss}\",\"462\":\"{EEEEE} {HH}:{mm}:{ss}\",\"465\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"466\":\"{EEEEE} {HH}:{mm}:{ss}\",\"468\":\"{EEEEE} {HH}:{mm}\",\"471\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"472\":\"{EEEEE} {HH}:{mm}\",\"474\":\"{EEEEE} {HH}:{mm}:{ss}\",\"477\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"478\":\"{EEEEE} {HH}:{mm}:{ss}\",\"480\":\"{EEEEE} {HH}:{mm}:{ss}\",\"483\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"484\":\"{EEEEE} {HH}:{mm}:{ss}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{dd}/{MM}\",\"{MM}\",\"{MMMM}\",\"{d} {MMMM}\",\"{dd} {MMMM}\",\"{MMM}\",\"{d} {MMM}\",\"{dd} {MMM}\",\"{MMMMM}\",\"{d} {MMMMM}\",\"{dd} {MMMMM}\",\"{y}\",\"{y} (giorno: {d})\",\"{y} (giorno: {dd})\",\"{MM}/{y}\",\"{dd}/{MM}/{y}\",\"{MMMM} {y}\",\"{d} {MMMM} {y}\",\"{dd} {MMMM} {y}\",\"{MMM} {y}\",\"{d} {MMM} {y}\",\"{dd} {MMM} {y}\",\"{MMMMM} {y}\",\"{d} {MMMMM} {y}\",\"{dd} {MMMMM} {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (giorno: {dd})\",\"{MM}/{yy}\",\"{dd}/{MM}/{yy}\",\"{dd}/{M}/{yy}\",\"{d}/{MM}/{yy}\",\"{MMMM} {yy}\",\"{d} {MMMM} {yy}\",\"{dd} {MMMM} {yy}\",\"{MMM} {yy}\",\"{d} {MMM} {yy}\",\"{dd} {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d} {MMMMM} {yy}\",\"{dd} {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE} {d}\",\"{EEEE} {dd}\",\"{M} {EEEE}\",\"{EEEE} {dd}/{MM}\",\"{MM} {EEEE}\",\"{MMMM} {EEEE}\",\"{EEEE} {d} {MMMM}\",\"{EEEE} {dd} {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE} {d} {MMM}\",\"{EEEE} {dd} {MMM}\",\"{EEEE} (mese: {MMMMM})\",\"{EEEE} {d} {MMMMM}\",\"{EEEE} {dd} {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE} {d}\",\"{y} {EEEE} {dd}\",\"{MM}/{y} {EEEE}\",\"{EEEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMM} {y}\",\"{EEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE} {d} {MMM} {y}\",\"{EEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMMM} {y}\",\"{EEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE} {d}\",\"{yy} {EEEE} {dd}\",\"{MM}/{yy} {EEEE}\",\"{EEEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMM} {yy}\",\"{EEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE} {d} {MMM} {yy}\",\"{EEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMMM} {yy}\",\"{EEEE} {dd} {MMMMM} {yy}\",\"{EEE}\",\"{EEE} {d}\",\"{EEE} {dd}\",\"{M} {EEE}\",\"{EEE} {dd}/{MM}\",\"{EEE} (mese: {MM})\",\"{EEE} (mese: {MMMM})\",\"{EEE} {d} {MMMM}\",\"{EEE} {dd} {MMMM}\",\"{MMM} {EEE}\",\"{EEE} {d} {MMM}\",\"{EEE} {dd} {MMM}\",\"{EEE} (mese: {MMMMM})\",\"{EEE} {d} {MMMMM}\",\"{EEE} {dd} {MMMMM}\",\"{y} {EEE}\",\"{y} {EEE} {d}\",\"{y} {EEE} {dd}\",\"{MM}/{y} {EEE}\",\"{EEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEE}\",\"{EEE} {d} {MMMM} {y}\",\"{EEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEE}\",\"{EEE} {d} {MMM} {y}\",\"{EEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE} {d} {MMMMM} {y}\",\"{EEE} {dd} {MMMMM} {y}\",\"{yy} {EEE}\",\"{yy} {EEE} {d}\",\"{yy} {EEE} {dd}\",\"{MM}/{yy} {EEE}\",\"{EEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEE}\",\"{EEE} {d} {MMMM} {yy}\",\"{EEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE} {d} {MMM} {yy}\",\"{EEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE} {d} {MMMMM} {yy}\",\"{EEE} {dd} {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE} {d}\",\"{EEEEE} {dd}\",\"{M} {EEEEE}\",\"{EEEEE} {dd}/{MM}\",\"{MM} {EEEEE}\",\"{MMMM} {EEEEE}\",\"{EEEEE} {d} {MMMM}\",\"{EEEEE} {dd} {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE} {d} {MMM}\",\"{EEEEE} {dd} {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE} {d} {MMMMM}\",\"{EEEEE} {dd} {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE} {d}\",\"{y} {EEEEE} {dd}\",\"{MM}/{y} {EEEEE}\",\"{EEEEE} {dd}/{MM}/{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMM} {y}\",\"{EEEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMM} {y}\",\"{EEEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {y}\",\"{EEEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE} {d}\",\"{yy} {EEEEE} {dd}\",\"{MM}/{yy} {EEEEE}\",\"{EEEEE} {dd}/{MM}/{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMM} {yy}\",\"{EEEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMM} {yy}\",\"{EEEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {yy}\",\"{EEEEE} {dd} {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAEAFAEAEAGAHAIAJAKALAMANAOAPAQARASATATASATATAUAVAWAXAYAZAaAbAcAdAeAfAgAhAiAgAjAhAkAlAmAnAoApAqArAsAtAuAvAwAxAxAyAxAxAzA0A1A2A3A4A5A6A7A8A9A+A/BABAA/BABABBBCBDBEBFBGBHBIBJBKBLBMBNBOBOBNBOBOBPBQBRBSBTBUBVBWBXBYBZBaBbBcBcBdBcBcBeBfBgBhBiBjBkBlBmBnBoBpBqBrBrBqBrBrBsBtBuBvBwBxByBzB0B1B2B3B4B5B5B4B5B5B6B7B8B9B+B/CACBCCCDCECFCGCHCHCICHCHCJCKCLCMCNCOCPCQCRCSCTCUCVCWCWCVCWCWCXCYCZCaCbCcCdCeCfCgChCiCjCkCkCjCkCkClCmCnCoCpCqCrCsCt\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH}\",\"{HH} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH} (secondo: {s})\",\"{h} {a} (secondo: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (ora: {HH})\",\"{hh} {a} (secondo: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1}, {0}\",\"{1} alle ore {0}\",\"{1} 0{0}\"],\"gi\":\"-00000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000\",\"ds\":[\"{EEEE} {d} {MMMM} {y}\",\"{d} {MMMM} {y}\",\"{d} {MMM} {y}\",\"{dd}/{MM}/{yy}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"],\"sg\":[\"{1} alle ore {0}\",\"{1} alle ore {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"tra {0} anno\",\"other\":\"tra {0} anni\"},\"p\":{\"one\":\"{0} anno fa\",\"other\":\"{0} anni fa\"},\"a\":{\"0\":\"quest’anno\",\"1\":\"anno prossimo\",\"-1\":\"anno scorso\"}},\"quarter\":{\"f\":{\"one\":\"tra {0} trimestre\",\"other\":\"tra {0} trimestri\"},\"p\":{\"one\":\"{0} trimestre fa\",\"other\":\"{0} trimestri fa\"},\"a\":{\"0\":\"questo trimestre\",\"1\":\"trimestre prossimo\",\"-1\":\"trimestre scorso\"}},\"month\":{\"f\":{\"one\":\"tra {0} mese\",\"other\":\"tra {0} mesi\"},\"p\":{\"one\":\"{0} mese fa\",\"other\":\"{0} mesi fa\"},\"a\":{\"0\":\"questo mese\",\"1\":\"mese prossimo\",\"-1\":\"mese scorso\"}},\"week\":{\"f\":{\"one\":\"tra {0} settimana\",\"other\":\"tra {0} settimane\"},\"p\":{\"one\":\"{0} settimana fa\",\"other\":\"{0} settimane fa\"},\"a\":{\"0\":\"questa settimana\",\"1\":\"settimana prossima\",\"-1\":\"settimana scorsa\"}},\"day\":{\"f\":{\"one\":\"tra {0} giorno\",\"other\":\"tra {0} giorni\"},\"p\":{\"one\":\"{0} giorno fa\",\"other\":\"{0} giorni fa\"},\"a\":{\"0\":\"oggi\",\"1\":\"domani\",\"2\":\"dopodomani\",\"-2\":\"l’altro ieri\",\"-1\":\"ieri\"}},\"hour\":{\"f\":{\"one\":\"tra {0} ora\",\"other\":\"tra {0} ore\"},\"p\":{\"one\":\"{0} ora fa\",\"other\":\"{0} ore fa\"},\"a\":{\"0\":\"quest’ora\"}},\"minute\":{\"f\":{\"one\":\"tra {0} minuto\",\"other\":\"tra {0} minuti\"},\"p\":{\"one\":\"{0} minuto fa\",\"other\":\"{0} minuti fa\"},\"a\":{\"0\":\"questo minuto\"}},\"second\":{\"f\":{\"one\":\"tra {0} secondo\",\"other\":\"tra {0} secondi\"},\"p\":{\"one\":\"{0} secondo fa\",\"other\":\"{0} secondi fa\"},\"a\":{\"0\":\"ora\"}}},\"s\":{\"year\":{\"f\":{\"one\":\"tra {0} anno\",\"other\":\"tra {0} anni\"},\"p\":{\"one\":\"{0} anno fa\",\"other\":\"{0} anni fa\"},\"a\":{\"0\":\"quest’anno\",\"1\":\"anno prossimo\",\"-1\":\"anno scorso\"}},\"quarter\":{\"f\":{\"other\":\"tra {0} trim.\"},\"p\":{\"other\":\"{0} trim. fa\"},\"a\":{\"0\":\"questo trim.\",\"1\":\"trim. prossimo\",\"-1\":\"trim. scorso\"}},\"month\":{\"f\":{\"one\":\"tra {0} mese\",\"other\":\"tra {0} mesi\"},\"p\":{\"one\":\"{0} mese fa\",\"other\":\"{0} mesi fa\"},\"a\":{\"0\":\"questo mese\",\"1\":\"mese prossimo\",\"-1\":\"mese scorso\"}},\"week\":{\"f\":{\"other\":\"tra {0} sett.\"},\"p\":{\"other\":\"{0} sett. fa\"},\"a\":{\"0\":\"questa sett.\",\"1\":\"sett. prossima\",\"-1\":\"sett. scorsa\"}},\"day\":{\"f\":{\"one\":\"tra {0} g\",\"other\":\"tra {0} gg\"},\"p\":{\"one\":\"{0} g fa\",\"other\":\"{0} gg fa\"},\"a\":{\"0\":\"oggi\",\"1\":\"domani\",\"2\":\"dopodomani\",\"-2\":\"l’altro ieri\",\"-1\":\"ieri\"}},\"hour\":{\"f\":{\"other\":\"tra {0} h\"},\"p\":{\"other\":\"{0} h fa\"},\"a\":{\"0\":\"quest’ora\"}},\"minute\":{\"f\":{\"other\":\"tra {0} min\"},\"p\":{\"other\":\"{0} min fa\"},\"a\":{\"0\":\"questo minuto\"}},\"second\":{\"f\":{\"other\":\"tra {0} sec.\"},\"p\":{\"other\":\"{0} sec. fa\"},\"a\":{\"0\":\"ora\"}}},\"n\":{\"year\":{\"f\":{\"one\":\"tra {0} anno\",\"other\":\"tra {0} anni\"},\"p\":{\"one\":\"{0} anno fa\",\"other\":\"{0} anni fa\"},\"a\":{\"0\":\"quest’anno\",\"1\":\"anno prossimo\",\"-1\":\"anno scorso\"}},\"quarter\":{\"f\":{\"other\":\"tra {0} trim.\"},\"p\":{\"other\":\"{0} trim. fa\"},\"a\":{\"0\":\"questo trim.\",\"1\":\"trim. prossimo\",\"-1\":\"trim. scorso\"}},\"month\":{\"f\":{\"one\":\"tra {0} mese\",\"other\":\"tra {0} mesi\"},\"p\":{\"one\":\"{0} mese fa\",\"other\":\"{0} mesi fa\"},\"a\":{\"0\":\"questo mese\",\"1\":\"mese prossimo\",\"-1\":\"mese scorso\"}},\"week\":{\"f\":{\"other\":\"tra {0} sett.\"},\"p\":{\"other\":\"{0} sett. fa\"},\"a\":{\"0\":\"questa sett.\",\"1\":\"sett. prossima\",\"-1\":\"sett. scorsa\"}},\"day\":{\"f\":{\"one\":\"tra {0} g\",\"other\":\"tra {0} gg\"},\"p\":{\"one\":\"{0} g fa\",\"other\":\"{0} gg fa\"},\"a\":{\"0\":\"oggi\",\"1\":\"domani\",\"2\":\"dopodomani\",\"-2\":\"l’altro ieri\",\"-1\":\"ieri\"}},\"hour\":{\"f\":{\"other\":\"tra {0} h\"},\"p\":{\"other\":\"{0} h fa\"},\"a\":{\"0\":\"quest’ora\"}},\"minute\":{\"f\":{\"other\":\"tra {0} min\"},\"p\":{\"other\":\"{0} min fa\"},\"a\":{\"0\":\"questo minuto\"}},\"second\":{\"f\":{\"other\":\"tra {0} s\"},\"p\":{\"other\":\"{0} s fa\"},\"a\":{\"0\":\"ora\"}}}},\"l\":{\"cl\":[\" e \",\", \",\", \",\" e \"],\"cs\":[\" e \",\", \",\", \",\" e \"],\"cn\":[\" e \",\", \",\", \",\" e \"],\"dl\":[\" o \",\", \",\", \",\" o \"],\"ds\":[\" o \",\", \",\", \",\" o \"],\"dn\":[\" o \",\", \",\", \",\" o \"],\"ul\":[\" e \",\", \",\", \",\" e \"],\"us\":[\" e \",\", \",\", \",\" e \"],\"un\":[\" \",\" \",\" \",\" \"]}}",
		"nl": "{\"n\":{\"dec\":\",\",\"grp\":\".\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#%\",\"-#%\"],\"c\":[\"¤\xA0#\",\"¤\xA0-#\"],\"sym\":{\"USD\":\"US$\",\"EUR\":\"€\",\"GBP\":\"£\",\"JPY\":\"JP¥\",\"CAD\":\"C$\",\"AUD\":\"AU$\",\"CNY\":\"CN¥\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"MX$\",\"KRW\":\"₩\"},\"nsym\":{\"USD\":\"$\",\"JPY\":\"¥\",\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,[3,{\"other\":\"#K\"}],[3,{\"other\":\"#K\"}],[3,{\"other\":\"#K\"}],[6,{\"other\":\"#\xA0mln.\"}],[6,{\"other\":\"#\xA0mln.\"}],[6,{\"other\":\"#\xA0mln.\"}],[9,{\"other\":\"#\xA0mld.\"}],[9,{\"other\":\"#\xA0mld.\"}],[9,{\"other\":\"#\xA0mld.\"}],[12,{\"other\":\"#\xA0bln.\"}],[12,{\"other\":\"#\xA0bln.\"}],[12,{\"other\":\"#\xA0bln.\"}]],\"l\":[0,0,0,[3,{\"other\":\"# duizend\"}],[3,{\"other\":\"# duizend\"}],[3,{\"other\":\"# duizend\"}],[6,{\"other\":\"# miljoen\"}],[6,{\"other\":\"# miljoen\"}],[6,{\"other\":\"# miljoen\"}],[9,{\"other\":\"# miljard\"}],[9,{\"other\":\"# miljard\"}],[9,{\"other\":\"# miljard\"}],[12,{\"other\":\"# biljoen\"}],[12,{\"other\":\"# biljoen\"}],[12,{\"other\":\"# biljoen\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"gecoördineerde wereldtijd\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"januari\",\"februari\",\"maart\",\"april\",\"mei\",\"juni\",\"juli\",\"augustus\",\"september\",\"oktober\",\"november\",\"december\"],\"s\":[\"jan\",\"feb\",\"mrt\",\"apr\",\"mei\",\"jun\",\"jul\",\"aug\",\"sep\",\"okt\",\"nov\",\"dec\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"zondag\",\"maandag\",\"dinsdag\",\"woensdag\",\"donderdag\",\"vrijdag\",\"zaterdag\"],\"s\":[\"zo\",\"ma\",\"di\",\"wo\",\"do\",\"vr\",\"za\"],\"n\":[\"Z\",\"M\",\"D\",\"W\",\"D\",\"V\",\"Z\"]},\"am\":\"a.m.\",\"pm\":\"p.m.\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE} {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"Hm\":\"{EEE}, {0}\",\"hm\":\"{EEE} {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE} {0}\"}],\"wx\":{\"72\":\"{EEEE} {HH}:{mm}\",\"75\":\"{EEEE}, {h}:{mm} {a} {z}\",\"76\":\"{EEEE} {HH}:{mm}\",\"78\":\"{EEEE} {HH}:{mm}:{ss}\",\"81\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"82\":\"{EEEE} {HH}:{mm}:{ss}\",\"84\":\"{EEEE} {HH}:{mm}:{ss}\",\"87\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"88\":\"{EEEE} {HH}:{mm}:{ss}\",\"90\":\"{EEEE} {HH}:{mm}\",\"93\":\"{EEEE}, {h}:{mm} {a} {z}\",\"94\":\"{EEEE} {HH}:{mm}\",\"96\":\"{EEEE} {HH}:{mm}:{ss}\",\"99\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"100\":\"{EEEE} {HH}:{mm}:{ss}\",\"102\":\"{EEEE} {HH}:{mm}:{ss}\",\"105\":\"{EEEE}, {h}:{mm}:{ss} {a} {z}\",\"106\":\"{EEEE} {HH}:{mm}:{ss}\",\"126\":\"{EEEE} {HH}:{mm}\",\"129\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"130\":\"{EEEE} {HH}:{mm}\",\"132\":\"{EEEE} {HH}:{mm}:{ss}\",\"135\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"136\":\"{EEEE} {HH}:{mm}:{ss}\",\"138\":\"{EEEE} {HH}:{mm}:{ss}\",\"141\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"142\":\"{EEEE} {HH}:{mm}:{ss}\",\"144\":\"{EEEE} {HH}:{mm}\",\"147\":\"{EEEE}, {hh}:{mm} {a} {z}\",\"148\":\"{EEEE} {HH}:{mm}\",\"150\":\"{EEEE} {HH}:{mm}:{ss}\",\"153\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"154\":\"{EEEE} {HH}:{mm}:{ss}\",\"156\":\"{EEEE} {HH}:{mm}:{ss}\",\"159\":\"{EEEE}, {hh}:{mm}:{ss} {a} {z}\",\"160\":\"{EEEE} {HH}:{mm}:{ss}\",\"234\":\"{EEE} {HH}:{mm}\",\"237\":\"{EEE}, {h}:{mm} {a} {z}\",\"238\":\"{EEE} {HH}:{mm}\",\"240\":\"{EEE} {HH}:{mm}:{ss}\",\"243\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"244\":\"{EEE} {HH}:{mm}:{ss}\",\"246\":\"{EEE} {HH}:{mm}:{ss}\",\"249\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"250\":\"{EEE} {HH}:{mm}:{ss}\",\"252\":\"{EEE} {HH}:{mm}\",\"255\":\"{EEE}, {h}:{mm} {a} {z}\",\"256\":\"{EEE} {HH}:{mm}\",\"258\":\"{EEE} {HH}:{mm}:{ss}\",\"261\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"262\":\"{EEE} {HH}:{mm}:{ss}\",\"264\":\"{EEE} {HH}:{mm}:{ss}\",\"267\":\"{EEE}, {h}:{mm}:{ss} {a} {z}\",\"268\":\"{EEE} {HH}:{mm}:{ss}\",\"288\":\"{EEE} {HH}:{mm}\",\"291\":\"{EEE}, {hh}:{mm} {a} {z}\",\"292\":\"{EEE} {HH}:{mm}\",\"294\":\"{EEE} {HH}:{mm}:{ss}\",\"297\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"298\":\"{EEE} {HH}:{mm}:{ss}\",\"300\":\"{EEE} {HH}:{mm}:{ss}\",\"303\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"304\":\"{EEE} {HH}:{mm}:{ss}\",\"306\":\"{EEE} {HH}:{mm}\",\"309\":\"{EEE}, {hh}:{mm} {a} {z}\",\"310\":\"{EEE} {HH}:{mm}\",\"312\":\"{EEE} {HH}:{mm}:{ss}\",\"315\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"316\":\"{EEE} {HH}:{mm}:{ss}\",\"318\":\"{EEE} {HH}:{mm}:{ss}\",\"321\":\"{EEE}, {hh}:{mm}:{ss} {a} {z}\",\"322\":\"{EEE} {HH}:{mm}:{ss}\",\"396\":\"{EEEEE} {HH}:{mm}\",\"399\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"400\":\"{EEEEE} {HH}:{mm}\",\"402\":\"{EEEEE} {HH}:{mm}:{ss}\",\"405\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"406\":\"{EEEEE} {HH}:{mm}:{ss}\",\"408\":\"{EEEEE} {HH}:{mm}:{ss}\",\"411\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"412\":\"{EEEEE} {HH}:{mm}:{ss}\",\"414\":\"{EEEEE} {HH}:{mm}\",\"417\":\"{EEEEE}, {h}:{mm} {a} {z}\",\"418\":\"{EEEEE} {HH}:{mm}\",\"420\":\"{EEEEE} {HH}:{mm}:{ss}\",\"423\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"424\":\"{EEEEE} {HH}:{mm}:{ss}\",\"426\":\"{EEEEE} {HH}:{mm}:{ss}\",\"429\":\"{EEEEE}, {h}:{mm}:{ss} {a} {z}\",\"430\":\"{EEEEE} {HH}:{mm}:{ss}\",\"450\":\"{EEEEE} {HH}:{mm}\",\"453\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"454\":\"{EEEEE} {HH}:{mm}\",\"456\":\"{EEEEE} {HH}:{mm}:{ss}\",\"459\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"460\":\"{EEEEE} {HH}:{mm}:{ss}\",\"462\":\"{EEEEE} {HH}:{mm}:{ss}\",\"465\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"466\":\"{EEEEE} {HH}:{mm}:{ss}\",\"468\":\"{EEEEE} {HH}:{mm}\",\"471\":\"{EEEEE}, {hh}:{mm} {a} {z}\",\"472\":\"{EEEEE} {HH}:{mm}\",\"474\":\"{EEEEE} {HH}:{mm}:{ss}\",\"477\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"478\":\"{EEEEE} {HH}:{mm}:{ss}\",\"480\":\"{EEEEE} {HH}:{mm}:{ss}\",\"483\":\"{EEEEE}, {hh}:{mm}:{ss} {a} {z}\",\"484\":\"{EEEEE} {HH}:{mm}:{ss}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{d}-{M}\",\"{dd}-{M}\",\"{MM}\",\"{d}-{MM}\",\"{dd}-{MM}\",\"{MMMM}\",\"{d} {MMMM}\",\"{dd} {MMMM}\",\"{MMM}\",\"{d} {MMM}\",\"{dd} {MMM}\",\"{MMMMM}\",\"{d} {MMMMM}\",\"{dd} {MMMMM}\",\"{y}\",\"{y} (dag: {d})\",\"{y} (dag: {dd})\",\"{M}-{y}\",\"{d}-{M}-{y}\",\"{dd}-{M}-{y}\",\"{MM}-{y}\",\"{d}-{MM}-{y}\",\"{dd}-{MM}-{y}\",\"{MMMM} {y}\",\"{d} {MMMM} {y}\",\"{dd} {MMMM} {y}\",\"{MMM} {y}\",\"{d} {MMM} {y}\",\"{dd} {MMM} {y}\",\"{MMMMM} {y}\",\"{d} {MMMMM} {y}\",\"{dd} {MMMMM} {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (dag: {dd})\",\"{M}-{yy}\",\"{d}-{M}-{yy}\",\"{dd}-{M}-{yy}\",\"{MM}-{yy}\",\"{d}-{MM}-{yy}\",\"{dd}-{MM}-{yy}\",\"{MMMM} {yy}\",\"{d} {MMMM} {yy}\",\"{dd} {MMMM} {yy}\",\"{MMM} {yy}\",\"{d} {MMM} {yy}\",\"{dd} {MMM} {yy}\",\"{MMMMM} {yy}\",\"{d} {MMMMM} {yy}\",\"{dd} {MMMMM} {yy}\",\"{EEEE}\",\"{EEEE} {d}\",\"{EEEE} {dd}\",\"{M} {EEEE}\",\"{EEEE} {d}-{M}\",\"{EEEE} {dd}-{M}\",\"{MM} {EEEE}\",\"{EEEE} {d}-{MM}\",\"{EEEE} {dd}-{MM}\",\"{MMMM} {EEEE}\",\"{EEEE} {d} {MMMM}\",\"{EEEE} {dd} {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE} {d} {MMM}\",\"{EEEE} {dd} {MMM}\",\"{EEEE} (maand: {MMMMM})\",\"{EEEE} {d} {MMMMM}\",\"{EEEE} {dd} {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE} {d}\",\"{y} {EEEE} {dd}\",\"{M}-{y} {EEEE}\",\"{EEEE} {d}-{M}-{y}\",\"{EEEE} {dd}-{M}-{y}\",\"{MM}-{y} {EEEE}\",\"{EEEE} {d}-{MM}-{y}\",\"{EEEE} {dd}-{MM}-{y}\",\"{MMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMM} {y}\",\"{EEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEE}\",\"{EEEE} {d} {MMM} {y}\",\"{EEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEE}\",\"{EEEE} {d} {MMMMM} {y}\",\"{EEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE} {d}\",\"{yy} {EEEE} {dd}\",\"{M}-{yy} {EEEE}\",\"{EEEE} {d}-{M}-{yy}\",\"{EEEE} {dd}-{M}-{yy}\",\"{MM}-{yy} {EEEE}\",\"{EEEE} {d}-{MM}-{yy}\",\"{EEEE} {dd}-{MM}-{yy}\",\"{MMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMM} {yy}\",\"{EEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEE}\",\"{EEEE} {d} {MMM} {yy}\",\"{EEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEE}\",\"{EEEE} {d} {MMMMM} {yy}\",\"{EEEE} {dd} {MMMMM} {yy}\",\"{EEE}\",\"{EEE} {d}\",\"{EEE} {dd}\",\"{M} {EEE}\",\"{EEE} {d}-{M}\",\"{EEE} {dd}-{M}\",\"{EEE} (maand: {MM})\",\"{EEE} {d}-{MM}\",\"{EEE} {dd}-{MM}\",\"{EEE} (maand: {MMMM})\",\"{EEE} {d} {MMMM}\",\"{EEE} {dd} {MMMM}\",\"{MMM} {EEE}\",\"{EEE} {d} {MMM}\",\"{EEE} {dd} {MMM}\",\"{EEE} (maand: {MMMMM})\",\"{EEE} {d} {MMMMM}\",\"{EEE} {dd} {MMMMM}\",\"{y} {EEE}\",\"{y} {EEE} {d}\",\"{y} {EEE} {dd}\",\"{M}-{y} {EEE}\",\"{EEE} {d}-{M}-{y}\",\"{EEE} {dd}-{M}-{y}\",\"{MM}-{y} {EEE}\",\"{EEE} {d}-{MM}-{y}\",\"{EEE} {dd}-{MM}-{y}\",\"{MMMM} {y} {EEE}\",\"{EEE} {d} {MMMM} {y}\",\"{EEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEE}\",\"{EEE} {d} {MMM} {y}\",\"{EEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEE}\",\"{EEE} {d} {MMMMM} {y}\",\"{EEE} {dd} {MMMMM} {y}\",\"{yy} {EEE}\",\"{yy} {EEE} {d}\",\"{yy} {EEE} {dd}\",\"{M}-{yy} {EEE}\",\"{EEE} {d}-{M}-{yy}\",\"{EEE} {dd}-{M}-{yy}\",\"{MM}-{yy} {EEE}\",\"{EEE} {d}-{MM}-{yy}\",\"{EEE} {dd}-{MM}-{yy}\",\"{MMMM} {yy} {EEE}\",\"{EEE} {d} {MMMM} {yy}\",\"{EEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEE}\",\"{EEE} {d} {MMM} {yy}\",\"{EEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEE}\",\"{EEE} {d} {MMMMM} {yy}\",\"{EEE} {dd} {MMMMM} {yy}\",\"{EEEEE}\",\"{EEEEE} {d}\",\"{EEEEE} {dd}\",\"{M} {EEEEE}\",\"{EEEEE} {d}-{M}\",\"{EEEEE} {dd}-{M}\",\"{MM} {EEEEE}\",\"{EEEEE} {d}-{MM}\",\"{EEEEE} {dd}-{MM}\",\"{MMMM} {EEEEE}\",\"{EEEEE} {d} {MMMM}\",\"{EEEEE} {dd} {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE} {d} {MMM}\",\"{EEEEE} {dd} {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE} {d} {MMMMM}\",\"{EEEEE} {dd} {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE} {d}\",\"{y} {EEEEE} {dd}\",\"{M}-{y} {EEEEE}\",\"{EEEEE} {d}-{M}-{y}\",\"{EEEEE} {dd}-{M}-{y}\",\"{MM}-{y} {EEEEE}\",\"{EEEEE} {d}-{MM}-{y}\",\"{EEEEE} {dd}-{MM}-{y}\",\"{MMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMM} {y}\",\"{EEEEE} {dd} {MMMM} {y}\",\"{MMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMM} {y}\",\"{EEEEE} {dd} {MMM} {y}\",\"{MMMMM} {y} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {y}\",\"{EEEEE} {dd} {MMMMM} {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE} {d}\",\"{yy} {EEEEE} {dd}\",\"{M}-{yy} {EEEEE}\",\"{EEEEE} {d}-{M}-{yy}\",\"{EEEEE} {dd}-{M}-{yy}\",\"{MM}-{yy} {EEEEE}\",\"{EEEEE} {d}-{MM}-{yy}\",\"{EEEEE} {dd}-{MM}-{yy}\",\"{MMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMM} {yy}\",\"{EEEEE} {dd} {MMMM} {yy}\",\"{MMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMM} {yy}\",\"{EEEEE} {dd} {MMM} {yy}\",\"{MMMMM} {yy} {EEEEE}\",\"{EEEEE} {d} {MMMMM} {yy}\",\"{EEEEE} {dd} {MMMMM} {yy}\"],\"i\":\"2AAABACADAEAFAGAHAIAJAKALAMANAOAPAQARASATAUAVAWAXAYAZAaAbAcAdAeAfAgAhAiAjAkAlAmAnAoApAqArAsAtAuAvAwAxAyAzA0A1A2A3A4A5A6A7A8A9A+A/BABBBCBDBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBTBUBVBWBXBYBZBaBbBcBdBeBfBgBhBiBjBkBlBmBnBoBpBqBrBsBtBuBvBwBxByBzB0B1B2B3B4B5B6B7B8B9B+B/CACBCCCDCECFCGCHCICJCKCLCMCNCOCPCQCRCSCTCUCVCWCXCYCZCaCbCcCdCeCfCgChCiCjCkClCmCnCoCpCqCrCsCtCuCvCwCxCyCzC0C1C2C3C4C5C6C7C8C9C+C/DADBDCDDDEDFDGDHDIDJDKDLDMDNDODPDQDRDSDTDUDVDWDX\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH}\",\"{HH} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH} (seconde: {s})\",\"{h} {a} (seconde: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (uur: {HH})\",\"{hh} {a} (seconde: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1}, {0}\",\"{1} om {0}\",\"{1} 0{0}\"],\"gi\":\"-00000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000\",\"ds\":[\"{EEEE} {d} {MMMM} {y}\",\"{d} {MMMM} {y}\",\"{d} {MMM} {y}\",\"{dd}-{MM}-{y}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"],\"sg\":[\"{1} om {0}\",\"{1} om {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"other\":\"over {0} jaar\"},\"p\":{\"other\":\"{0} jaar geleden\"},\"a\":{\"0\":\"dit jaar\",\"1\":\"volgend jaar\",\"-1\":\"vorig jaar\"}},\"quarter\":{\"f\":{\"one\":\"over {0} kwartaal\",\"other\":\"over {0} kwartalen\"},\"p\":{\"one\":\"{0} kwartaal geleden\",\"other\":\"{0} kwartalen geleden\"},\"a\":{\"0\":\"dit kwartaal\",\"1\":\"volgend kwartaal\",\"-1\":\"vorig kwartaal\"}},\"month\":{\"f\":{\"one\":\"over {0} maand\",\"other\":\"over {0} maanden\"},\"p\":{\"one\":\"{0} maand geleden\",\"other\":\"{0} maanden geleden\"},\"a\":{\"0\":\"deze maand\",\"1\":\"volgende maand\",\"-1\":\"vorige maand\"}},\"week\":{\"f\":{\"one\":\"over {0} week\",\"other\":\"over {0} weken\"},\"p\":{\"one\":\"{0} week geleden\",\"other\":\"{0} weken geleden\"},\"a\":{\"0\":\"deze week\",\"1\":\"volgende week\",\"-1\":\"vorige week\"}},\"day\":{\"f\":{\"one\":\"over {0} dag\",\"other\":\"over {0} dagen\"},\"p\":{\"one\":\"{0} dag geleden\",\"other\":\"{0} dagen geleden\"},\"a\":{\"0\":\"vandaag\",\"1\":\"morgen\",\"2\":\"overmorgen\",\"-2\":\"eergisteren\",\"-1\":\"gisteren\"}},\"hour\":{\"f\":{\"other\":\"over {0} uur\"},\"p\":{\"other\":\"{0} uur geleden\"},\"a\":{\"0\":\"binnen een uur\"}},\"minute\":{\"f\":{\"one\":\"over {0} minuut\",\"other\":\"over {0} minuten\"},\"p\":{\"one\":\"{0} minuut geleden\",\"other\":\"{0} minuten geleden\"},\"a\":{\"0\":\"binnen een minuut\"}},\"second\":{\"f\":{\"one\":\"over {0} seconde\",\"other\":\"over {0} seconden\"},\"p\":{\"one\":\"{0} seconde geleden\",\"other\":\"{0} seconden geleden\"},\"a\":{\"0\":\"nu\"}}},\"s\":{\"year\":{\"f\":{\"other\":\"over {0} jaar\"},\"p\":{\"other\":\"{0} jaar geleden\"},\"a\":{\"0\":\"dit jaar\",\"1\":\"volgend jaar\",\"-1\":\"vorig jaar\"}},\"quarter\":{\"f\":{\"other\":\"over {0} kwart.\"},\"p\":{\"other\":\"{0} kwart. geleden\"},\"a\":{\"0\":\"dit kwartaal\",\"1\":\"volgend kwartaal\",\"-1\":\"vorig kwartaal\"}},\"month\":{\"f\":{\"one\":\"over {0} maand\",\"other\":\"over {0} maanden\"},\"p\":{\"one\":\"{0} maand geleden\",\"other\":\"{0} maanden geleden\"},\"a\":{\"0\":\"deze maand\",\"1\":\"volgende maand\",\"-1\":\"vorige maand\"}},\"week\":{\"f\":{\"one\":\"over {0} week\",\"other\":\"over {0} weken\"},\"p\":{\"one\":\"{0} week geleden\",\"other\":\"{0} weken geleden\"},\"a\":{\"0\":\"deze week\",\"1\":\"volgende week\",\"-1\":\"vorige week\"}},\"day\":{\"f\":{\"one\":\"over {0} dag\",\"other\":\"over {0} dgn\"},\"p\":{\"one\":\"{0} dag geleden\",\"other\":\"{0} dgn geleden\"},\"a\":{\"0\":\"vandaag\",\"1\":\"morgen\",\"2\":\"overmorgen\",\"-2\":\"eergisteren\",\"-1\":\"gisteren\"}},\"hour\":{\"f\":{\"other\":\"over {0} uur\"},\"p\":{\"other\":\"{0} uur geleden\"},\"a\":{\"0\":\"binnen een uur\"}},\"minute\":{\"f\":{\"other\":\"over {0} min.\"},\"p\":{\"other\":\"{0} min. geleden\"},\"a\":{\"0\":\"binnen een minuut\"}},\"second\":{\"f\":{\"other\":\"over {0} sec.\"},\"p\":{\"other\":\"{0} sec. geleden\"},\"a\":{\"0\":\"nu\"}}},\"n\":{\"year\":{\"f\":{\"other\":\"over {0} jaar\"},\"p\":{\"other\":\"{0} jaar geleden\"},\"a\":{\"0\":\"dit jaar\",\"1\":\"volgend jaar\",\"-1\":\"vorig jaar\"}},\"quarter\":{\"f\":{\"other\":\"over {0} kw.\"},\"p\":{\"other\":\"{0} kw. geleden\"},\"a\":{\"0\":\"dit kwartaal\",\"1\":\"volgend kwartaal\",\"-1\":\"vorig kwartaal\"}},\"month\":{\"f\":{\"one\":\"over {0} maand\",\"other\":\"over {0} maanden\"},\"p\":{\"one\":\"{0} maand geleden\",\"other\":\"{0} maanden geleden\"},\"a\":{\"0\":\"deze maand\",\"1\":\"volgende maand\",\"-1\":\"vorige maand\"}},\"week\":{\"f\":{\"one\":\"over {0} week\",\"other\":\"over {0} weken\"},\"p\":{\"one\":\"{0} week geleden\",\"other\":\"{0} weken geleden\"},\"a\":{\"0\":\"deze week\",\"1\":\"volgende week\",\"-1\":\"vorige week\"}},\"day\":{\"f\":{\"one\":\"over {0} dag\",\"other\":\"over {0} dgn\"},\"p\":{\"one\":\"{0} dag geleden\",\"other\":\"{0} dgn geleden\"},\"a\":{\"0\":\"vandaag\",\"1\":\"morgen\",\"2\":\"overmorgen\",\"-2\":\"eergisteren\",\"-1\":\"gisteren\"}},\"hour\":{\"f\":{\"other\":\"over {0} uur\"},\"p\":{\"other\":\"{0} uur geleden\"},\"a\":{\"0\":\"binnen een uur\"}},\"minute\":{\"f\":{\"other\":\"over {0} min.\"},\"p\":{\"other\":\"{0} min. geleden\"},\"a\":{\"0\":\"binnen een minuut\"}},\"second\":{\"f\":{\"other\":\"over {0} sec.\"},\"p\":{\"other\":\"{0} sec. geleden\"},\"a\":{\"0\":\"nu\"}}}},\"l\":{\"cl\":[\" en \",\", \",\", \",\" en \"],\"cs\":[\" & \",\", \",\", \",\" & \"],\"cn\":[\", \",\", \",\", \",\", \"],\"dl\":[\" of \",\", \",\", \",\" of \"],\"ds\":[\" of \",\", \",\", \",\" of \"],\"dn\":[\" of \",\", \",\", \",\" of \"],\"ul\":[\" en \",\", \",\", \",\" en \"],\"us\":[\", \",\", \",\", \",\", \"],\"un\":[\", \",\", \",\", \",\", \"]}}",
		"pt": "{\"n\":{\"dec\":\",\",\"grp\":\".\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#%\",\"-#%\"],\"c\":[\"¤\xA0#\",\"-¤\xA0#\"],\"sym\":{\"USD\":\"US$\",\"EUR\":\"€\",\"GBP\":\"£\",\"JPY\":\"JP¥\",\"CAD\":\"CA$\",\"AUD\":\"AU$\",\"CNY\":\"CN¥\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"MX$\",\"KRW\":\"₩\"},\"nsym\":{\"USD\":\"$\",\"JPY\":\"¥\",\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"¥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,[3,{\"other\":\"#\xA0mil\"}],[3,{\"other\":\"#\xA0mil\"}],[3,{\"other\":\"#\xA0mil\"}],[6,{\"other\":\"#\xA0mi\"}],[6,{\"other\":\"#\xA0mi\"}],[6,{\"other\":\"#\xA0mi\"}],[9,{\"other\":\"#\xA0bi\"}],[9,{\"other\":\"#\xA0bi\"}],[9,{\"other\":\"#\xA0bi\"}],[12,{\"other\":\"#\xA0tri\"}],[12,{\"other\":\"#\xA0tri\"}],[12,{\"other\":\"#\xA0tri\"}]],\"l\":[0,0,0,[3,{\"other\":\"# mil\"}],[3,{\"other\":\"# mil\"}],[3,{\"other\":\"# mil\"}],[6,{\"other\":\"# milhões\",\"one\":\"# milhão\"}],[6,{\"other\":\"# milhões\"}],[6,{\"other\":\"# milhões\"}],[9,{\"other\":\"# bilhões\",\"one\":\"# bilhão\"}],[9,{\"other\":\"# bilhões\"}],[9,{\"other\":\"# bilhões\"}],[12,{\"other\":\"# trilhões\",\"one\":\"# trilhão\"}],[12,{\"other\":\"# trilhões\"}],[12,{\"other\":\"# trilhões\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"Horário Universal Coordenado\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"janeiro\",\"fevereiro\",\"março\",\"abril\",\"maio\",\"junho\",\"julho\",\"agosto\",\"setembro\",\"outubro\",\"novembro\",\"dezembro\"],\"s\":[\"jan.\",\"fev.\",\"mar.\",\"abr.\",\"mai.\",\"jun.\",\"jul.\",\"ago.\",\"set.\",\"out.\",\"nov.\",\"dez.\"],\"n\":[\"J\",\"F\",\"M\",\"A\",\"M\",\"J\",\"J\",\"A\",\"S\",\"O\",\"N\",\"D\"]},\"E\":{\"l\":[\"domingo\",\"segunda-feira\",\"terça-feira\",\"quarta-feira\",\"quinta-feira\",\"sexta-feira\",\"sábado\"],\"s\":[\"dom.\",\"seg.\",\"ter.\",\"qua.\",\"qui.\",\"sex.\",\"sáb.\"],\"n\":[\"D\",\"S\",\"T\",\"Q\",\"Q\",\"S\",\"S\"]},\"am\":\"AM\",\"pm\":\"PM\",\"wg\":[{\"-\":\"{EEEE}, {0}\",\"-m\":\"{EEEE}, {0}\",\"H\":\"{EEEE}, {0}\",\"h\":\"{EEEE}, {0}\",\"Hm\":\"{EEEE}, {0}\",\"hm\":\"{EEEE}, {0}\"},{\"-\":\"{EEE}, {0}\",\"-m\":\"{EEE}, {0}\",\"H\":\"{EEE}, {0}\",\"h\":\"{EEE}, {0}\",\"Hm\":\"{EEE}, {0}\",\"hm\":\"{EEE}, {0}\"},{\"-\":\"{EEEEE}, {0}\",\"-m\":\"{EEEEE}, {0}\",\"H\":\"{EEEEE}, {0}\",\"h\":\"{EEEEE}, {0}\",\"Hm\":\"{EEEEE}, {0}\",\"hm\":\"{EEEEE}, {0}\"}],\"wx\":{\"90\":\"{EEEE}, {HH}:{mm}\",\"94\":\"{EEEE}, {HH}:{mm}\",\"102\":\"{EEEE}, {HH}:{mm}:{ss}\",\"106\":\"{EEEE}, {HH}:{mm}:{ss}\",\"252\":\"{EEE}, {HH}:{mm}\",\"256\":\"{EEE}, {HH}:{mm}\",\"264\":\"{EEE}, {HH}:{mm}:{ss}\",\"268\":\"{EEE}, {HH}:{mm}:{ss}\",\"414\":\"{EEEEE}, {HH}:{mm}\",\"418\":\"{EEEEE}, {HH}:{mm}\",\"426\":\"{EEEEE}, {HH}:{mm}:{ss}\",\"430\":\"{EEEEE}, {HH}:{mm}:{ss}\"},\"dp\":{\"p\":[\"{d}\",\"{dd}\",\"{M}\",\"{dd}/{MM}\",\"{dd}/{M}\",\"{MM}\",\"{d}/{MM}\",\"{MMMM}\",\"{d} de {MMMM}\",\"{dd} de {MMMM}\",\"{MMM}\",\"{d} de {MMM}\",\"{dd} de {MMM}\",\"{MMMMM}\",\"{d} de {MMMMM}\",\"{dd} de {MMMMM}\",\"{y}\",\"{y} (dia: {d})\",\"{y} (dia: {dd})\",\"{MM}/{y}\",\"{dd}/{MM}/{y}\",\"{dd}/{M}/{y}\",\"{d}/{MM}/{y}\",\"{MMMM} de {y}\",\"{d} de {MMMM} de {y}\",\"{dd} de {MMMM} de {y}\",\"{MMM} de {y}\",\"{d} de {MMM} de {y}\",\"{dd} de {MMM} de {y}\",\"{MMMMM} de {y}\",\"{d} de {MMMMM} de {y}\",\"{dd} de {MMMMM} de {y}\",\"{yy}\",\"{yy} {d}\",\"{yy} (dia: {dd})\",\"{MM}/{yy}\",\"{dd}/{MM}/{yy}\",\"{dd}/{M}/{yy}\",\"{d}/{MM}/{yy}\",\"{MMMM} de {yy}\",\"{d} de {MMMM} de {yy}\",\"{dd} de {MMMM} de {yy}\",\"{MMM} de {yy}\",\"{d} de {MMM} de {yy}\",\"{dd} de {MMM} de {yy}\",\"{MMMMM} de {yy}\",\"{d} de {MMMMM} de {yy}\",\"{dd} de {MMMMM} de {yy}\",\"{EEEE}\",\"{EEEE}, {d}\",\"{EEEE}, {dd}\",\"{M} {EEEE}\",\"{EEEE}, {dd}/{MM}\",\"{MM} {EEEE}\",\"{MMMM} {EEEE}\",\"{EEEE}, {d} de {MMMM}\",\"{EEEE}, {dd} de {MMMM}\",\"{MMM} {EEEE}\",\"{EEEE}, {d} de {MMM}\",\"{EEEE}, {dd} de {MMM}\",\"{EEEE} (mês: {MMMMM})\",\"{EEEE}, {d} de {MMMMM}\",\"{EEEE}, {dd} de {MMMMM}\",\"{y} {EEEE}\",\"{y} {EEEE}, {d}\",\"{y} {EEEE}, {dd}\",\"{MM}/{y} {EEEE}\",\"{EEEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEEE}\",\"{EEEE}, {d} de {MMMM} de {y}\",\"{EEEE}, {dd} de {MMMM} de {y}\",\"{MMM} de {y} {EEEE}\",\"{EEEE}, {d} de {MMM} de {y}\",\"{EEEE}, {dd} de {MMM} de {y}\",\"{MMMMM} de {y} {EEEE}\",\"{EEEE}, {d} de {MMMMM} de {y}\",\"{EEEE}, {dd} de {MMMMM} de {y}\",\"{yy} {EEEE}\",\"{yy} {EEEE}, {d}\",\"{yy} {EEEE}, {dd}\",\"{MM}/{yy} {EEEE}\",\"{EEEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEEE}\",\"{EEEE}, {d} de {MMMM} de {yy}\",\"{EEEE}, {dd} de {MMMM} de {yy}\",\"{MMM} de {yy} {EEEE}\",\"{EEEE}, {d} de {MMM} de {yy}\",\"{EEEE}, {dd} de {MMM} de {yy}\",\"{MMMMM} de {yy} {EEEE}\",\"{EEEE}, {d} de {MMMMM} de {yy}\",\"{EEEE}, {dd} de {MMMMM} de {yy}\",\"{EEE}\",\"{EEE}, {d}\",\"{EEE}, {dd}\",\"{M} {EEE}\",\"{EEE}, {dd}/{MM}\",\"{EEE} (mês: {MM})\",\"{EEE} (mês: {MMMM})\",\"{EEE}, {d} de {MMMM}\",\"{EEE}, {dd} de {MMMM}\",\"{MMM} {EEE}\",\"{EEE}, {d} de {MMM}\",\"{EEE}, {dd} de {MMM}\",\"{EEE} (mês: {MMMMM})\",\"{EEE}, {d} de {MMMMM}\",\"{EEE}, {dd} de {MMMMM}\",\"{y} {EEE}\",\"{y} {EEE}, {d}\",\"{y} {EEE}, {dd}\",\"{MM}/{y} {EEE}\",\"{EEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEE}\",\"{EEE}, {d} de {MMMM} de {y}\",\"{EEE}, {dd} de {MMMM} de {y}\",\"{MMM} de {y} {EEE}\",\"{EEE}, {d} de {MMM} de {y}\",\"{EEE}, {dd} de {MMM} de {y}\",\"{MMMMM} de {y} {EEE}\",\"{EEE}, {d} de {MMMMM} de {y}\",\"{EEE}, {dd} de {MMMMM} de {y}\",\"{yy} {EEE}\",\"{yy} {EEE}, {d}\",\"{yy} {EEE}, {dd}\",\"{MM}/{yy} {EEE}\",\"{EEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEE}\",\"{EEE}, {d} de {MMMM} de {yy}\",\"{EEE}, {dd} de {MMMM} de {yy}\",\"{MMM} de {yy} {EEE}\",\"{EEE}, {d} de {MMM} de {yy}\",\"{EEE}, {dd} de {MMM} de {yy}\",\"{MMMMM} de {yy} {EEE}\",\"{EEE}, {d} de {MMMMM} de {yy}\",\"{EEE}, {dd} de {MMMMM} de {yy}\",\"{EEEEE}\",\"{EEEEE}, {d}\",\"{EEEEE}, {dd}\",\"{M} {EEEEE}\",\"{EEEEE}, {dd}/{MM}\",\"{MM} {EEEEE}\",\"{MMMM} {EEEEE}\",\"{EEEEE}, {d} de {MMMM}\",\"{EEEEE}, {dd} de {MMMM}\",\"{MMM} {EEEEE}\",\"{EEEEE}, {d} de {MMM}\",\"{EEEEE}, {dd} de {MMM}\",\"{MMMMM} {EEEEE}\",\"{EEEEE}, {d} de {MMMMM}\",\"{EEEEE}, {dd} de {MMMMM}\",\"{y} {EEEEE}\",\"{y} {EEEEE}, {d}\",\"{y} {EEEEE}, {dd}\",\"{MM}/{y} {EEEEE}\",\"{EEEEE}, {dd}/{MM}/{y}\",\"{MMMM} de {y} {EEEEE}\",\"{EEEEE}, {d} de {MMMM} de {y}\",\"{EEEEE}, {dd} de {MMMM} de {y}\",\"{MMM} de {y} {EEEEE}\",\"{EEEEE}, {d} de {MMM} de {y}\",\"{EEEEE}, {dd} de {MMM} de {y}\",\"{MMMMM} de {y} {EEEEE}\",\"{EEEEE}, {d} de {MMMMM} de {y}\",\"{EEEEE}, {dd} de {MMMMM} de {y}\",\"{yy} {EEEEE}\",\"{yy} {EEEEE}, {d}\",\"{yy} {EEEEE}, {dd}\",\"{MM}/{yy} {EEEEE}\",\"{EEEEE}, {dd}/{MM}/{yy}\",\"{MMMM} de {yy} {EEEEE}\",\"{EEEEE}, {d} de {MMMM} de {yy}\",\"{EEEEE}, {dd} de {MMMM} de {yy}\",\"{MMM} de {yy} {EEEEE}\",\"{EEEEE}, {d} de {MMM} de {yy}\",\"{EEEEE}, {dd} de {MMM} de {yy}\",\"{MMMMM} de {yy} {EEEEE}\",\"{EEEEE}, {d} de {MMMMM} de {yy}\",\"{EEEEE}, {dd} de {MMMMM} de {yy}\"],\"i\":\"2AAABACADAEAFAGAHAEAIAJAKALAMANAOAPAQARASATAUAVAWAUAXAVAYAZAaAbAcAdAeAfAgAhAiAjAkAlAmAkAnAlAoApAqArAsAtAuAvAwAxAyAzA0A1A1A2A1A1A3A4A5A6A7A8A9A+A/BABBBCBDBEBEBDBEBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBSBRBSBSBTBUBVBWBXBYBZBaBbBcBdBeBfBgBgBhBgBgBiBjBkBlBmBnBoBpBqBrBsBtBuBvBvBuBvBvBwBxByBzB0B1B2B3B4B5B6B7B8B9B9B8B9B9B+B/CACBCCCDCECFCGCHCICJCKCLCLCMCLCLCNCOCPCQCRCSCTCUCVCWCXCYCZCaCaCZCaCaCbCcCdCeCfCgChCiCjCkClCmCnCoCoCnCoCoCpCqCrCsCtCuCvCwCx\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{HH}\",\"{HH} {z}\",\"{h} {a}\",\"{h} {a} {z}\",\"{HH} (segundo: {s})\",\"{h} {a} (segundo: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{h}:{mm} {a}\",\"{h}:{mm} {a} {z}\",\"{HH}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{h}:{mm}:{ss} {a}\",\"{h}:{mm}:{ss} {a} {z}\",\"{H}:{mm}\",\"{H}:{mm}:{ss}\",\"{hh} {a}\",\"{hh} {a} {z}\",\"{s} (hora: {HH})\",\"{hh} {a} (segundo: {s})\",\"{hh}:{mm} {a}\",\"{hh}:{mm} {a} {z}\",\"{HH}:{mm}:{ss} {z}\",\"{hh}:{mm}:{ss} {a}\",\"{hh}:{mm}:{ss} {a} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTWPQRWPSTUVSTXTUVXTIJYZIJaabbaaMMbbMMOPcdOPSefgSeSefgSeOPcdOPSefgSeSefgSe\"},\"g\":[\"{1}, {0}\",\"{1} às {0}\",\"{1}, 0{0}\"],\"gi\":\"-00000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000200000000111000000000000000111000000000000000111000000\",\"ds\":[\"{EEEE}, {d} de {MMMM} de {y}\",\"{d} de {MMMM} de {y}\",\"{d} de {MMM} de {y}\",\"{dd}/{MM}/{y}\"],\"ts\":[\"{HH}:{mm}:{ss} {zzzz}\",\"{HH}:{mm}:{ss} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}\"],\"sg\":[\"{1} às {0}\",\"{1} às {0}\",\"{1}, {0}\",\"{1}, {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"one\":\"em {0} ano\",\"other\":\"em {0} anos\"},\"p\":{\"one\":\"há {0} ano\",\"other\":\"há {0} anos\"},\"a\":{\"0\":\"este ano\",\"1\":\"próximo ano\",\"-1\":\"ano passado\"}},\"quarter\":{\"f\":{\"one\":\"em {0} trimestre\",\"other\":\"em {0} trimestres\"},\"p\":{\"one\":\"há {0} trimestre\",\"other\":\"há {0} trimestres\"},\"a\":{\"0\":\"este trimestre\",\"1\":\"próximo trimestre\",\"-1\":\"último trimestre\"}},\"month\":{\"f\":{\"one\":\"em {0} mês\",\"other\":\"em {0} meses\"},\"p\":{\"one\":\"há {0} mês\",\"other\":\"há {0} meses\"},\"a\":{\"0\":\"este mês\",\"1\":\"próximo mês\",\"-1\":\"mês passado\"}},\"week\":{\"f\":{\"one\":\"em {0} semana\",\"other\":\"em {0} semanas\"},\"p\":{\"one\":\"há {0} semana\",\"other\":\"há {0} semanas\"},\"a\":{\"0\":\"esta semana\",\"1\":\"próxima semana\",\"-1\":\"semana passada\"}},\"day\":{\"f\":{\"one\":\"em {0} dia\",\"other\":\"em {0} dias\"},\"p\":{\"one\":\"há {0} dia\",\"other\":\"há {0} dias\"},\"a\":{\"0\":\"hoje\",\"1\":\"amanhã\",\"2\":\"depois de amanhã\",\"-2\":\"anteontem\",\"-1\":\"ontem\"}},\"hour\":{\"f\":{\"one\":\"em {0} hora\",\"other\":\"em {0} horas\"},\"p\":{\"one\":\"há {0} hora\",\"other\":\"há {0} horas\"},\"a\":{\"0\":\"esta hora\"}},\"minute\":{\"f\":{\"one\":\"em {0} minuto\",\"other\":\"em {0} minutos\"},\"p\":{\"one\":\"há {0} minuto\",\"other\":\"há {0} minutos\"},\"a\":{\"0\":\"este minuto\"}},\"second\":{\"f\":{\"one\":\"em {0} segundo\",\"other\":\"em {0} segundos\"},\"p\":{\"one\":\"há {0} segundo\",\"other\":\"há {0} segundos\"},\"a\":{\"0\":\"agora\"}}},\"s\":{\"year\":{\"f\":{\"one\":\"em {0} ano\",\"other\":\"em {0} anos\"},\"p\":{\"one\":\"há {0} ano\",\"other\":\"há {0} anos\"},\"a\":{\"0\":\"este ano\",\"1\":\"próximo ano\",\"-1\":\"ano passado\"}},\"quarter\":{\"f\":{\"other\":\"em {0} trim.\"},\"p\":{\"other\":\"há {0} trim.\"},\"a\":{\"0\":\"este trimestre\",\"1\":\"próximo trimestre\",\"-1\":\"último trimestre\"}},\"month\":{\"f\":{\"one\":\"em {0} mês\",\"other\":\"em {0} meses\"},\"p\":{\"one\":\"há {0} mês\",\"other\":\"há {0} meses\"},\"a\":{\"0\":\"este mês\",\"1\":\"próximo mês\",\"-1\":\"mês passado\"}},\"week\":{\"f\":{\"other\":\"em {0} sem.\"},\"p\":{\"other\":\"há {0} sem.\"},\"a\":{\"0\":\"esta semana\",\"1\":\"próxima semana\",\"-1\":\"semana passada\"}},\"day\":{\"f\":{\"one\":\"em {0} dia\",\"other\":\"em {0} dias\"},\"p\":{\"one\":\"há {0} dia\",\"other\":\"há {0} dias\"},\"a\":{\"0\":\"hoje\",\"1\":\"amanhã\",\"2\":\"depois de amanhã\",\"-2\":\"anteontem\",\"-1\":\"ontem\"}},\"hour\":{\"f\":{\"other\":\"em {0} h\"},\"p\":{\"other\":\"há {0} h\"},\"a\":{\"0\":\"esta hora\"}},\"minute\":{\"f\":{\"other\":\"em {0} min.\"},\"p\":{\"other\":\"há {0} min.\"},\"a\":{\"0\":\"este minuto\"}},\"second\":{\"f\":{\"other\":\"em {0} seg.\"},\"p\":{\"other\":\"há {0} seg.\"},\"a\":{\"0\":\"agora\"}}}},\"l\":{\"cl\":[\" e \",\", \",\", \",\" e \"],\"cs\":[\" e \",\", \",\", \",\" e \"],\"cn\":[\", \",\", \",\", \",\", \"],\"dl\":[\" ou \",\", \",\", \",\" ou \"],\"ds\":[\" ou \",\", \",\", \",\" ou \"],\"dn\":[\" ou \",\", \",\", \",\" ou \"],\"ul\":[\" e \",\", \",\", \",\" e \"],\"us\":[\" e \",\", \",\", \",\" e \"],\"un\":[\" \",\" \",\" \",\" \"]}}",
		"ja": "{\"n\":{\"dec\":\".\",\"grp\":\",\",\"minus\":\"-\",\"plus\":\"+\",\"pct\":\"%\",\"mg\":1,\"nan\":\"NaN\",\"inf\":\"∞\",\"d\":[\"#\",\"-#\"],\"p\":[\"#%\",\"-#%\"],\"c\":[\"¤#\",\"-¤#\"],\"sym\":{\"USD\":\"$\",\"EUR\":\"€\",\"GBP\":\"£\",\"JPY\":\"￥\",\"CAD\":\"CA$\",\"AUD\":\"A$\",\"CNY\":\"元\",\"INR\":\"₹\",\"BRL\":\"R$\",\"MXN\":\"MX$\",\"KRW\":\"₩\"},\"nsym\":{\"CAD\":\"$\",\"AUD\":\"$\",\"CNY\":\"￥\",\"SEK\":\"kr\",\"NOK\":\"kr\",\"DKK\":\"kr\",\"PLN\":\"zł\",\"CZK\":\"Kč\",\"HUF\":\"Ft\",\"MXN\":\"$\",\"TRY\":\"₺\"},\"k\":{\"s\":[0,0,0,0,[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[12,{\"other\":\"#兆\"}],[12,{\"other\":\"#兆\"}],[12,{\"other\":\"#兆\"}]],\"l\":[0,0,0,0,[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[4,{\"other\":\"#万\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[8,{\"other\":\"#億\"}],[12,{\"other\":\"#兆\"}],[12,{\"other\":\"#兆\"}],[12,{\"other\":\"#兆\"}]]}},\"d\":{\"utc\":\"UTC\",\"utcl\":\"協定世界時\",\"gmt\":\"GMT{0}\",\"gmt0\":\"GMT\",\"gmtl\":\"GMT{0}\",\"M\":{\"l\":[\"1\",\"2\",\"3\",\"4\",\"5\",\"6\",\"7\",\"8\",\"9\",\"10\",\"11\",\"12\"],\"s\":[\"1\",\"2\",\"3\",\"4\",\"5\",\"6\",\"7\",\"8\",\"9\",\"10\",\"11\",\"12\"],\"n\":[\"1\",\"2\",\"3\",\"4\",\"5\",\"6\",\"7\",\"8\",\"9\",\"10\",\"11\",\"12\"]},\"E\":{\"l\":[\"日曜日\",\"月曜日\",\"火曜日\",\"水曜日\",\"木曜日\",\"金曜日\",\"土曜日\"],\"s\":[\"日\",\"月\",\"火\",\"水\",\"木\",\"金\",\"土\"],\"n\":[\"日\",\"月\",\"火\",\"水\",\"木\",\"金\",\"土\"]},\"am\":\"午前\",\"pm\":\"午後\",\"wg\":[{\"-\":\"{EEEE} {0}\",\"-m\":\"{EEEE} {0}\",\"H\":\"{EEEE} {0}\",\"h\":\"{EEEE} {0}\",\"Hm\":\"{0} ({EEEE})\",\"hm\":\"{0} ({EEEE})\"},{\"-\":\"{EEE} {0}\",\"-m\":\"{EEE} {0}\",\"H\":\"{EEE} {0}\",\"h\":\"{EEE} {0}\",\"Hm\":\"{0} ({EEE})\",\"hm\":\"{0} ({EEE})\"},{\"-\":\"{EEEEE} {0}\",\"-m\":\"{EEEEE} {0}\",\"H\":\"{EEEEE} {0}\",\"h\":\"{EEEEE} {0}\",\"Hm\":\"{0} ({EEEEE})\",\"hm\":\"{0} ({EEEEE})\"}],\"wx\":{\"73\":\"{EEEE} {H}:{mm} {z}\",\"75\":\"{EEEE} {a}{K}:{mm} {z}\",\"77\":\"{EEEE} {H}:{mm} {z}\",\"79\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"81\":\"{EEEE} {a}{K}:{mm}:{ss} {z}\",\"83\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"85\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"87\":\"{EEEE} {a}{K}:{mm}:{ss} {z}\",\"89\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"91\":\"{EEEE} {H}:{mm} {z}\",\"93\":\"{EEEE} {a}{K}:{mm} {z}\",\"95\":\"{EEEE} {H}:{mm} {z}\",\"97\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"99\":\"{EEEE} {a}{K}:{mm}:{ss} {z}\",\"101\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"103\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"105\":\"{EEEE} {a}{K}:{mm}:{ss} {z}\",\"107\":\"{EEEE} {H}:{mm}:{ss} {z}\",\"127\":\"{EEEE} {HH}:{mm} {z}\",\"129\":\"{EEEE} {a}{KK}:{mm} {z}\",\"131\":\"{EEEE} {HH}:{mm} {z}\",\"133\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"135\":\"{EEEE} {a}{KK}:{mm}:{ss} {z}\",\"137\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"139\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"141\":\"{EEEE} {a}{KK}:{mm}:{ss} {z}\",\"143\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"145\":\"{EEEE} {HH}:{mm} {z}\",\"147\":\"{EEEE} {a}{KK}:{mm} {z}\",\"149\":\"{EEEE} {HH}:{mm} {z}\",\"151\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"153\":\"{EEEE} {a}{KK}:{mm}:{ss} {z}\",\"155\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"157\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"159\":\"{EEEE} {a}{KK}:{mm}:{ss} {z}\",\"161\":\"{EEEE} {HH}:{mm}:{ss} {z}\",\"235\":\"{EEE} {H}:{mm} {z}\",\"237\":\"{EEE} {a}{K}:{mm} {z}\",\"239\":\"{EEE} {H}:{mm} {z}\",\"241\":\"{EEE} {H}:{mm}:{ss} {z}\",\"243\":\"{EEE} {a}{K}:{mm}:{ss} {z}\",\"245\":\"{EEE} {H}:{mm}:{ss} {z}\",\"247\":\"{EEE} {H}:{mm}:{ss} {z}\",\"249\":\"{EEE} {a}{K}:{mm}:{ss} {z}\",\"251\":\"{EEE} {H}:{mm}:{ss} {z}\",\"253\":\"{EEE} {H}:{mm} {z}\",\"255\":\"{EEE} {a}{K}:{mm} {z}\",\"257\":\"{EEE} {H}:{mm} {z}\",\"259\":\"{EEE} {H}:{mm}:{ss} {z}\",\"261\":\"{EEE} {a}{K}:{mm}:{ss} {z}\",\"263\":\"{EEE} {H}:{mm}:{ss} {z}\",\"265\":\"{EEE} {H}:{mm}:{ss} {z}\",\"267\":\"{EEE} {a}{K}:{mm}:{ss} {z}\",\"269\":\"{EEE} {H}:{mm}:{ss} {z}\",\"289\":\"{EEE} {HH}:{mm} {z}\",\"291\":\"{EEE} {a}{KK}:{mm} {z}\",\"293\":\"{EEE} {HH}:{mm} {z}\",\"295\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"297\":\"{EEE} {a}{KK}:{mm}:{ss} {z}\",\"299\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"301\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"303\":\"{EEE} {a}{KK}:{mm}:{ss} {z}\",\"305\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"307\":\"{EEE} {HH}:{mm} {z}\",\"309\":\"{EEE} {a}{KK}:{mm} {z}\",\"311\":\"{EEE} {HH}:{mm} {z}\",\"313\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"315\":\"{EEE} {a}{KK}:{mm}:{ss} {z}\",\"317\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"319\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"321\":\"{EEE} {a}{KK}:{mm}:{ss} {z}\",\"323\":\"{EEE} {HH}:{mm}:{ss} {z}\",\"397\":\"{EEEEE} {H}:{mm} {z}\",\"399\":\"{EEEEE} {a}{K}:{mm} {z}\",\"401\":\"{EEEEE} {H}:{mm} {z}\",\"403\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"405\":\"{EEEEE} {a}{K}:{mm}:{ss} {z}\",\"407\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"409\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"411\":\"{EEEEE} {a}{K}:{mm}:{ss} {z}\",\"413\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"415\":\"{EEEEE} {H}:{mm} {z}\",\"417\":\"{EEEEE} {a}{K}:{mm} {z}\",\"419\":\"{EEEEE} {H}:{mm} {z}\",\"421\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"423\":\"{EEEEE} {a}{K}:{mm}:{ss} {z}\",\"425\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"427\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"429\":\"{EEEEE} {a}{K}:{mm}:{ss} {z}\",\"431\":\"{EEEEE} {H}:{mm}:{ss} {z}\",\"451\":\"{EEEEE} {HH}:{mm} {z}\",\"453\":\"{EEEEE} {a}{KK}:{mm} {z}\",\"455\":\"{EEEEE} {HH}:{mm} {z}\",\"457\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"459\":\"{EEEEE} {a}{KK}:{mm}:{ss} {z}\",\"461\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"463\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"465\":\"{EEEEE} {a}{KK}:{mm}:{ss} {z}\",\"467\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"469\":\"{EEEEE} {HH}:{mm} {z}\",\"471\":\"{EEEEE} {a}{KK}:{mm} {z}\",\"473\":\"{EEEEE} {HH}:{mm} {z}\",\"475\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"477\":\"{EEEEE} {a}{KK}:{mm}:{ss} {z}\",\"479\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"481\":\"{EEEEE} {HH}:{mm}:{ss} {z}\",\"483\":\"{EEEEE} {a}{KK}:{mm}:{ss} {z}\",\"485\":\"{EEEEE} {HH}:{mm}:{ss} {z}\"},\"dp\":{\"p\":[\"{d}日\",\"{dd}日\",\"{M}月\",\"{M}/{d}\",\"{M}/{dd}\",\"{MM}月\",\"{MM}/{d}\",\"{MM}/{dd}\",\"{M}月{d}日\",\"{M}月{dd}日\",\"{y}年\",\"{y}年 (日: {d}日)\",\"{y}年 (日: {dd}日)\",\"{y}/{M}\",\"{y}/{M}/{d}\",\"{y}/{M}/{dd}\",\"{y}/{MM}\",\"{y}/{MM}/{d}\",\"{y}/{MM}/{dd}\",\"{y}年{M}月\",\"{y}年{M}月{d}日\",\"{y}年{M}月{dd}日\",\"{yy}年\",\"{yy}年 {d}日\",\"{yy}年 (日: {dd}日)\",\"{yy}/{M}\",\"{yy}/{M}/{d}\",\"{yy}/{M}/{dd}\",\"{yy}/{MM}\",\"{yy}/{MM}/{d}\",\"{yy}/{MM}/{dd}\",\"{yy}年{M}月\",\"{yy}年{M}月{d}日\",\"{yy}年{M}月{dd}日\",\"{EEEE}\",\"{d}日{EEEE}\",\"{dd}日{EEEE}\",\"{M}月 {EEEE}\",\"{M}/{d}{EEEE}\",\"{M}/{dd}{EEEE}\",\"{MM}月 {EEEE}\",\"{MM}/{d}{EEEE}\",\"{MM}/{dd}{EEEE}\",\"{M}月{d}日{EEEE}\",\"{M}月{dd}日{EEEE}\",\"{EEEE} (月: {M}月)\",\"{y}年 {EEEE}\",\"{y}年 {d}日{EEEE}\",\"{y}年 {dd}日{EEEE}\",\"{y}/{M} {EEEE}\",\"{y}/{M}/{d}{EEEE}\",\"{y}/{M}/{dd}{EEEE}\",\"{y}/{MM} {EEEE}\",\"{y}/{MM}/{d}{EEEE}\",\"{y}/{MM}/{dd}{EEEE}\",\"{y}年{M}月 {EEEE}\",\"{y}年{M}月{d}日{EEEE}\",\"{y}年{M}月{dd}日{EEEE}\",\"{yy}年 {EEEE}\",\"{yy}年 {d}日{EEEE}\",\"{yy}年 {dd}日{EEEE}\",\"{yy}/{M} {EEEE}\",\"{yy}/{M}/{d}{EEEE}\",\"{yy}/{M}/{dd}{EEEE}\",\"{yy}/{MM} {EEEE}\",\"{yy}/{MM}/{d}{EEEE}\",\"{yy}/{MM}/{dd}{EEEE}\",\"{yy}年{M}月 {EEEE}\",\"{yy}年{M}月{d}日{EEEE}\",\"{yy}年{M}月{dd}日{EEEE}\",\"{EEE}\",\"{d}日({EEE})\",\"{dd}日({EEE})\",\"{M}月 {EEE}\",\"{M}/{d}({EEE})\",\"{M}/{dd}({EEE})\",\"{EEE} (月: {MM}月)\",\"{MM}/{d}({EEE})\",\"{MM}/{dd}({EEE})\",\"{EEE} (月: {M}月)\",\"{M}月{d}日({EEE})\",\"{M}月{dd}日({EEE})\",\"{y}年 {EEE}\",\"{y}年 {d}日({EEE})\",\"{y}年 {dd}日({EEE})\",\"{y}/{M} {EEE}\",\"{y}/{M}/{d}({EEE})\",\"{y}/{M}/{dd}({EEE})\",\"{y}/{MM} {EEE}\",\"{y}/{MM}/{d}({EEE})\",\"{y}/{MM}/{dd}({EEE})\",\"{y}年{M}月 {EEE}\",\"{y}年{M}月{d}日({EEE})\",\"{y}年{M}月{dd}日({EEE})\",\"{yy}年 {EEE}\",\"{yy}年 {d}日({EEE})\",\"{yy}年 {dd}日({EEE})\",\"{yy}/{M} {EEE}\",\"{yy}/{M}/{d}({EEE})\",\"{yy}/{M}/{dd}({EEE})\",\"{yy}/{MM} {EEE}\",\"{yy}/{MM}/{d}({EEE})\",\"{yy}/{MM}/{dd}({EEE})\",\"{yy}年{M}月 {EEE}\",\"{yy}年{M}月{d}日({EEE})\",\"{yy}年{M}月{dd}日({EEE})\",\"{EEEEE}\",\"{d}日({EEEEE})\",\"{dd}日({EEEEE})\",\"{M}月 {EEEEE}\",\"{M}/{d}({EEEEE})\",\"{M}/{dd}({EEEEE})\",\"{MM}月 {EEEEE}\",\"{MM}/{d}({EEEEE})\",\"{MM}/{dd}({EEEEE})\",\"{M}月{d}日({EEEEE})\",\"{M}月{dd}日({EEEEE})\",\"{y}年 {EEEEE}\",\"{y}年 {d}日({EEEEE})\",\"{y}年 {dd}日({EEEEE})\",\"{y}/{M} {EEEEE}\",\"{y}/{M}/{d}({EEEEE})\",\"{y}/{M}/{dd}({EEEEE})\",\"{y}/{MM} {EEEEE}\",\"{y}/{MM}/{d}({EEEEE})\",\"{y}/{MM}/{dd}({EEEEE})\",\"{y}年{M}月 {EEEEE}\",\"{y}年{M}月{d}日({EEEEE})\",\"{y}年{M}月{dd}日({EEEEE})\",\"{yy}年 {EEEEE}\",\"{yy}年 {d}日({EEEEE})\",\"{yy}年 {dd}日({EEEEE})\",\"{yy}/{M} {EEEEE}\",\"{yy}/{M}/{d}({EEEEE})\",\"{yy}/{M}/{dd}({EEEEE})\",\"{yy}/{MM} {EEEEE}\",\"{yy}/{MM}/{d}({EEEEE})\",\"{yy}/{MM}/{dd}({EEEEE})\",\"{yy}年{M}月 {EEEEE}\",\"{yy}年{M}月{d}日({EEEEE})\",\"{yy}年{M}月{dd}日({EEEEE})\"],\"i\":\"2AAABACADAEAFAGAHAIADAJAKADAJAKADAJAKALAMANAOAPAQARASATAUAVAWAUAVAWAUAVAWAXAYAZAaAbAcAdAeAfAgAhAiAgAhAiAgAhAiAjAkAlAmAnAoApAqArAmAsAtAmAsAtAuAsAtAvAwAxAyAzA0A1A2A3A4A5A6A4A5A6A4A5A6A7A8A9A+A/BABBBCBDBEBFBGBEBFBGBEBFBGBHBIBJBKBLBMBNBOBPBQBRBSBKBRBSBQBRBSBTBUBVBWBXBYBZBaBbBcBdBeBcBdBeBcBdBeBfBgBhBiBjBkBlBmBnBoBpBqBoBpBqBoBpBqBrBsBtBuBvBwBxByBzBuB0B1BuB0B1BuB0B1B2B3B4B5B6B7B8B9B+B/CACBB/CACBB/CACBCCCDCECFCGCHCICJCKCLCMCNCLCMCNCLCMCN\"},\"tp\":{\"p\":[\"{z}\",\"{s}\",\"{s} {z}\",\"{m}\",\"{m} {z}\",\"{mm}:{ss}\",\"{mm}:{ss} {z}\",\"{H}時\",\"{H}時 {z}\",\"{a}{K}時\",\"{a}{K}時 {z}\",\"{H}時 (秒: {s})\",\"{a}{K}時 (秒: {s})\",\"{H}:{mm}\",\"{H}:{mm} {z}\",\"{a}{K}:{mm}\",\"{a}{K}:{mm} {z}\",\"{H}:{mm}:{ss}\",\"{H}:{mm}:{ss} {z}\",\"{a}{K}:{mm}:{ss}\",\"{a}{K}:{mm}:{ss} {z}\",\"{HH}時\",\"{HH}時 {z}\",\"{a}{KK}時\",\"{a}{KK}時 {z}\",\"{s} (時: {HH}時)\",\"{a}{KK}時 (秒: {s})\",\"{HH}時 (秒: {s})\",\"{HH}:{mm}\",\"{HH}:{mm} {z}\",\"{a}{KK}:{mm}\",\"{a}{KK}:{mm} {z}\",\"{HH}:{mm}:{ss}\",\"{HH}:{mm}:{ss} {z}\",\"{a}{KK}:{mm}:{ss}\",\"{a}{KK}:{mm}:{ss} {z}\"],\"i\":\"1ABABABCDCDCDCDCDCDEFEFEFGHGHGHGHGHGHEFEFEFGHGHGHGHGHGHIJKLIJMMNNMMMMNNMMOPQROPSTUVSTSTUVSTOPQROPSTUVSTSTUVSTWXYZWXaabbaaccbbccdefgdehijkhihijkhidefgdehijkhihijkhi\"},\"g\":[\"{1} {0}\",\"{0} ({1})\"],\"gi\":\"-00000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000\",\"ds\":[\"{y}年{M}月{d}日{EEEE}\",\"{y}年{M}月{d}日\",\"{y}/{MM}/{dd}\",\"{y}/{MM}/{dd}\"],\"ts\":[\"{H}時{mm}分{ss}秒 {zzzz}\",\"{H}:{mm}:{ss} {z}\",\"{H}:{mm}:{ss}\",\"{H}:{mm}\"],\"sg\":[\"{1} {0}\",\"{1} {0}\",\"{1} {0}\",\"{1} {0}\"]},\"r\":{\"l\":{\"year\":{\"f\":{\"other\":\"{0} 年後\"},\"p\":{\"other\":\"{0} 年前\"},\"a\":{\"0\":\"今年\",\"1\":\"来年\",\"-1\":\"昨年\"}},\"quarter\":{\"f\":{\"other\":\"{0} 四半期後\"},\"p\":{\"other\":\"{0} 四半期前\"},\"a\":{\"0\":\"今四半期\",\"1\":\"翌四半期\",\"-1\":\"前四半期\"}},\"month\":{\"f\":{\"other\":\"{0} か月後\"},\"p\":{\"other\":\"{0} か月前\"},\"a\":{\"0\":\"今月\",\"1\":\"来月\",\"-1\":\"先月\"}},\"week\":{\"f\":{\"other\":\"{0} 週間後\"},\"p\":{\"other\":\"{0} 週間前\"},\"a\":{\"0\":\"今週\",\"1\":\"来週\",\"-1\":\"先週\"}},\"day\":{\"f\":{\"other\":\"{0} 日後\"},\"p\":{\"other\":\"{0} 日前\"},\"a\":{\"0\":\"今日\",\"1\":\"明日\",\"2\":\"明後日\",\"-2\":\"一昨日\",\"-1\":\"昨日\"}},\"hour\":{\"f\":{\"other\":\"{0} 時間後\"},\"p\":{\"other\":\"{0} 時間前\"},\"a\":{\"0\":\"1 時間以内\"}},\"minute\":{\"f\":{\"other\":\"{0} 分後\"},\"p\":{\"other\":\"{0} 分前\"},\"a\":{\"0\":\"1 分以内\"}},\"second\":{\"f\":{\"other\":\"{0} 秒後\"},\"p\":{\"other\":\"{0} 秒前\"},\"a\":{\"0\":\"今\"}}},\"n\":{\"year\":{\"f\":{\"other\":\"{0}年後\"},\"p\":{\"other\":\"{0}年前\"},\"a\":{\"0\":\"今年\",\"1\":\"来年\",\"-1\":\"昨年\"}},\"quarter\":{\"f\":{\"other\":\"{0}四半期後\"},\"p\":{\"other\":\"{0}四半期前\"},\"a\":{\"0\":\"今四半期\",\"1\":\"翌四半期\",\"-1\":\"前四半期\"}},\"month\":{\"f\":{\"other\":\"{0}か月後\"},\"p\":{\"other\":\"{0}か月前\"},\"a\":{\"0\":\"今月\",\"1\":\"来月\",\"-1\":\"先月\"}},\"week\":{\"f\":{\"other\":\"{0}週間後\"},\"p\":{\"other\":\"{0}週間前\"},\"a\":{\"0\":\"今週\",\"1\":\"来週\",\"-1\":\"先週\"}},\"day\":{\"f\":{\"other\":\"{0}日後\"},\"p\":{\"other\":\"{0}日前\"},\"a\":{\"0\":\"今日\",\"1\":\"明日\",\"2\":\"明後日\",\"-2\":\"一昨日\",\"-1\":\"昨日\"}},\"hour\":{\"f\":{\"other\":\"{0}時間後\"},\"p\":{\"other\":\"{0}時間前\"},\"a\":{\"0\":\"1 時間以内\"}},\"minute\":{\"f\":{\"other\":\"{0}分後\"},\"p\":{\"other\":\"{0}分前\"},\"a\":{\"0\":\"1 分以内\"}},\"second\":{\"f\":{\"other\":\"{0}秒後\"},\"p\":{\"other\":\"{0}秒前\"},\"a\":{\"0\":\"今\"}}}},\"l\":{\"cl\":[\"、\",\"、\",\"、\",\"、\"],\"cs\":[\"、\",\"、\",\"、\",\"、\"],\"cn\":[\"、\",\"、\",\"、\",\"、\"],\"dl\":[\"または\",\"、\",\"、\",\"、または\"],\"ds\":[\"または\",\"、\",\"、\",\"、または\"],\"dn\":[\"または\",\"、\",\"、\",\"、または\"],\"ul\":[\" \",\" \",\" \",\" \"],\"us\":[\" \",\" \",\" \",\" \"],\"un\":[\"\",\"\",\"\",\"\"]}}"
	};
}));
// ../../packages/tern/dist/server/intl.js
/**
* Sets where the default locale and time zone come from: Tern Native
* passes the phone's. Internal.
*/
function setIntlDefaults(d) {
	if (d.locale) defaultLocale = d.locale;
	if (d.timeZone) defaultZone = d.timeZone;
}
/** A tag in its canonical case, without extensions: de_de-u-nu-latn is de-DE. */
function canonical(tag) {
	const parts = String(tag).replace(/_/g, "-").split("-");
	const out = [];
	for (let i = 0; i < parts.length; i++) {
		const p = parts[i];
		if (i > 0 && p.length === 1) break;
		if (i === 0) out.push(p.toLowerCase());
		else if (p.length === 4 && /^[a-z]+$/i.test(p)) out.push(p[0].toUpperCase() + p.slice(1).toLowerCase());
		else if (p.length === 2 || /^\d{3}$/.test(p)) out.push(p.toUpperCase());
		else out.push(p.toLowerCase());
	}
	return out.join("-");
}
/** The data key of a canonical tag, or undefined for a language without data. */
function dataKey(tag) {
	if (LOCALE_DATA[tag]) return tag;
	const parts = tag.split("-");
	const lang = parts[0];
	const region = parts.slice(1).find((p) => p.length === 2 || /^\d{3}$/.test(p));
	if (region && LOCALE_DATA[`${lang}-${region}`]) return `${lang}-${region}`;
	if (lang === "en" && region && !US_LIKE.has(region)) return "en-GB";
	if (lang === "de" && region === "LI") return "de-CH";
	return LOCALE_DATA[lang] ? lang : void 0;
}
function resolveLocale(locales) {
	const asked = (locales === void 0 ? [] : Array.isArray(locales) ? locales : [locales]).map(String);
	const all = [
		...asked,
		defaultLocale(),
		"en-US"
	];
	for (let i = 0; i < all.length; i++) {
		const tag = canonical(all[i]);
		const key = dataKey(tag);
		if (key) return {
			tag,
			key,
			lang: key.split("-")[0],
			fallback: i >= asked.length
		};
	}
	return {
		tag: "en-US",
		key: "en",
		lang: "en",
		fallback: true
	};
}
function merge(a, b) {
	const out = { ...a };
	for (const [k, v] of Object.entries(b)) {
		const old = out[k];
		if (v === null) delete out[k];
		else if (typeof v === "object" && !Array.isArray(v) && typeof old === "object" && old !== null && !Array.isArray(old)) out[k] = merge(old, v);
		else out[k] = v;
	}
	return out;
}
function data(key) {
	let d = loaded$1.get(key);
	if (!d) {
		const raw = JSON.parse(LOCALE_DATA[key]);
		const parent = raw.p;
		delete raw.p;
		d = typeof parent === "string" ? merge(data(parent), raw) : raw;
		loaded$1.set(key, d);
	}
	return d;
}
function supportedLocalesOf(locales) {
	return (locales === void 0 ? [] : Array.isArray(locales) ? locales : [locales]).map((l) => canonical(String(l))).filter((t) => dataKey(t) !== void 0);
}
/** The operands of a number as shown: "1.50" has n 1.5, i 1 and v 2. */
function operands(digits) {
	const [int = "0", frac = ""] = digits.split(".");
	return {
		n: Number(digits),
		i: Number(int),
		v: frac.length
	};
}
function plural(lang, digits, ordinal = false, e = 0) {
	const o = operands(digits);
	if (ordinal) {
		if (lang === "en") {
			const n10 = o.n % 10;
			const n100 = o.n % 100;
			if (n10 === 1 && n100 !== 11) return "one";
			if (n10 === 2 && n100 !== 12) return "two";
			if (n10 === 3 && n100 !== 13) return "few";
		}
		if (lang === "fr" && o.n === 1) return "one";
		if (lang === "it" && [
			11,
			8,
			80,
			800
		].includes(o.n)) return "many";
		return "other";
	}
	switch (lang) {
		case "ja": return "other";
		case "fr":
			if (o.i === 0 || o.i === 1) return "one";
			return millions(o, e) ? "many" : "other";
		case "pt":
			if (o.i === 0 || o.i === 1) return "one";
			return millions(o, e) ? "many" : "other";
		case "es":
			if (o.n === 1) return "one";
			return millions(o, e) ? "many" : "other";
		case "it":
			if (o.i === 1 && o.v === 0) return "one";
			return millions(o, e) ? "many" : "other";
		default: return o.i === 1 && o.v === 0 ? "one" : "other";
	}
}
/** A number in plain decimal digits: 1.5e+21 is 1500000000000000000000. */
function plain(s) {
	const m = /^(\d+)(?:\.(\d+))?e([+-]\d+)$/.exec(s);
	if (!m) return s;
	const digits = m[1] + (m[2] ?? "");
	const point = m[1].length + Number(m[3]);
	if (point <= 0) return "0." + "0".repeat(-point) + digits;
	if (point >= digits.length) return digits + "0".repeat(point - digits.length);
	return digits.slice(0, point) + "." + digits.slice(point);
}
/**
* Digits (plain, not negative) rounded half away from zero to frac
* fraction digits; a negative frac rounds to tens, hundreds, ….
*/
function roundAt(s, frac) {
	const [int, f = ""] = s.split(".");
	if (f.length <= frac) return s;
	const digits = int + f;
	const cut = int.length + frac;
	if (cut < 0) return "0";
	let keep = digits.slice(0, cut);
	if (digits[cut] >= "5") {
		let i = keep.length - 1;
		while (i >= 0 && keep[i] === "9") i--;
		keep = i < 0 ? "1" + "0".repeat(keep.length) : keep.slice(0, i) + String(Number(keep[i]) + 1) + "0".repeat(keep.length - i - 1);
	} else if (!keep) keep = "0";
	const point = keep.length - Math.max(frac, 0);
	if (frac <= 0) return (keep + "0".repeat(-frac)).replace(/^0+(?=\d)/, "");
	return (keep.slice(0, point) || "0") + "." + keep.slice(point);
}
/** The exponent of the first significant digit of plain digits: 2 for 123, -2 for 0.012. */
function magnitude(s) {
	const [int, f = ""] = s.split(".");
	const i = int.replace(/^0+/, "");
	if (i) return i.length - 1;
	const z = f.search(/[1-9]/);
	return z < 0 ? 0 : -(z + 1);
}
/**
* x (not negative) rounded as r says, in plain decimal digits. Like ICU,
* it rounds the shortest decimal that is x (1.005 is 1.01 to two
* places), not its binary value.
*/
function round(x, r) {
	let s = typeof x === "string" ? x : plain(String(x));
	if (r.maxS !== void 0) {
		const zero = !/[1-9]/.test(s);
		if (!zero) {
			s = roundAt(s, r.maxS - 1 - magnitude(s));
			if (s.includes(".")) {
				const sig = () => s.replace(".", "").replace(/^0+/, "").length;
				while (s.endsWith("0") && sig() > (r.minS ?? 1)) s = s.slice(0, -1);
				if (s.endsWith(".")) s = s.slice(0, -1);
			}
		} else s = "0";
		const have = zero ? 1 : s.replace(".", "").replace(/^0+/, "").length;
		const need = (r.minS ?? 1) - have;
		if (need > 0) s += (s.includes(".") ? "" : ".") + "0".repeat(need);
		return s;
	}
	s = roundAt(s, r.maxF);
	let [int, frac = ""] = s.split(".");
	while (frac.length > r.minF && frac.endsWith("0")) frac = frac.slice(0, -1);
	if (frac.length < r.minF) frac += "0".repeat(r.minF - frac.length);
	return frac ? `${int}.${frac}` : int;
}
/** Plain digits times 10 to the power e. */
function shift(s, e) {
	const [int, f = ""] = s.split(".");
	const digits = int + f;
	const point = int.length + e;
	let out;
	if (point <= 0) out = "0." + "0".repeat(-point) + digits;
	else if (point >= digits.length) out = digits + "0".repeat(point - digits.length);
	else out = digits.slice(0, point) + "." + digits.slice(point);
	out = out.replace(/^0+(?=\d)/, "");
	return out.includes(".") ? out.replace(/\.?0+$/, "") : out;
}
function join(parts) {
	let s = "";
	for (const p of parts) s += p.value;
	return s;
}
/** Literal text as parts, with consecutive literals merged. */
function pushLiteral(parts, text, type = "literal") {
	if (!text) return;
	const last = parts[parts.length - 1];
	if (last && last.type === type && type === "literal") last.value += text;
	else parts.push({
		type,
		value: text
	});
}
/** A time pattern's kind, for its glue to a weekday (as in scripts/intl-data.mjs). */
function timeKind(p) {
	return (/\{[hK]/.test(p) ? "h" : /\{[Hk]/.test(p) ? "H" : "-") + (/\{m/.test(p) ? "m" : "");
}
/** A pattern of a table (scripts/intl-data.mjs) by its index, or undefined. */
function lookup(t, i) {
	const B64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
	const n = t.i[0] === "2" ? B64.indexOf(t.i[1 + 2 * i]) * 64 + B64.indexOf(t.i[2 + 2 * i]) : B64.indexOf(t.i[1 + i]);
	return n > 0 ? t.p[n - 1] : void 0;
}
/**
* The options a Date method formats with (ECMA-402's ToDateTimeOptions):
* the date's or the time's numeric fields when none is given.
*/
function dateTimeOptions(options, required, defaults) {
	const o = options === void 0 || options === null ? {} : { ...options };
	let need = true;
	if (required !== "time" && DATE_FIELDS.some((k) => o[k] !== void 0)) need = false;
	if (required !== "date" && TIME_FIELDS.some((k) => o[k] !== void 0)) need = false;
	if (o.dateStyle !== void 0 || o.timeStyle !== void 0) need = false;
	if (required === "date" && o.timeStyle !== void 0) throw new TypeError("Invalid option : timeStyle");
	if (required === "time" && o.dateStyle !== void 0) throw new TypeError("Invalid option : dateStyle");
	if (need && defaults !== "time") o.year = o.month = o.day = "numeric";
	if (need && defaults !== "date") o.hour = o.minute = o.second = "numeric";
	return o;
}
/**
* The zone dates are shown in: UTC, a fixed offset (Etc/GMT-1,
* +01:00), or the engine's local time, which Tern Native sets to the
* phone's zone. Another named zone than that is shown in local time.
*/
function zone(tz) {
	if (tz === void 0) {
		const d = defaultZone();
		return d && UTC_ZONES.has(d.toUpperCase()) ? {
			name: "UTC",
			utc: true
		} : {
			name: d ?? "UTC",
			utc: false
		};
	}
	const name = String(tz);
	const up = name.toUpperCase();
	if (UTC_ZONES.has(up)) return {
		name: "UTC",
		utc: true
	};
	let m = /^ETC\/GMT([+-])(\d{1,2})$/.exec(up);
	if (m) return {
		name: `Etc/GMT${m[1]}${Number(m[2])}`,
		utc: true,
		offset: (m[1] === "+" ? -60 : 60) * Number(m[2])
	};
	m = /^([+-])(\d{2}):?(\d{2})$/.exec(name);
	if (m) return {
		name,
		utc: true,
		offset: (m[1] === "-" ? -1 : 1) * (Number(m[2]) * 60 + Number(m[3]))
	};
	return {
		name,
		utc: false
	};
}
function collationKey(str, ignorePunctuation, numeric) {
	const k = {
		p: [],
		s: [],
		t: []
	};
	const chars = [...str.normalize("NFKD")];
	for (let i = 0; i < chars.length; i++) {
		const ch = chars[i];
		if (/\p{M}/u.test(ch)) {
			if (k.s.length) k.s[k.s.length - 1] += ch;
			continue;
		}
		if (numeric && /\d/.test(ch)) {
			let j = i;
			while (j < chars.length && /\d/.test(chars[j])) j++;
			const run = chars.slice(i, j).join("").replace(/^0+(?=\d)/, "");
			k.p.push(5570560 + run.length, ...[...run].map((d) => 5574656 + d.charCodeAt(0)));
			for (let n = 0; n <= run.length; n++) {
				k.s.push("");
				k.t.push(0);
			}
			i = j - 1;
			continue;
		}
		const lower = ch.toLowerCase();
		const group = /\s/.test(ch) ? 1 : /\p{P}/u.test(ch) ? 2 : /\p{S}/u.test(ch) ? 3 : /\p{N}/u.test(ch) ? 5 : /\p{L}/u.test(ch) ? 6 : 7;
		if (ignorePunctuation && group <= 2) continue;
		const base = EXPANSIONS[lower] ?? lower;
		const t = ch !== lower ? 1 : 0;
		for (const b of base) {
			k.p.push(group * 1114112 + b.codePointAt(0));
			k.s.push(STROKED.has(lower) ? "̸" : lower === "ß" ? "" : "");
			k.t.push(t);
		}
	}
	return k;
}
function compareLists(a, b) {
	for (let i = 0; i < Math.min(a.length, b.length); i++) if (a[i] !== b[i]) return a[i] < b[i] ? -1 : 1;
	return a.length === b.length ? 0 : a.length < b.length ? -1 : 1;
}
function callable(cls) {
	const Ctor = cls;
	const f = function(...args) {
		return new Ctor(...args);
	};
	Object.defineProperty(f, "name", { value: cls.name });
	Object.defineProperty(f, "length", { value: 0 });
	f.prototype = cls.prototype;
	Object.defineProperty(cls.prototype, "constructor", {
		value: f,
		writable: true,
		configurable: true
	});
	for (const k of Object.getOwnPropertyNames(cls)) if (k !== "prototype" && k !== "name" && k !== "length") Object.defineProperty(f, k, Object.getOwnPropertyDescriptor(cls, k));
	return f;
}
/**
* Installs the shim as globalThis.Intl, with the methods that format
* through it: Number's, BigInt's, Date's and Array's toLocaleString,
* Date's toLocaleDateString and toLocaleTimeString, and String's
* localeCompare (the engines' own ignore the locale).
*/
function installIntl(g) {
	g.Intl = IntlShim;
	const define = (proto, name, value) => Object.defineProperty(proto, name, {
		value,
		configurable: true,
		writable: true
	});
	define(Number.prototype, "toLocaleString", function(locales, options) {
		return new NumberFormat(locales, options).format(Number(this));
	});
	if (typeof BigInt === "function") define(BigInt.prototype, "toLocaleString", function(locales, options) {
		return new NumberFormat(locales, options).format(this.valueOf());
	});
	const date = (required, defaults) => function(locales, options) {
		const t = this.getTime();
		if (Number.isNaN(t)) return "Invalid Date";
		return new DateTimeFormat(locales, dateTimeOptions(options, required, defaults)).format(t);
	};
	define(Date.prototype, "toLocaleString", date("any", "all"));
	define(Date.prototype, "toLocaleDateString", date("date", "date"));
	define(Date.prototype, "toLocaleTimeString", date("time", "time"));
	define(Array.prototype, "toLocaleString", function(locales, options) {
		return Array.from(this, (v) => v === void 0 || v === null ? "" : v.toLocaleString(locales, options)).join(",");
	});
	define(String.prototype, "localeCompare", function(that, locales, options) {
		return new Collator(locales, options).compare(String(this), String(that));
	});
}
var defaultLocale, defaultZone, US_LIKE, loaded$1, millions, CATEGORIES, ORDINAL_CATEGORIES, NUMBER_PARTS, isLetter, NumberFormat, WIDTHS, NUMERIC, MONTHS, STYLES, DATE_FIELDS, TIME_FIELDS, at, UTC_ZONES, pad2, TOKEN_TYPES, DateTimeFormat, PluralRules, RT_UNITS, RelativeTimeFormat, ListFormat, EXPANSIONS, STROKED, Collator, IntlLocale, Segmenter, IntlShim;
var init_intl = __esmMin((() => {
	init_intl_data();
	defaultLocale = () => "en-US";
	defaultZone = () => void 0;
	US_LIKE = /* @__PURE__ */ new Set([
		"US",
		"PR",
		"VI",
		"UM",
		"AS",
		"GU",
		"MP",
		"PH",
		"CA"
	]);
	loaded$1 = /* @__PURE__ */ new Map();
	millions = (o, e) => e === 0 && o.i !== 0 && o.i % 1e6 === 0 && o.v === 0 || e > 5;
	CATEGORIES = {
		fr: [
			"one",
			"many",
			"other"
		],
		pt: [
			"one",
			"many",
			"other"
		],
		es: [
			"one",
			"many",
			"other"
		],
		it: [
			"one",
			"many",
			"other"
		],
		ja: ["other"]
	};
	ORDINAL_CATEGORIES = {
		en: [
			"one",
			"two",
			"few",
			"other"
		],
		fr: ["one", "other"],
		it: ["many", "other"]
	};
	NUMBER_PARTS = /* @__PURE__ */ new Set([
		"integer",
		"group",
		"decimal",
		"fraction"
	]);
	isLetter = (c) => c !== void 0 && /\p{L}/u.test(c);
	NumberFormat = class {
		#loc;
		#d;
		#o;
		#r;
		#explicit;
		#group;
		constructor(locales, options) {
			const o = { ...options ?? {} };
			this.#loc = resolveLocale(locales);
			this.#d = data(this.#loc.key);
			const style = String(o.style ?? "decimal");
			const currency = o.currency === void 0 ? void 0 : String(o.currency).toUpperCase();
			if (style === "currency" && currency === void 0) throw new TypeError("Currency code is required with currency style.");
			const notation = String(o.notation ?? "standard");
			const cd = currency === void 0 ? 2 : CURRENCY_DIGITS[currency] ?? 2;
			const minFDefault = style === "currency" && notation !== "compact" ? cd : 0;
			const maxFDefault = style === "currency" && notation !== "compact" ? cd : style === "percent" ? 0 : notation === "compact" ? 0 : 3;
			const int = (v, lo, hi, name) => {
				const n = Math.floor(Number(v));
				if (!(n >= lo && n <= hi)) throw new RangeError(`${name} value is out of range.`);
				return n;
			};
			let r;
			this.#explicit = true;
			if (o.minimumSignificantDigits !== void 0 || o.maximumSignificantDigits !== void 0) {
				const minS = o.minimumSignificantDigits === void 0 ? 1 : int(o.minimumSignificantDigits, 1, 21, "minimumSignificantDigits");
				r = {
					minF: 0,
					maxF: 0,
					minS,
					maxS: o.maximumSignificantDigits === void 0 ? 21 : int(o.maximumSignificantDigits, minS, 21, "maximumSignificantDigits")
				};
			} else if (o.minimumFractionDigits !== void 0 || o.maximumFractionDigits !== void 0) {
				let minF = o.minimumFractionDigits === void 0 ? void 0 : int(o.minimumFractionDigits, 0, 100, "minimumFractionDigits");
				let maxF = o.maximumFractionDigits === void 0 ? void 0 : int(o.maximumFractionDigits, 0, 100, "maximumFractionDigits");
				if (minF === void 0) minF = Math.min(minFDefault, maxF);
				else if (maxF === void 0) maxF = Math.max(maxFDefault, minF);
				else if (minF > maxF) throw new RangeError("maximumFractionDigits value is out of range.");
				r = {
					minF,
					maxF
				};
			} else {
				r = {
					minF: minFDefault,
					maxF: maxFDefault
				};
				this.#explicit = false;
			}
			this.#r = r;
			const grouping = o.useGrouping;
			this.#group = grouping === false || grouping === "false" ? "off" : grouping === true || grouping === "always" ? "always" : grouping === "min2" ? "min2" : notation === "compact" ? "min2" : "auto";
			this.#o = {
				style,
				currency,
				currencyDisplay: String(o.currencyDisplay ?? "symbol"),
				minimumIntegerDigits: o.minimumIntegerDigits === void 0 ? 1 : int(o.minimumIntegerDigits, 1, 21, "minimumIntegerDigits"),
				notation,
				compactDisplay: String(o.compactDisplay ?? "short"),
				signDisplay: String(o.signDisplay ?? "auto"),
				trailingZeroDisplay: String(o.trailingZeroDisplay ?? "auto")
			};
		}
		format = (value) => join(this.formatToParts(value));
		formatToParts(value) {
			const o = this.#o;
			const n = this.#d.n;
			let x;
			let digits;
			let negative;
			if (typeof value === "bigint") {
				negative = value < 0;
				digits = String(negative ? -value : value);
				x = Number(digits);
			} else {
				x = Number(value);
				negative = x < 0 || Object.is(x, -0);
				x = Math.abs(x);
			}
			const sign = String(o.signDisplay);
			let num;
			let zero;
			let compact;
			if (Number.isNaN(x)) {
				num = [{
					type: "nan",
					value: n.nan
				}];
				zero = true;
				negative = false;
			} else if (x === 1e400) {
				num = [{
					type: "infinity",
					value: n.inf
				}];
				zero = false;
			} else {
				let str = digits ?? plain(String(x));
				if (o.style === "percent") str = shift(str, 2);
				const r = this.#r;
				let group = this.#group;
				if (o.notation === "compact") {
					const c = this.#compact(str);
					compact = c.pattern;
					digits = c.digits;
				} else if (o.notation === "scientific" || o.notation === "engineering") {
					let e = /[1-9]/.test(str) ? magnitude(str) : 0;
					if (o.notation === "engineering") e -= (e % 3 + 3) % 3;
					let m = round(shift(str, -e), this.#explicit ? r : {
						minF: 0,
						maxF: 3
					});
					if (Number(m) >= (o.notation === "engineering" ? 1e3 : 10)) {
						e += o.notation === "engineering" ? 3 : 1;
						m = round(shift(str, -e), this.#explicit ? r : {
							minF: 0,
							maxF: 3
						});
					}
					digits = m;
					compact = `#E${e}`;
					group = "off";
				} else digits = round(str, r);
				if (o.trailingZeroDisplay === "stripIfInteger" && /^\d+\.0+$/.test(digits)) digits = digits.slice(0, digits.indexOf("."));
				zero = !/[1-9]/.test(digits);
				num = this.#digits(digits, group);
			}
			let s = "";
			switch (sign) {
				case "never": break;
				case "always":
					s = negative ? "-" : "+";
					break;
				case "exceptZero":
					s = zero ? "" : negative ? "-" : "+";
					break;
				case "negative":
					s = negative && !zero ? "-" : "";
					break;
				default: s = negative ? "-" : "";
			}
			const pats = o.style === "currency" ? n.c : o.style === "percent" ? n.p : n.d;
			let pat = s === "" ? pats[0] : pats[1];
			if (s === "+") pat = pat.replace("-", "+");
			const parts = [];
			let currency = "";
			if (o.style === "currency") {
				const code = String(o.currency);
				currency = o.currencyDisplay === "code" || o.currencyDisplay === "name" ? code : o.currencyDisplay === "narrowSymbol" ? n.nsym[code] ?? n.sym[code] ?? code : n.sym[code] ?? code;
			}
			for (const ch of pat) if (ch === "#") {
				if (compact === void 0) parts.push(...num);
				else {
					for (const c of compact) if (c === "#") parts.push(...num);
					else if (c === "E") pushLiteral(parts, "E", "exponentSeparator");
					else pushLiteral(parts, c, /\s/.test(c) ? "literal" : "compact");
					for (let i = parts.length - 1; i > 0; i--) {
						const p = parts[i];
						const prev = parts[i - 1];
						if (p.type === prev.type && (p.type === "compact" || p.type === "literal")) {
							prev.value += p.value;
							parts.splice(i, 1);
						}
					}
					if (o.notation === "scientific" || o.notation === "engineering") {
						const at = parts.findIndex((p) => p.type === "exponentSeparator");
						if (at >= 0) {
							const exp = parts.splice(at + 1).map((p) => p.value).join("");
							if (exp.startsWith("-")) parts.push({
								type: "exponentMinusSign",
								value: n.minus
							}, {
								type: "exponentInteger",
								value: exp.slice(1)
							});
							else parts.push({
								type: "exponentInteger",
								value: exp
							});
						}
					}
				}
			} else if (ch === "¤") parts.push({
				type: "currency",
				value: currency
			});
			else if (ch === "-") parts.push({
				type: "minusSign",
				value: n.minus
			});
			else if (ch === "+") parts.push({
				type: "plusSign",
				value: n.plus
			});
			else if (ch === "%") parts.push({
				type: "percentSign",
				value: n.pct
			});
			else pushLiteral(parts, ch);
			for (let i = 0; i < parts.length; i++) {
				if (parts[i].type !== "currency") continue;
				const v = parts[i].value;
				const next = parts[i + 1];
				const prev = parts[i - 1];
				if (next && NUMBER_PARTS.has(next.type) && isLetter(v[v.length - 1])) parts.splice(i + 1, 0, {
					type: "literal",
					value: "\xA0"
				});
				if (prev && NUMBER_PARTS.has(prev.type) && isLetter(v[0])) {
					parts.splice(i, 0, {
						type: "literal",
						value: "\xA0"
					});
					i++;
				}
			}
			return parts;
		}
		/** Digits (plain, not negative) as integer, group, decimal and fraction parts. */
		#digits(digits, group) {
			const n = this.#d.n;
			const cur = this.#o.style === "currency";
			const grp = (cur ? n.cgrp : void 0) ?? n.grp;
			const dec = (cur ? n.cdec : void 0) ?? n.dec;
			let [int = "0", frac] = digits.split(".");
			const minInt = Number(this.#o.minimumIntegerDigits);
			if (int.length < minInt) int = "0".repeat(minInt - int.length) + int;
			const parts = [];
			const min = group === "always" ? 1 : group === "min2" ? Math.max(2, n.mg) : n.mg;
			if (group !== "off" && int.length >= 3 + min) {
				let first = int.length % 3 || 3;
				parts.push({
					type: "integer",
					value: int.slice(0, first)
				});
				for (; first < int.length; first += 3) parts.push({
					type: "group",
					value: grp
				}, {
					type: "integer",
					value: int.slice(first, first + 3)
				});
			} else parts.push({
				type: "integer",
				value: int
			});
			if (frac !== void 0) parts.push({
				type: "decimal",
				value: dec
			}, {
				type: "fraction",
				value: frac
			});
			return parts;
		}
		/** Compact notation: digits scaled to their magnitude's pattern, rounded. */
		#compact(str) {
			const list = this.#d.n.k[this.#o.compactDisplay === "long" ? "l" : "s"];
			let mag = /[1-9]/.test(str) ? magnitude(str) : 0;
			for (let pass = 0; pass < 2; pass++) {
				const entry = list[Math.max(0, Math.min(mag, list.length - 1))];
				const div = entry ? entry[0] : 0;
				const scaled = shift(str, -div);
				let r = this.#r;
				if (!this.#explicit) r = magnitude(scaled) >= 1 ? {
					minF: 0,
					maxF: 0
				} : {
					minF: 0,
					maxF: 0,
					minS: 1,
					maxS: 2
				};
				const digits = round(scaled, r);
				if (pass === 0 && mag >= 0 && magnitude(shift(digits, div)) > mag && mag + 1 < list.length) {
					mag++;
					continue;
				}
				if (!entry) return {
					digits,
					pattern: void 0
				};
				const by = entry[1];
				const cat = plural(this.#loc.lang, digits, false, div);
				return {
					digits,
					pattern: (digits === "1" ? by["=1"] : void 0) ?? by[cat] ?? by.other
				};
			}
			return {
				digits: round(str, this.#r),
				pattern: void 0
			};
		}
		formatRange(a, b) {
			return `${this.format(a)}–${this.format(b)}`;
		}
		resolvedOptions() {
			const o = this.#o;
			const out = {
				locale: this.#loc.tag,
				numberingSystem: "latn",
				style: o.style
			};
			if (o.style === "currency") {
				out.currency = o.currency;
				out.currencyDisplay = o.currencyDisplay;
				out.currencySign = "standard";
			}
			out.minimumIntegerDigits = o.minimumIntegerDigits;
			if (this.#r.maxS !== void 0) {
				out.minimumSignificantDigits = this.#r.minS;
				out.maximumSignificantDigits = this.#r.maxS;
			} else {
				out.minimumFractionDigits = this.#r.minF;
				out.maximumFractionDigits = this.#r.maxF;
			}
			out.useGrouping = this.#group === "off" ? false : this.#group;
			out.notation = o.notation;
			if (o.notation === "compact") out.compactDisplay = o.compactDisplay;
			out.signDisplay = o.signDisplay;
			const compactRounding = o.notation === "compact" && !this.#explicit;
			if (compactRounding) {
				out.minimumSignificantDigits = 1;
				out.maximumSignificantDigits = 2;
			}
			out.roundingIncrement = 1;
			out.roundingMode = "halfExpand";
			out.roundingPriority = compactRounding ? "morePrecision" : "auto";
			out.trailingZeroDisplay = o.trailingZeroDisplay;
			return out;
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	WIDTHS = [
		void 0,
		"long",
		"short",
		"narrow"
	];
	NUMERIC = [
		void 0,
		"numeric",
		"2-digit"
	];
	MONTHS = [
		void 0,
		"numeric",
		"2-digit",
		"long",
		"short",
		"narrow"
	];
	STYLES = [
		"full",
		"long",
		"medium",
		"short"
	];
	DATE_FIELDS = [
		"weekday",
		"year",
		"month",
		"day"
	];
	TIME_FIELDS = [
		"dayPeriod",
		"hour",
		"minute",
		"second",
		"fractionalSecondDigits"
	];
	at = (list, v) => Math.max(0, list.indexOf(v === void 0 ? void 0 : String(v)));
	UTC_ZONES = /* @__PURE__ */ new Set([
		"UTC",
		"ETC/UTC",
		"GMT",
		"ETC/GMT",
		"UCT",
		"ETC/UCT",
		"ETC/UNIVERSAL",
		"UNIVERSAL",
		"ETC/ZULU",
		"ZULU",
		"ETC/GMT0",
		"ETC/GMT+0",
		"ETC/GMT-0",
		"GMT0"
	]);
	pad2 = (n) => (n < 10 ? "0" : "") + n;
	TOKEN_TYPES = {
		d: "day",
		M: "month",
		L: "month",
		y: "year",
		E: "weekday",
		c: "weekday",
		h: "hour",
		H: "hour",
		K: "hour",
		k: "hour",
		m: "minute",
		s: "second",
		a: "dayPeriod",
		z: "timeZoneName"
	};
	DateTimeFormat = class {
		#loc;
		#d;
		#o;
		#zone;
		#pattern;
		constructor(locales, options) {
			const o = dateTimeOptions(options, "any", "date");
			this.#loc = resolveLocale(locales);
			this.#d = data(this.#loc.key);
			this.#zone = zone(o.timeZone);
			const hc = o.hour12 === true || o.hourCycle === "h11" || o.hourCycle === "h12" ? 1 : o.hour12 === false || o.hourCycle === "h23" || o.hourCycle === "h24" ? 2 : 0;
			const d = this.#d.d;
			const z = o.timeZoneName === void 0 ? 0 : 1;
			if (o.dateStyle !== void 0 || o.timeStyle !== void 0) {
				const ds = STYLES.indexOf(String(o.dateStyle));
				const ts = STYLES.indexOf(String(o.timeStyle));
				if (o.dateStyle !== void 0 && ds < 0 || o.timeStyle !== void 0 && ts < 0) throw new RangeError("Value is out of range for dateStyle or timeStyle");
				const date = ds >= 0 ? d.ds[ds] : "";
				const time = ts >= 0 ? d.ts[ts] : "";
				this.#pattern = date && time ? d.sg[ds].replace("{1}", date).replace("{0}", time) : date || time;
			} else {
				const di = ((at(WIDTHS, o.weekday) * 3 + at(NUMERIC, o.year)) * 6 + at(MONTHS, o.month)) * 3 + at(NUMERIC, o.day);
				const ti = (((at(NUMERIC, o.hour) * 3 + at(NUMERIC, o.minute)) * 3 + at(NUMERIC, o.second)) * 3 + hc) * 2 + z;
				const date = di ? lookup(d.dp, di) : void 0;
				const time = ti ? lookup(d.tp, ti) : void 0;
				if (date && time && di % 54 === 0) {
					const w = di / 54 - 1;
					this.#pattern = d.wx[w * 162 + ti] ?? d.wg[w][timeKind(time)]?.replace("{0}", time) ?? `${date} ${time}`;
				} else this.#pattern = date && time ? d.g[Number(d.gi[di])].replace("{1}", date).replace("{0}", time) : date ?? time ?? "";
			}
			const out = {
				locale: this.#loc.tag,
				calendar: "gregory",
				numberingSystem: "latn",
				timeZone: this.#zone.name
			};
			const has = (k) => new RegExp(`\\{${k}`).test(this.#pattern);
			if (has("[hHKk]")) {
				out.hourCycle = has("h") ? "h12" : has("K") ? "h11" : has("k") ? "h24" : "h23";
				out.hour12 = has("[hK]");
			}
			const width = (re, v) => {
				const m = re.exec(this.#pattern)?.[1];
				if (!m) return v;
				if (/^[MLEc]{3,}$/.test(m)) return m.length === 4 ? "long" : m.length === 5 ? "narrow" : "short";
				return m.length === 2 ? "2-digit" : "numeric";
			};
			for (const [k, re] of [
				["weekday", /\{([Ec]+)\}/],
				["era", /^$/],
				["year", /\{(y+)\}/],
				["month", /\{([ML]+)\}/],
				["day", /\{(d+)\}/],
				["dayPeriod", /^$/],
				["hour", /\{([hHKk]+)\}/],
				["minute", /\{(m+)\}/],
				["second", /\{(s+)\}/],
				["fractionalSecondDigits", /^$/],
				["timeZoneName", /^$/]
			]) if (o[k] !== void 0) out[k] = width(re, o[k]);
			if (o.dateStyle !== void 0) out.dateStyle = o.dateStyle;
			if (o.timeStyle !== void 0) out.timeStyle = o.timeStyle;
			this.#o = out;
		}
		format = (value) => join(this.formatToParts(value));
		formatToParts(value) {
			const t = value === void 0 ? Date.now() : Number(value instanceof Date ? value.getTime() : value);
			if (!Number.isFinite(t)) throw new RangeError("Invalid time value");
			const z = this.#zone;
			let f;
			if (z.utc) {
				const d = new Date(t + (z.offset ?? 0) * 6e4);
				f = {
					y: d.getUTCFullYear(),
					M: d.getUTCMonth(),
					d: d.getUTCDate(),
					w: d.getUTCDay(),
					h: d.getUTCHours(),
					m: d.getUTCMinutes(),
					s: d.getUTCSeconds(),
					off: z.offset ?? 0
				};
			} else {
				const d = new Date(t);
				f = {
					y: d.getFullYear(),
					M: d.getMonth(),
					d: d.getDate(),
					w: d.getDay(),
					h: d.getHours(),
					m: d.getMinutes(),
					s: d.getSeconds(),
					off: -d.getTimezoneOffset()
				};
			}
			const L = this.#d.d;
			const parts = [];
			const re = /\{([^}]*)\}|[^{]+/g;
			let m;
			while (m = re.exec(this.#pattern)) {
				const tok = m[1];
				if (tok === void 0) {
					pushLiteral(parts, m[0]);
					continue;
				}
				const c = tok[0];
				const n = tok.length;
				let v;
				switch (c) {
					case "d":
						v = n === 2 ? pad2(f.d) : String(f.d);
						break;
					case "M":
					case "L":
						if (n <= 2) v = n === 2 ? pad2(f.M + 1) : String(f.M + 1);
						else v = (c === "L" ? L.L ?? L.M : L.M)[n === 4 ? "l" : n === 3 ? "s" : "n"][f.M];
						break;
					case "y":
						v = n === 2 ? pad2((f.y % 100 + 100) % 100) : String(f.y);
						break;
					case "E":
					case "c":
						v = (c === "c" ? L.c ?? L.E : L.E)[n === 4 ? "l" : n === 5 ? "n" : "s"][f.w];
						break;
					case "h":
					case "H":
					case "K":
					case "k": {
						const h = c === "h" ? f.h % 12 || 12 : c === "K" ? f.h % 12 : c === "k" ? f.h || 24 : f.h;
						v = n === 2 ? pad2(h) : String(h);
						break;
					}
					case "m":
						v = n === 2 ? pad2(f.m) : String(f.m);
						break;
					case "s":
						v = n === 2 ? pad2(f.s) : String(f.s);
						break;
					case "a": {
						const [, am, pm] = tok.split(":");
						v = f.h < 12 ? am ?? L.am : pm ?? L.pm;
						break;
					}
					case "z":
						v = this.#zoneName(f.off, n === 4 || this.#o.timeZoneName === "long");
						break;
					default: v = "";
				}
				parts.push({
					type: TOKEN_TYPES[c] ?? "literal",
					value: v
				});
			}
			return parts;
		}
		#zoneName(off, long) {
			const L = this.#d.d;
			if (this.#zone.utc && !this.#zone.offset) return long ? L.utcl : L.utc;
			const a = Math.abs(off);
			const sign = off < 0 ? "-" : "+";
			if (long) return L.gmtl.replace("{0}", sign + pad2(Math.floor(a / 60)) + ":" + pad2(a % 60));
			if (off === 0) return L.gmt0;
			return L.gmt.replace("{0}", sign + Math.floor(a / 60) + (a % 60 ? ":" + pad2(a % 60) : ""));
		}
		formatRange(a, b) {
			const x = this.format(a);
			const y = this.format(b);
			return x === y ? x : `${x}\u2009–\u2009${y}`;
		}
		formatRangeToParts(a, b) {
			return [{
				type: "literal",
				value: this.formatRange(a, b)
			}];
		}
		resolvedOptions() {
			return { ...this.#o };
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	PluralRules = class {
		#loc;
		#ordinal;
		#nf;
		constructor(locales, options) {
			const o = options ?? {};
			this.#loc = resolveLocale(locales);
			this.#ordinal = o.type === "ordinal";
			this.#nf = new NumberFormat("en", {
				...o,
				style: "decimal",
				useGrouping: false,
				notation: "standard",
				signDisplay: "never"
			});
		}
		select(n) {
			return plural(this.#loc.lang, this.#nf.format(Math.abs(Number(n))), this.#ordinal);
		}
		resolvedOptions() {
			const lang = this.#loc.lang;
			const cats = this.#ordinal ? ORDINAL_CATEGORIES[lang] ?? ["other"] : CATEGORIES[lang] ?? ["one", "other"];
			const nf = this.#nf.resolvedOptions();
			const digits = { minimumIntegerDigits: nf.minimumIntegerDigits };
			for (const k of [
				"minimumFractionDigits",
				"maximumFractionDigits",
				"minimumSignificantDigits",
				"maximumSignificantDigits"
			]) if (nf[k] !== void 0) digits[k] = nf[k];
			return {
				locale: this.#loc.fallback ? this.#loc.tag : this.#loc.lang,
				type: this.#ordinal ? "ordinal" : "cardinal",
				...digits,
				pluralCategories: [...cats],
				roundingIncrement: 1,
				roundingMode: "halfExpand",
				roundingPriority: "auto",
				trailingZeroDisplay: nf.trailingZeroDisplay
			};
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	RT_UNITS = [
		"year",
		"quarter",
		"month",
		"week",
		"day",
		"hour",
		"minute",
		"second"
	];
	RelativeTimeFormat = class {
		#loc;
		#d;
		#style;
		#numeric;
		#nf;
		constructor(locales, options) {
			const o = options ?? {};
			this.#loc = resolveLocale(locales);
			this.#d = data(this.#loc.key);
			this.#style = String(o.style ?? "long");
			this.#numeric = String(o.numeric ?? "always");
			this.#nf = new NumberFormat(this.#loc.tag);
		}
		format(value, unit) {
			return join(this.formatToParts(value, unit));
		}
		formatToParts(value, unit) {
			const u = String(unit).replace(/s$/, "");
			const v = Number(value);
			if (!RT_UNITS.includes(u)) throw new RangeError(`Invalid unit argument for format() '${unit}'`);
			if (!Number.isFinite(v)) throw new RangeError("Invalid value");
			const r = this.#d.r;
			const data = ((this.#style === "narrow" ? r.n ?? r.s : this.#style === "short" ? r.s : void 0) ?? r.l)[u];
			if (this.#numeric === "auto" && data.a) {
				const s = data.a[String(v)];
				if (s !== void 0) return [{
					type: "literal",
					value: s
				}];
			}
			const past = v < 0 || Object.is(v, -0);
			const num = this.#nf.formatToParts(Math.abs(v));
			const plain = new NumberFormat("en", { useGrouping: false }).format(Math.abs(v));
			const by = past ? data.p : data.f;
			const [before = "", after = ""] = (by[plural(this.#loc.lang, plain)] ?? by.other).split("{0}");
			const parts = [];
			pushLiteral(parts, before);
			for (const p of num) parts.push({
				...p,
				unit: u
			});
			pushLiteral(parts, after);
			return parts;
		}
		resolvedOptions() {
			return {
				locale: this.#loc.tag,
				style: this.#style,
				numeric: this.#numeric,
				numberingSystem: "latn"
			};
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	ListFormat = class {
		#loc;
		#seps;
		#o;
		constructor(locales, options) {
			const o = options ?? {};
			this.#loc = resolveLocale(locales);
			const type = String(o.type ?? "conjunction");
			const style = String(o.style ?? "long");
			this.#o = {
				locale: this.#loc.tag,
				type,
				style
			};
			this.#seps = data(this.#loc.key).l[type[0] + style[0]] ?? data(this.#loc.key).l.cl;
		}
		format(list) {
			return join(this.formatToParts(list));
		}
		formatToParts(list) {
			const items = [...list].map(String);
			const [pair, start, middle, end] = this.#seps;
			const parts = [];
			items.forEach((item, i) => {
				if (i > 0) {
					const sep = items.length === 2 ? pair : i === 1 ? start : i === items.length - 1 ? end : middle;
					parts.push({
						type: "literal",
						value: sep
					});
				}
				parts.push({
					type: "element",
					value: item
				});
			});
			return parts;
		}
		resolvedOptions() {
			return { ...this.#o };
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	EXPANSIONS = {
		ß: "ss",
		æ: "ae",
		œ: "oe",
		ø: "o",
		đ: "d",
		ł: "l",
		ħ: "h",
		ŧ: "t",
		þ: "th"
	};
	STROKED = /* @__PURE__ */ new Set([
		"ø",
		"đ",
		"ł",
		"ħ",
		"ŧ"
	]);
	Collator = class {
		#o;
		constructor(locales, options) {
			const o = options ?? {};
			const usage = String(o.usage ?? "sort");
			this.#o = {
				locale: resolveLocale(locales).tag,
				usage,
				sensitivity: String(o.sensitivity ?? "variant"),
				ignorePunctuation: o.ignorePunctuation === true,
				collation: "default",
				numeric: o.numeric === true || o.numeric === "true",
				caseFirst: String(o.caseFirst ?? "false")
			};
		}
		compare = (a, b) => {
			const o = this.#o;
			const x = collationKey(String(a), o.ignorePunctuation === true, o.numeric === true);
			const y = collationKey(String(b), o.ignorePunctuation === true, o.numeric === true);
			const p = compareLists(x.p, y.p);
			if (p || o.sensitivity === "base") return p;
			if (o.sensitivity !== "case") {
				const s = compareLists(x.s, y.s);
				if (s || o.sensitivity === "accent") return s;
			}
			const upper = o.caseFirst === "upper";
			const t = (k) => upper ? k.t.map((v) => 1 - v) : k.t;
			return compareLists(t(x), t(y));
		};
		resolvedOptions() {
			return { ...this.#o };
		}
		static supportedLocalesOf(locales) {
			return supportedLocalesOf(locales);
		}
	};
	IntlLocale = class {
		baseName;
		language;
		script;
		region;
		constructor(tag = "en-US") {
			this.baseName = canonical(String(tag));
			const parts = this.baseName.split("-");
			this.language = parts[0] || "en";
			this.script = parts.find((p, i) => i > 0 && p.length === 4);
			this.region = parts.find((p, i) => i > 0 && (p.length === 2 || /^\d{3}$/.test(p)));
		}
		get weekInfo() {
			return this.getWeekInfo();
		}
		getWeekInfo() {
			return (!this.region || this.region === "US" || this.region === "CA" || this.region === "JP" || this.region === "BR") && this.language !== "de" && this.language !== "fr" ? {
				firstDay: 7,
				weekend: [6, 7],
				minimalDays: 1
			} : {
				firstDay: 1,
				weekend: [6, 7],
				minimalDays: 4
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
	Segmenter = class {
		segment(input) {
			return [...String(input)].map((segment, index) => ({
				segment,
				index,
				input
			}));
		}
	};
	IntlShim = {
		NumberFormat: callable(NumberFormat),
		DateTimeFormat: callable(DateTimeFormat),
		PluralRules,
		Collator: callable(Collator),
		RelativeTimeFormat,
		ListFormat,
		Locale: IntlLocale,
		Segmenter,
		getCanonicalLocales: (l) => l === void 0 ? [] : (Array.isArray(l) ? l : [l]).map((t) => canonical(String(t))),
		supportedValuesOf: () => []
	};
}));
// ../../packages/tern/dist/runtime/builtin.js
var builtin$1;
var init_builtin = __esmMin((() => {
	builtin$1 = {
		"tern.accounts.change.button": "Confirm my new address",
		"tern.accounts.change.subject": "Confirm your new email address",
		"tern.accounts.change.text": "Hello {name},\n\nConfirm that this is your account’s new email address by opening this link:\n{link}\n\nIf you didn’t ask for this, ignore this email: your address stays as it is.",
		"tern.accounts.changed.button": "",
		"tern.accounts.changed.subject": "Your email address was changed",
		"tern.accounts.changed.text": "Hello {name},\n\nYour account’s email address was changed, and this address no longer signs in. If you didn’t do this, contact us right away.",
		"tern.accounts.error.alreadyMember": "They’re already in the team.",
		"tern.accounts.error.credentials": "Wrong email or password.",
		"tern.accounts.error.emailTaken": "An account with this email address already exists.",
		"tern.accounts.error.invalidCode": "That code didn’t work. Check the time on your phone, or use a recovery code.",
		"tern.accounts.error.invalidToken": "This link is invalid or has expired.",
		"tern.accounts.error.lastOwner": "A team needs an owner. Make someone else an owner first.",
		"tern.accounts.error.lastSignIn": "Add a password or a passkey first: this is the only way to sign in to your account.",
		"tern.accounts.error.notAllowed": "Your role in this team doesn’t allow this.",
		"tern.accounts.error.notMember": "They aren’t in this team.",
		"tern.accounts.error.passkey": "That passkey didn’t work.",
		"tern.accounts.error.tooMany": "Too many attempts. Try again in a few minutes.",
		"tern.accounts.error.unknownRole": "Choose one of the team’s roles.",
		"tern.accounts.error.wrongInvitee": "This invitation was sent to another email address. Sign in with that one to accept it.",
		"tern.accounts.error.wrongPassword": "That isn’t your current password.",
		"tern.accounts.invite.button": "Accept the invitation",
		"tern.accounts.invite.subject": "{inviter} invited you to {team}",
		"tern.accounts.invite.text": "Hello,\n\n{inviter} invited you to join {team} as {role}. Accept the invitation within a week here:\n{link}\n\nIf you weren’t expecting it, you can ignore this email.",
		"tern.accounts.new_device.subject": "A new sign-in to your account",
		"tern.accounts.new_device.text": "Hello {name},\n\nYour account was just signed in to from a device it hadn’t been used on before: {device}, from {ip}, on {time}.\n\nIf this was you, there’s nothing to do. If it wasn’t, change your password now and sign that device out in your account’s security settings.",
		"tern.accounts.reset.button": "Choose a new password",
		"tern.accounts.reset.subject": "Reset your password",
		"tern.accounts.reset.text": "Hello {name},\n\nSomeone asked to reset your password. If it was you, choose a new one here within an hour:\n{link}\n\nIf it wasn’t you, ignore this email: your password stays as it is.",
		"tern.accounts.verify.button": "Confirm my email address",
		"tern.accounts.verify.subject": "Confirm your email address",
		"tern.accounts.verify.text": "Hello {name},\n\nConfirm your email address by opening this link:\n{link}\n\nIf you didn’t create an account, you can ignore this email.",
		"tern.admin.actionTitle": "{label}?",
		"tern.admin.all": "All",
		"tern.admin.back": "All {name}",
		"tern.admin.clear": "Clear",
		"tern.admin.count": "{count, plural, one {# record} other {# records}}",
		"tern.admin.create": "Create",
		"tern.admin.delete": "Delete",
		"tern.admin.deleteDescription": "This can’t be undone.",
		"tern.admin.deleteTitle": "Delete this {name}?",
		"tern.admin.done.action": "{label}: done.",
		"tern.admin.done.created": "Created.",
		"tern.admin.done.deleted": "Deleted.",
		"tern.admin.done.saved": "Saved.",
		"tern.admin.edit": "Edit {name}",
		"tern.admin.empty": "There are no {name} yet.",
		"tern.admin.error.referenced": "Other records refer to this {name}, so it can’t be deleted.",
		"tern.admin.error.unique": "There’s already a {name} with one of these values.",
		"tern.admin.home": "Overview",
		"tern.admin.menu": "Sections",
		"tern.admin.new": "New {name}",
		"tern.admin.no": "No",
		"tern.admin.noMatches": "Nothing matches.",
		"tern.admin.passwordKept": "Leave it empty to keep the current one.",
		"tern.admin.save": "Save",
		"tern.admin.search": "Search",
		"tern.admin.searchLabel": "Search {name}",
		"tern.admin.showing": "{from}–{to} of {total}",
		"tern.admin.sortBy": "Sort by {field}",
		"tern.admin.yes": "Yes",
		"tern.billing.limit": "The {plan} plan allows {max} {limit}. Upgrade to add more.",
		"tern.native.file.button": "Choose File",
		"tern.native.file.count": "{count} files",
		"tern.native.file.library": "Photo Library",
		"tern.native.file.camera": "Take Photo",
		"tern.native.file.cameraVideo": "Take Photo or Video",
		"tern.native.file.files": "Choose File",
		"tern.native.file.cancel": "Cancel",
		"tern.ui.activity.description": "Sign-ins and changes to the account. If something wasn’t you, change your password.",
		"tern.ui.activity.empty": "Nothing yet.",
		"tern.ui.activity.identity.linked": "Linked {target}",
		"tern.ui.activity.identity.unlinked": "Unlinked {target}",
		"tern.ui.activity.member.invited": "Invited {target} as {role}",
		"tern.ui.activity.member.joined": "{target} joined as {role}",
		"tern.ui.activity.member.left": "{target} left the team",
		"tern.ui.activity.member.removed": "Removed {target}",
		"tern.ui.activity.member.role": "Changed {target} from {from} to {to}",
		"tern.ui.activity.member.uninvited": "Cancelled the invitation for {target}",
		"tern.ui.activity.mine.member.joined": "Joined {team} as {role}",
		"tern.ui.activity.mine.member.left": "Left {team}",
		"tern.ui.activity.more": "Show older",
		"tern.ui.activity.passkey.added": "Added the passkey {target}",
		"tern.ui.activity.passkey.removed": "Removed a passkey",
		"tern.ui.activity.session.others_signed_out": "Signed out all other devices",
		"tern.ui.activity.session.revoked": "Signed out a device",
		"tern.ui.activity.team.created": "Created the team {target}",
		"tern.ui.activity.team.deleted": "Deleted the team {target}",
		"tern.ui.activity.team.renamed": "Renamed the team to {target}",
		"tern.ui.activity.title": "Recent activity",
		"tern.ui.activity.user.deleted": "Deleted the account",
		"tern.ui.activity.user.email_changed": "Changed the email address to {target}",
		"tern.ui.activity.user.email_verified": "Confirmed {target}",
		"tern.ui.activity.user.password_changed": "Changed the password",
		"tern.ui.activity.user.password_reset": "Reset the password",
		"tern.ui.activity.user.sign_in_failed": "Failed sign-in attempt",
		"tern.ui.activity.user.signed_in": "Signed in",
		"tern.ui.activity.user.signed_out": "Signed out",
		"tern.ui.activity.user.signed_up": "Created the account",
		"tern.ui.activity.user.two_step_off": "Turned off two-step sign-in",
		"tern.ui.activity.user.two_step_on": "Turned on two-step sign-in",
		"tern.ui.alertDialog.cancel": "Cancel",
		"tern.ui.alertDialog.confirm": "Continue",
		"tern.ui.avatargroup.more": "{names} and {count} more",
		"tern.ui.banner.dismiss": "Dismiss",
		"tern.ui.barChart.total": "Total",
		"tern.ui.billing.cancelAnytime": "Cancel anytime.",
		"tern.ui.billing.cancels": "The plan ends on {date}, and won’t renew.",
		"tern.ui.billing.changePlan": "Change plan",
		"tern.ui.billing.choose": "Choose {plan}",
		"tern.ui.billing.current": "Your plan",
		"tern.ui.billing.interval": "Billing period",
		"tern.ui.billing.manage": "Manage billing",
		"tern.ui.billing.monthly": "Monthly",
		"tern.ui.billing.noCard": "No card needed.",
		"tern.ui.billing.pastDue": "The last payment failed. Update the payment method to keep the plan.",
		"tern.ui.billing.perMonth": "per month",
		"tern.ui.billing.perSeat": "per member",
		"tern.ui.billing.perYear": "per year",
		"tern.ui.billing.popular": "Popular",
		"tern.ui.billing.renews": "Renews on {date}.",
		"tern.ui.billing.seats": "{n, plural, one {# member} other {# members}}",
		"tern.ui.billing.startFree": "Start for free",
		"tern.ui.billing.startTrial": "Start free trial",
		"tern.ui.billing.status.canceling": "Ending",
		"tern.ui.billing.status.pastDue": "Payment failed",
		"tern.ui.billing.status.trialing": "Trial",
		"tern.ui.billing.title": "Plan and billing",
		"tern.ui.billing.trial": "{days}-day free trial, no charge until it ends.",
		"tern.ui.billing.trialEnds": "Your trial ends on {date}. Add a payment method before then to keep the plan.",
		"tern.ui.billing.unlimitedUse": "{used}, no limit",
		"tern.ui.billing.upgrade": "Upgrade",
		"tern.ui.billing.used": "{used} of {max}",
		"tern.ui.billing.yearly": "Yearly",
		"tern.ui.billing.yearlySave": "Yearly · save {percent}%",
		"tern.ui.breadcrumb.label": "Breadcrumb",
		"tern.ui.breadcrumb.more": "Show {n} more",
		"tern.ui.appBar.apps": "Apps",
		"tern.ui.appBar.account": "Account",
		"tern.ui.appBar.menu": "Open navigation",
		"tern.ui.appBar.search": "Search",
		"tern.ui.appBar.closeSearch": "Close search",
		"tern.ui.appBar.appearance": "Appearance",
		"tern.ui.appBar.light": "Light",
		"tern.ui.appBar.dark": "Dark",
		"tern.ui.appBar.system": "System",
		"tern.ui.appBar.language": "Language",
		"tern.ui.appBar.signOut": "Sign out",
		"tern.ui.calendar.nextMonth": "Next month",
		"tern.ui.calendar.previousMonth": "Previous month",
		"tern.ui.carousel.label": "Slides",
		"tern.ui.carousel.next": "Next slide",
		"tern.ui.carousel.previous": "Previous slide",
		"tern.ui.carousel.play": "Start slides",
		"tern.ui.carousel.stop": "Stop slides",
		"tern.ui.carousel.role": "carousel",
		"tern.ui.carousel.slideRole": "slide",
		"tern.ui.carousel.slide": "{n} of {total}",
		"tern.ui.chart.legend": "Legend",
		"tern.ui.chart.showData": "Show data",
		"tern.ui.chart.role": "chart",
		"tern.ui.chart.label": "{title}. Use the arrow keys to read values.",
		"tern.ui.chart.other": "Other",
		"tern.ui.chart.data": "{title} data",
		"tern.ui.chart.total": "total {value}",
		"tern.ui.chart.noData": "no data",
		"tern.ui.chat.actions": "Actions for {name}’s message",
		"tern.ui.chat.actionsMine": "Actions for your message",
		"tern.ui.chat.addReaction": "Add a reaction",
		"tern.ui.chat.addReactionMore": "Add reaction…",
		"tern.ui.chat.copy": "Copy text",
		"tern.ui.chat.delete": "Delete",
		"tern.ui.chat.remove": "Remove…",
		"tern.ui.chat.removeTitle": "Remove {name}’s message?",
		"tern.ui.chat.removeText": "Everyone in the conversation sees that it was removed.",
		"tern.ui.chat.removeReason": "Reason (optional)",
		"tern.ui.chat.removeConfirm": "Remove",
		"tern.ui.chat.pin": "Pin",
		"tern.ui.chat.unpin": "Unpin",
		"tern.ui.chat.deleted": "This message was deleted.",
		"tern.ui.chat.edit": "Edit",
		"tern.ui.chat.edited": "edited",
		"tern.ui.chat.failed": "Not sent",
		"tern.ui.chat.hint": "Enter sends, Shift+Enter starts a new line.",
		"tern.ui.chat.inReplyTo": "In reply to {name}",
		"tern.ui.chat.inReplyToMine": "In reply to your message",
		"tern.ui.chat.label": "Messages",
		"tern.ui.chat.latest": "Latest messages",
		"tern.ui.chat.loadingNewer": "Loading later messages…",
		"tern.ui.chat.loadingOlder": "Loading earlier messages…",
		"tern.ui.chat.message": "Message",
		"tern.ui.chat.moreActions": "More actions",
		"tern.ui.chat.newMessages": "{n, plural, one {# new message} other {# new messages}}",
		"tern.ui.chat.original": "an earlier message",
		"tern.ui.chat.placeholder": "Write a message…",
		"tern.ui.chat.reactWith": "React with {emoji}",
		"tern.ui.chat.reaction": "{key}, {n, plural, one {# reaction} other {# reactions}}",
		"tern.ui.chat.reactions": "Reactions",
		"tern.ui.chat.readBy": "Read by {names}",
		"tern.ui.chat.reply": "Reply",
		"tern.ui.chat.save": "Save",
		"tern.ui.chat.share": "Share",
		"tern.ui.chat.send": "Send",
		"tern.ui.chat.sending": "Sending…",
		"tern.ui.chat.showOriginal": "Show the message it answers",
		"tern.ui.chat.today": "Today",
		"tern.ui.chat.typingMany": "{a}, {b} and {n, plural, one {# other} other {# others}} are typing…",
		"tern.ui.chat.typingOne": "{name} is typing…",
		"tern.ui.chat.typingTwo": "{a} and {b} are typing…",
		"tern.ui.chat.yesterday": "Yesterday",
		"tern.ui.chat.you": "You",
		"tern.ui.checklist.dismiss": "Dismiss",
		"tern.ui.checklist.done": "done",
		"tern.ui.checklist.next": "next",
		"tern.ui.checklist.open": "not done",
		"tern.ui.checklist.progress": "{done} of {total} done",
		"tern.ui.checklist.title": "Get started",
		"tern.ui.code.copy": "Copy code",
		"tern.ui.code.label": "Code",
		"tern.ui.colorPicker.area": "Saturation and brightness",
		"tern.ui.colorPicker.areaValue": "Saturation {saturation}%, brightness {brightness}%",
		"tern.ui.colorPicker.hex": "Hex",
		"tern.ui.colorPicker.hue": "Hue",
		"tern.ui.colorPicker.label": "Color",
		"tern.ui.colorPicker.placeholder": "Pick a color",
		"tern.ui.colorPicker.swatches": "Swatches",
		"tern.ui.combobox.empty": "No results",
		"tern.ui.combobox.searching": "Searching…",
		"tern.ui.contextMenu.label": "Actions",
		"tern.ui.command.empty": "No results",
		"tern.ui.command.label": "Commands",
		"tern.ui.command.more": "{n, plural, one {# more match. Keep typing to narrow the list.} other {# more matches. Keep typing to narrow the list.}}",
		"tern.ui.command.placeholder": "Type a command or search…",
		"tern.ui.composer.attach": "Attach files",
		"tern.ui.composer.attachments": "Attachments",
		"tern.ui.composer.cancel": "Cancel",
		"tern.ui.composer.drop": "Drop files to attach them",
		"tern.ui.composer.editing": "Editing your message",
		"tern.ui.composer.hintNewline": "Enter starts a new line, Ctrl+Enter sends.",
		"tern.ui.composer.list": "Suggestions",
		"tern.ui.composer.replying": "Replying to {name}",
		"tern.ui.composer.save": "Save",
		"tern.ui.composer.searching": "Searching…",
		"tern.ui.composer.suggestions": "{n, plural, =0 {No suggestions} one {# suggestion, arrow keys to choose} other {# suggestions, arrow keys to choose}}",
		"tern.ui.consent.allow": "Allow",
		"tern.ui.consent.deny": "Deny",
		"tern.ui.consent.notYou": "Not you?",
		"tern.ui.consent.note": "You can take this back at any time in your account settings.",
		"tern.ui.consent.scopes": "It will be able to:",
		"tern.ui.consent.title": "{client} wants to access your account",
		"tern.ui.copy.done": "Copied",
		"tern.ui.copy.failed": "Couldn’t copy",
		"tern.ui.copy.label": "Copy",
		"tern.ui.cron.at": "At {times}",
		"tern.ui.cron.atMinute": "At minute {minutes}",
		"tern.ui.cron.betweenHours": "between {from} and {to}",
		"tern.ui.cron.error.every": "@every needs a duration of at least 1s, such as 30s or 5m.",
		"tern.ui.cron.error.fields": "A cron expression has 5 fields: minute, hour, day of month, month and day of week.",
		"tern.ui.cron.error.range": "{field}: “{range}” is not a valid range.",
		"tern.ui.cron.error.step": "{field}: “{step}” is not a valid step.",
		"tern.ui.cron.error.value": "{field}: “{value}” is not between {min} and {max}.",
		"tern.ui.cron.every": "Every {duration}",
		"tern.ui.cron.everyHours": "{n, plural, one {Every hour} other {Every # hours}}",
		"tern.ui.cron.everyHoursAtMinute": "{n, plural, one {Every hour} other {Every # hours}} at minute {minute}",
		"tern.ui.cron.everyMinutes": "{n, plural, one {Every minute} other {Every # minutes}}",
		"tern.ui.cron.everySeconds": "{n, plural, one {Every second} other {Every # seconds}}",
		"tern.ui.cron.field.day": "Day of month",
		"tern.ui.cron.field.hour": "Hour",
		"tern.ui.cron.field.minute": "Minute",
		"tern.ui.cron.field.month": "Month",
		"tern.ui.cron.field.weekday": "Day of week",
		"tern.ui.cron.hoursEvery": "{n, plural, one {every hour} other {every # hours}}",
		"tern.ui.cron.inMonths": "in {months}",
		"tern.ui.cron.never": "It never runs: no date matches.",
		"tern.ui.cron.next": "Next runs ({zone})",
		"tern.ui.cron.onDays": "on day {days} of the month",
		"tern.ui.cron.onDaysOr": "on day {days} of the month or on {weekdays}",
		"tern.ui.cron.onWeekdays": "on {weekdays}",
		"tern.ui.cron.pastHour": "past hour {hours}",
		"tern.ui.cron.preset.daily": "Every day at midnight",
		"tern.ui.cron.preset.every5": "Every 5 minutes",
		"tern.ui.cron.preset.hourly": "Every hour",
		"tern.ui.cron.preset.monday": "Every Monday at 09:00",
		"tern.ui.cron.preset.monthly": "On the first of every month",
		"tern.ui.cron.preset.weekdays": "Weekdays at 09:00",
		"tern.ui.cron.presets": "Presets",
		"tern.ui.cron.range": "{from} through {to}",
		"tern.ui.cron.step": "every {n}",
		"tern.ui.cron.stepFrom": "every {n} from {from}",
		"tern.ui.cron.stepRange": "every {n} from {from} through {to}",
		"tern.ui.dataTable.actions": "Actions",
		"tern.ui.dataTable.empty": "No rows match",
		"tern.ui.dataTable.search": "Search…",
		"tern.ui.dataTable.searchLabel": "Search {caption}",
		"tern.ui.dataTable.selectAll": "Select all rows on this page",
		"tern.ui.dataTable.selectRow": "Select row {row}",
		"tern.ui.dataTable.rows": "{n, plural, one {# row} other {# rows}}",
		"tern.ui.dataTable.range": "{from}–{to} of {rows}",
		"tern.ui.dataTable.selected": "{rows}, {n} selected",
		"tern.ui.dataTable.pages": "{caption} pages",
		"tern.ui.datePicker.label": "Choose a date",
		"tern.ui.datePicker.placeholder": "Pick a date",
		"tern.ui.datePicker.placeholderRange": "Pick dates",
		"tern.ui.dateRange.label": "Choose dates",
		"tern.ui.dateRange.lastDays": "Last {n} days",
		"tern.ui.dateRange.placeholder": "Pick dates",
		"tern.ui.dateRange.presets": "Ranges",
		"tern.ui.dateRange.today": "Today",
		"tern.ui.devices.current": "This device",
		"tern.ui.devices.description": "Where your account is signed in. Sign out any device you don’t recognize.",
		"tern.ui.devices.lastSeen": "Last active {when}",
		"tern.ui.devices.signOut": "Sign out",
		"tern.ui.devices.signOutOthers": "Sign out all other devices",
		"tern.ui.devices.title": "Signed-in devices",
		"tern.ui.dialog.close": "Close",
		"tern.ui.diff.added": "Added:",
		"tern.ui.diff.label": "Changes",
		"tern.ui.diff.none": "No changes.",
		"tern.ui.diff.removed": "Removed:",
		"tern.ui.diff.summary": "{added, plural, one {# line added} other {# lines added}}, {removed, plural, one {# line removed} other {# lines removed}}",
		"tern.ui.diff.unchanged": "{count, plural, one {Show # unchanged line} other {Show # unchanged lines}}",
		"tern.ui.donutChart.total": "total",
		"tern.ui.duration.d": "{n, plural, one {# day} other {# days}}",
		"tern.ui.duration.h": "{n, plural, one {# hour} other {# hours}}",
		"tern.ui.duration.m": "{n, plural, one {# minute} other {# minutes}}",
		"tern.ui.duration.ms": "{n, plural, one {# millisecond} other {# milliseconds}}",
		"tern.ui.duration.s": "{n, plural, one {# second} other {# seconds}}",
		"tern.ui.editor.all": "all",
		"tern.ui.editor.byWord": "by word",
		"tern.ui.editor.close": "close",
		"tern.ui.editor.completions": "Completions",
		"tern.ui.editor.controlCharacter": "Control character",
		"tern.ui.editor.currentMatch": "current match",
		"tern.ui.editor.diagnostics": "Problems",
		"tern.ui.editor.find": "Find",
		"tern.ui.editor.foldLine": "Fold line",
		"tern.ui.editor.folded": "Folded lines",
		"tern.ui.editor.foldedCode": "folded code",
		"tern.ui.editor.go": "go",
		"tern.ui.editor.goToLine": "Go to line",
		"tern.ui.editor.matchCase": "match case",
		"tern.ui.editor.next": "next",
		"tern.ui.editor.noDiagnostics": "No problems",
		"tern.ui.editor.onLine": "on line",
		"tern.ui.editor.previous": "previous",
		"tern.ui.editor.problem": "Line {line}: {message}",
		"tern.ui.editor.regexp": "regexp",
		"tern.ui.editor.replace": "Replace",
		"tern.ui.editor.replaceAll": "replace all",
		"tern.ui.editor.replaceOne": "replace",
		"tern.ui.editor.replacedMatch": "replaced match on line $",
		"tern.ui.editor.replacedMatches": "replaced $ matches",
		"tern.ui.editor.selectionDeleted": "Selection deleted",
		"tern.ui.editor.tabHint": "Tab indents. To leave the editor with the keyboard, press Escape, then Tab.",
		"tern.ui.editor.to": "to",
		"tern.ui.editor.unfold": "unfold",
		"tern.ui.editor.unfoldLine": "Unfold line",
		"tern.ui.editor.unfolded": "Unfolded lines",
		"tern.ui.emoji.activities": "Activities",
		"tern.ui.emoji.animals": "Animals & nature",
		"tern.ui.emoji.categories": "Emoji categories",
		"tern.ui.emoji.count": "{n, plural, =0 {No emoji found} one {# emoji} other {# emoji}}",
		"tern.ui.emoji.empty": "No emoji found",
		"tern.ui.emoji.failed": "The emoji couldn’t be loaded.",
		"tern.ui.emoji.flags": "Flags",
		"tern.ui.emoji.food": "Food & drink",
		"tern.ui.emoji.label": "Emoji",
		"tern.ui.emoji.loading": "Loading emoji…",
		"tern.ui.emoji.objects": "Objects",
		"tern.ui.emoji.open": "Add emoji",
		"tern.ui.emoji.people": "People & body",
		"tern.ui.emoji.recent": "Recently used",
		"tern.ui.emoji.results": "Search results",
		"tern.ui.emoji.search": "Search emoji",
		"tern.ui.emoji.skinTone": "Skin tone",
		"tern.ui.emoji.smileys": "Smileys & emotion",
		"tern.ui.emoji.symbols": "Symbols",
		"tern.ui.emoji.tone0": "Default skin tone",
		"tern.ui.emoji.tone1": "Light skin tone",
		"tern.ui.emoji.tone2": "Medium-light skin tone",
		"tern.ui.emoji.tone3": "Medium skin tone",
		"tern.ui.emoji.tone4": "Medium-dark skin tone",
		"tern.ui.emoji.tone5": "Dark skin tone",
		"tern.ui.emoji.travel": "Travel & places",
		"tern.ui.eventCalendar.allDay": "All day",
		"tern.ui.eventCalendar.day": "Day",
		"tern.ui.eventCalendar.month": "Month",
		"tern.ui.eventCalendar.more": "+{n} more",
		"tern.ui.eventCalendar.next.day": "Next day",
		"tern.ui.eventCalendar.next.month": "Next month",
		"tern.ui.eventCalendar.next.week": "Next week",
		"tern.ui.eventCalendar.previous.day": "Previous day",
		"tern.ui.eventCalendar.previous.month": "Previous month",
		"tern.ui.eventCalendar.previous.week": "Previous week",
		"tern.ui.eventCalendar.today": "Today",
		"tern.ui.eventCalendar.view": "View",
		"tern.ui.eventCalendar.week": "Week",
		"tern.ui.filterBar.add": "Add filter",
		"tern.ui.filterBar.changed": "{label}: {values}",
		"tern.ui.filterBar.clear": "Clear all",
		"tern.ui.filterBar.cleared": "Filters cleared",
		"tern.ui.filterBar.label": "Filters",
		"tern.ui.filterBar.list": "Active filters",
		"tern.ui.filterBar.more": "{values} and {n} more",
		"tern.ui.filterBar.remove": "Remove filter {label}",
		"tern.ui.filterBar.removed": "Removed filter {label}",
		"tern.ui.filterBar.search": "Search",
		"tern.ui.forgotPassword.back": "Back to sign in",
		"tern.ui.forgotPassword.description": "Enter your account’s email address and we’ll send you a link to choose a new password.",
		"tern.ui.forgotPassword.email": "Email",
		"tern.ui.forgotPassword.sent": "If an account uses that address, a link to reset its password is on its way. Check your inbox.",
		"tern.ui.forgotPassword.submit": "Send link",
		"tern.ui.forgotPassword.title": "Reset your password",
		"tern.ui.form.summary": "{n, plural, one {# field needs attention.} other {# fields need attention.}}",
		"tern.ui.heatmap.cell": "{value} on {date}",
		"tern.ui.heatmap.count": "{n, plural, one {# event} other {# events}}",
		"tern.ui.heatmap.date": "Date",
		"tern.ui.heatmap.less": "Less",
		"tern.ui.heatmap.more": "More",
		"tern.ui.heatmap.value": "Value",
		"tern.ui.hovercard.label": "Details",
		"tern.ui.inbox.emptyDescription": "New notifications show up here.",
		"tern.ui.inbox.emptyTitle": "You're all caught up",
		"tern.ui.inbox.markAll": "Mark all as read",
		"tern.ui.inbox.markRead": "Mark as read: {title}",
		"tern.ui.inbox.title": "Notifications",
		"tern.ui.inbox.triggerUnread": "{title}, {n} unread",
		"tern.ui.inbox.unread": "{n} unread",
		"tern.ui.inbox.unreadItem": "Unread",
		"tern.ui.json.collapseAll": "Collapse all",
		"tern.ui.json.copy": "Copy JSON",
		"tern.ui.json.copyPath": "Copy path",
		"tern.ui.json.copyValue": "Copy value",
		"tern.ui.json.expandAll": "Expand all",
		"tern.ui.json.items": "{n, plural, one {# item} other {# items}}",
		"tern.ui.json.keys": "{n, plural, one {# key} other {# keys}}",
		"tern.ui.json.more": "Show {n} more",
		"tern.ui.kanban.actions": "Actions for {card}",
		"tern.ui.kanban.cancelled": "Move of {card} cancelled.",
		"tern.ui.kanban.dropped": "Dropped {card}. {position}.",
		"tern.ui.kanban.empty": "No cards",
		"tern.ui.kanban.grab": "Move {card}",
		"tern.ui.kanban.help": "Press Space to pick up the card, arrow keys to move it, and Space again to drop it.",
		"tern.ui.kanban.label": "Board",
		"tern.ui.kanban.moveDown": "Move down",
		"tern.ui.kanban.moveTo": "Move to {column}",
		"tern.ui.kanban.moveUp": "Move up",
		"tern.ui.kanban.overLimit": "over its limit",
		"tern.ui.kanban.picked": "Picked up {card}. {position}. Arrow keys move it, Space drops it, Escape cancels.",
		"tern.ui.kanban.position": "{column}, position {n} of {count}",
		"tern.ui.keyValueItem.copy": "Copy {label}",
		"tern.ui.keyvalue.add": "Add another",
		"tern.ui.keyvalue.badKey": "Use letters, digits and underscores, not starting with a digit.",
		"tern.ui.keyvalue.duplicate": "This key is already used.",
		"tern.ui.keyvalue.key": "Key",
		"tern.ui.keyvalue.keyN": "Key {n}",
		"tern.ui.keyvalue.pasted": "{count, plural, one {Added # variable} other {Added # variables}}",
		"tern.ui.keyvalue.remove": "Remove row {n}",
		"tern.ui.keyvalue.removed": "Removed {key}",
		"tern.ui.keyvalue.show": "Show value {n}",
		"tern.ui.keyvalue.tip": "Paste a .env file into a key to add all of it.",
		"tern.ui.keyvalue.value": "Value",
		"tern.ui.keyvalue.valueN": "Value of {key}",
		"tern.ui.linked.connect": "Connect",
		"tern.ui.linked.description": "Sign in with these as well as your password or passkeys.",
		"tern.ui.linked.disconnect": "Disconnect",
		"tern.ui.linked.since": "connected {when}",
		"tern.ui.linked.title": "Connected accounts",
		"tern.ui.log.copy": "Copy log",
		"tern.ui.log.empty": "No output yet.",
		"tern.ui.log.follow": "Follow",
		"tern.ui.log.latest": "Jump to latest",
		"tern.ui.log.matches": "{count, plural, one {# match} other {# matches}}",
		"tern.ui.log.nomatch": "No lines match.",
		"tern.ui.log.search": "Search the log",
		"tern.ui.multiCombobox.chosen": "Chosen",
		"tern.ui.multiCombobox.max": "{max, plural, one {You can choose only one.} other {You can choose up to #.}}",
		"tern.ui.navigationMenu.label": "Main",
		"tern.ui.number.decrease": "Decrease",
		"tern.ui.number.increase": "Increase",
		"tern.ui.pagination.label": "Pagination",
		"tern.ui.pagination.next": "Next ›",
		"tern.ui.pagination.nextLabel": "Next page",
		"tern.ui.pagination.previous": "‹ Previous",
		"tern.ui.pagination.previousLabel": "Previous page",
		"tern.ui.passkeys.add": "Add a passkey",
		"tern.ui.passkeys.added": "Added {when}",
		"tern.ui.passkeys.description": "Sign in with your fingerprint, face or screen lock instead of a password.",
		"tern.ui.passkeys.empty": "No passkeys yet.",
		"tern.ui.passkeys.failed": "The passkey wasn’t added. Try again.",
		"tern.ui.passkeys.lastUsed": "last used {when}",
		"tern.ui.passkeys.never": "never used",
		"tern.ui.passkeys.remove": "Remove",
		"tern.ui.passkeys.title": "Passkeys",
		"tern.ui.passkeys.unsupported": "This browser can’t use passkeys.",
		"tern.ui.password.show": "Show password",
		"tern.ui.person.available": "Available",
		"tern.ui.person.away": "Away",
		"tern.ui.person.busy": "Busy",
		"tern.ui.person.contact": "Contact",
		"tern.ui.person.doNotDisturb": "Do not disturb",
		"tern.ui.person.email": "Email",
		"tern.ui.person.loading": "Loading profile…",
		"tern.ui.person.manager": "Reports to",
		"tern.ui.person.mobile": "Mobile",
		"tern.ui.person.office": "Office",
		"tern.ui.person.offline": "Offline",
		"tern.ui.person.phone": "Phone",
		"tern.ui.pullToRefresh.button": "Refresh",
		"tern.ui.pullToRefresh.done": "Updated",
		"tern.ui.pullToRefresh.failed": "Couldn't refresh",
		"tern.ui.pullToRefresh.label": "Content",
		"tern.ui.pullToRefresh.pull": "Pull to refresh",
		"tern.ui.pullToRefresh.refreshing": "Refreshing…",
		"tern.ui.pullToRefresh.release": "Release to refresh",
		"tern.ui.qr.busy": "The camera couldn’t start. Close other apps that use it, or paste the link.",
		"tern.ui.qr.camera": "Camera",
		"tern.ui.qr.cancel": "Cancel",
		"tern.ui.qr.denied": "Camera access is off. Allow it in the settings, or paste the link.",
		"tern.ui.qr.failed": "Scanning didn’t work. Paste the link instead.",
		"tern.ui.qr.noCamera": "This device has no camera. Paste the link instead.",
		"tern.ui.qr.notFound": "No QR code found in that picture.",
		"tern.ui.qr.paste": "Or paste the link",
		"tern.ui.qr.pick": "Choose a picture",
		"tern.ui.qr.prompt": "Point the camera at a QR code.",
		"tern.ui.qr.scan": "Scan QR code",
		"tern.ui.qr.stop": "Stop scanning",
		"tern.ui.qr.tooLong": "This text is too long for a QR code.",
		"tern.ui.qr.unsupported": "QR codes can’t be scanned here. Paste the link instead.",
		"tern.ui.qr.use": "Continue",
		"tern.ui.rating.label": "Rating",
		"tern.ui.rating.rated": "Rated {n} out of {max}",
		"tern.ui.rating.stars": "{n, plural, one {# star} other {# stars}}",
		"tern.ui.relativeTime.now": "just now",
		"tern.ui.resetPassword.again": "Ask for a new link",
		"tern.ui.resetPassword.confirm": "Confirm new password",
		"tern.ui.resetPassword.invalid": "This link is invalid or has expired.",
		"tern.ui.resetPassword.password": "New password",
		"tern.ui.resetPassword.submit": "Save password",
		"tern.ui.resetPassword.title": "Choose a new password",
		"tern.ui.resizable.label": "Resize",
		"tern.ui.search.all": "All results for “{query}”",
		"tern.ui.search.empty": "Nothing matches “{query}”.",
		"tern.ui.search.failed": "Searching didn’t work. Try again.",
		"tern.ui.search.label": "Search",
		"tern.ui.search.placeholder": "Search…",
		"tern.ui.search.results": "{n, plural, one {# result} other {# results}}",
		"tern.ui.search.searching": "Searching…",
		"tern.ui.selectMenu.placeholder": "Choose…",
		"tern.ui.sidebar.label": "Main",
		"tern.ui.sidebar.collapse": "Collapse sidebar",
		"tern.ui.sidebar.expand": "Expand sidebar",
		"tern.ui.sidebar.open": "Open navigation",
		"tern.ui.sidebar.signOut": "Sign out",
		"tern.ui.sidebar.title": "Navigation",
		"tern.ui.header.label": "Main",
		"tern.ui.stat.up": "Up",
		"tern.ui.stat.down": "Down",
		"tern.ui.stat.unchanged": "No change",
		"tern.ui.stat.period": "vs the previous period",
		"tern.ui.stat.trend": "{label}, trend over the last {n} periods",
		"tern.ui.signIn.cancelled": "You cancelled the sign-in. Try again when you’re ready.",
		"tern.ui.signIn.continueWith": "Continue with {provider}",
		"tern.ui.signIn.email": "Email",
		"tern.ui.signIn.failed": "Signing in didn’t work. Try again, or choose another way.",
		"tern.ui.signIn.forgot": "Forgot your password?",
		"tern.ui.signIn.new": "New here?",
		"tern.ui.signIn.noEmail": "The provider didn’t share your email address, which an account needs. Allow it there, or sign up with email.",
		"tern.ui.signIn.or": "or",
		"tern.ui.signIn.passkey": "Sign in with a passkey",
		"tern.ui.signIn.passkeyFailed": "That passkey didn’t work. Try again, or sign in another way.",
		"tern.ui.signIn.password": "Password",
		"tern.ui.signIn.remember": "Keep me signed in",
		"tern.ui.signIn.signUp": "Create an account",
		"tern.ui.signIn.submit": "Sign in",
		"tern.ui.signIn.taken": "That account is already connected to another user.",
		"tern.ui.signIn.title": "Sign in",
		"tern.ui.signIn.unverified": "An account with this email address exists. Sign in to it another way, then connect this provider from your account.",
		"tern.ui.signUp.agree": "I agree to the",
		"tern.ui.signUp.confirm": "Confirm password",
		"tern.ui.signUp.email": "Email",
		"tern.ui.signUp.haveAccount": "Already have an account?",
		"tern.ui.signUp.minPassword": "At least {n} characters.",
		"tern.ui.signUp.name": "Name",
		"tern.ui.signUp.password": "Password",
		"tern.ui.signUp.signIn": "Sign in",
		"tern.ui.signUp.submit": "Create account",
		"tern.ui.signUp.terms": "terms",
		"tern.ui.signUp.title": "Create an account",
		"tern.ui.snippet.copy": "Copy command",
		"tern.ui.snippet.label": "Command",
		"tern.ui.snippet.variants": "Variants",
		"tern.ui.sortable.cancelled": "Move of {item} cancelled. Back at position {n} of {count}.",
		"tern.ui.sortable.dropped": "Dropped {item} at position {n} of {count}.",
		"tern.ui.sortable.handle": "Move {item}, position {n} of {count}",
		"tern.ui.sortable.help": "Press Space to pick up the item, arrow keys to move it, Space again to drop it, and Escape to cancel.",
		"tern.ui.sortable.moveBottom": "Move to bottom",
		"tern.ui.sortable.moveDown": "Move down",
		"tern.ui.sortable.moveTop": "Move to top",
		"tern.ui.sortable.moveUp": "Move up",
		"tern.ui.sortable.moved": "{item}, position {n} of {count}.",
		"tern.ui.sortable.picked": "Picked up {item}, position {n} of {count}. Arrow keys move it, Space drops it, Escape cancels.",
		"tern.ui.spinner.label": "Loading",
		"tern.ui.stepper.back": "Back",
		"tern.ui.stepper.compact": "Step {n} of {total}: {title}",
		"tern.ui.stepper.current": "current",
		"tern.ui.stepper.done": "done",
		"tern.ui.stepper.error": "needs attention",
		"tern.ui.stepper.finish": "Finish",
		"tern.ui.stepper.label": "Steps",
		"tern.ui.stepper.next": "Next",
		"tern.ui.stepper.step": "step {n} of {total}",
		"tern.ui.stepper.upcoming": "upcoming",
		"tern.ui.swipeRow.actions": "Actions",
		"tern.ui.swipeRow.actionsFor": "Actions for {label}",
		"tern.ui.table.empty": "Nothing to show",
		"tern.ui.tags.added": "Added {value}",
		"tern.ui.tags.list": "Values",
		"tern.ui.tags.remove": "Remove {value}",
		"tern.ui.tags.removed": "Removed {value}",
		"tern.ui.team.accept.description": "{inviter} invited you to join {team} as {role}.",
		"tern.ui.team.accept.invalid": "It has expired, was cancelled, or was already accepted. Ask for a new one.",
		"tern.ui.team.accept.invalidTitle": "This invitation doesn’t work",
		"tern.ui.team.accept.signIn": "I already have an account",
		"tern.ui.team.accept.signOut": "Sign out",
		"tern.ui.team.accept.signUp": "Create an account",
		"tern.ui.team.accept.signedOut": "Sign in or create an account with {email} to accept it.",
		"tern.ui.team.accept.submit": "Join {team}",
		"tern.ui.team.accept.title": "Join {team}",
		"tern.ui.team.accept.wrongAccount": "This invitation is for {email}, and you’re signed in as {current}. Sign out, then sign in with {email}.",
		"tern.ui.team.invite.cancel": "Cancel",
		"tern.ui.team.invite.cancelFor": "Cancel the invitation for {email}",
		"tern.ui.team.invite.description": "They get an email with a link that works for a week.",
		"tern.ui.team.invite.email": "Email address",
		"tern.ui.team.invite.expires": "expires {when}",
		"tern.ui.team.invite.pending": "Pending invitations",
		"tern.ui.team.invite.role": "Role",
		"tern.ui.team.invite.send": "Send invitation",
		"tern.ui.team.invite.sent": "Invitation sent to {email}.",
		"tern.ui.team.invite.title": "Invite people",
		"tern.ui.team.joined": "Joined {when}",
		"tern.ui.team.leave": "Leave team",
		"tern.ui.team.members.description": "Everyone in this team, and what they can do.",
		"tern.ui.team.members.title": "Members",
		"tern.ui.team.new.cancel": "Not now",
		"tern.ui.team.new.description": "A team shares its data. You can invite people next.",
		"tern.ui.team.new.name": "Team name",
		"tern.ui.team.new.submit": "Create team",
		"tern.ui.team.new.title": "Create a team",
		"tern.ui.team.remove": "Remove",
		"tern.ui.team.removeName": "Remove {name}",
		"tern.ui.team.role.admin": "Admin",
		"tern.ui.team.role.member": "Member",
		"tern.ui.team.role.owner": "Owner",
		"tern.ui.team.roleOf": "Role of {name}",
		"tern.ui.team.save": "Save",
		"tern.ui.team.settings.delete": "Delete this team",
		"tern.ui.team.settings.deleteButton": "Delete team",
		"tern.ui.team.settings.deleteConfirm": "Delete {team}?",
		"tern.ui.team.settings.deleteHelp": "Its data and members’ access are removed for good.",
		"tern.ui.team.settings.deleteWarning": "Everything in this team is deleted, and its members lose access. This can’t be undone.",
		"tern.ui.team.settings.name": "Team name",
		"tern.ui.team.settings.rename": "Save name",
		"tern.ui.team.settings.title": "Team",
		"tern.ui.team.settings.typeName": "Type {team} to confirm",
		"tern.ui.team.switcher.heading": "Teams",
		"tern.ui.team.switcher.new": "New team",
		"tern.ui.team.switcher.none": "No team",
		"tern.ui.team.you": "You",
		"tern.ui.terminal.command": "Command",
		"tern.ui.terminal.label": "Terminal output",
		"tern.ui.terminal.more": "{n, plural, one {and # more line} other {and # more lines}}",
		"tern.ui.terminal.running": "Running…",
		"tern.ui.timePicker.hours": "Hours",
		"tern.ui.timePicker.label": "Time",
		"tern.ui.timePicker.minutes": "Minutes",
		"tern.ui.timePicker.period": "AM or PM",
		"tern.ui.timePicker.placeholder": "Pick a time",
		"tern.ui.timeline.current": "in progress",
		"tern.ui.timeline.done": "done",
		"tern.ui.timeline.error": "failed",
		"tern.ui.timeline.pending": "pending",
		"tern.ui.timeline.skipped": "skipped",
		"tern.ui.toaster.dismiss": "Dismiss",
		"tern.ui.toaster.label": "Notifications",
		"tern.ui.trace.attributes": "Attributes",
		"tern.ui.trace.duration": "Duration",
		"tern.ui.trace.empty": "No spans.",
		"tern.ui.trace.error": "error",
		"tern.ui.trace.label": "Trace",
		"tern.ui.trace.noAttributes": "No attributes.",
		"tern.ui.trace.ok": "OK",
		"tern.ui.trace.pick": "Choose a span to see its attributes.",
		"tern.ui.trace.service": "Service",
		"tern.ui.trace.span": "{name}, {duration}, starts at {start}",
		"tern.ui.trace.start": "Starts at",
		"tern.ui.trace.status": "Status",
		"tern.ui.twoStep.cantScan": "Can’t scan it?",
		"tern.ui.twoStep.codeDescription": "Open your authenticator app and enter the code it shows for this account.",
		"tern.ui.twoStep.codeLabel": "Code from the app",
		"tern.ui.twoStep.codeTitle": "Enter your code",
		"tern.ui.twoStep.codesHelp": "Each signs in once if you lose your phone. They won’t be shown again.",
		"tern.ui.twoStep.codesLeft": "{n, plural, one {# recovery code left} other {# recovery codes left}}",
		"tern.ui.twoStep.codesTitle": "Save your recovery codes",
		"tern.ui.twoStep.copied": "Copied",
		"tern.ui.twoStep.copy": "Copy codes",
		"tern.ui.twoStep.description": "After your password, sign in with a code from an authenticator app on your phone.",
		"tern.ui.twoStep.newCodes": "New recovery codes",
		"tern.ui.twoStep.offLabel": "A code from the app, or a recovery code",
		"tern.ui.twoStep.on": "On",
		"tern.ui.twoStep.openApp": "Open in an authenticator app on this device",
		"tern.ui.twoStep.qrAlt": "QR code to add this account to an authenticator app",
		"tern.ui.twoStep.recoveryDescription": "Enter one of the recovery codes you saved. Each works once.",
		"tern.ui.twoStep.recoveryLabel": "Recovery code",
		"tern.ui.twoStep.scan": "Scan this QR code with your authenticator app.",
		"tern.ui.twoStep.setUp": "Set up two-step sign-in",
		"tern.ui.twoStep.title": "Two-step sign-in",
		"tern.ui.twoStep.turnOff": "Turn off",
		"tern.ui.twoStep.turnOn": "Turn on",
		"tern.ui.twoStep.useApp": "Use the authenticator app",
		"tern.ui.twoStep.useRecovery": "Use a recovery code",
		"tern.ui.twoStep.verify": "Continue",
		"tern.ui.upload.chosen": "{count, plural, =0 {No files chosen} one {# file chosen} other {# files chosen}}",
		"tern.ui.upload.list": "Chosen files",
		"tern.ui.upload.prompt": "Drop a file here or click to choose one",
		"tern.ui.upload.promptMany": "Drop files here or click to choose them",
		"tern.ui.upload.remove": "Remove {name}",
		"tern.ui.upload.removed": "Removed {name}",
		"tern.ui.upload.tooLarge": "{name} is larger than {size}.",
		"tern.ui.upload.tooMany": "{count, plural, one {Choose at most # file.} other {Choose at most # files.}}",
		"tern.ui.upload.wrongType": "{name} isn’t a type this takes.",
		"tern.ui.usageMeter.breakdown": "{label} breakdown",
		"tern.ui.usageMeter.full": "Limit reached",
		"tern.ui.usageMeter.near": "Near limit",
		"tern.ui.usageMeter.of": "{value} of {max}",
		"tern.ui.usageMeter.over": "Over limit",
		"tern.validate.after": "{field} must be on or after {date}.",
		"tern.validate.before": "{field} must be on or before {date}.",
		"tern.validate.checked": "{field} must be checked.",
		"tern.validate.date": "{field} must be a date.",
		"tern.validate.datetime": "{field} must be a date and time.",
		"tern.validate.email": "{field} must be an email address.",
		"tern.validate.exactly": "{field} must be exactly {count}.",
		"tern.validate.int": "{field} must be a whole number.",
		"tern.validate.items": "Choose exactly {count} for {fieldLower}.",
		"tern.validate.length": "{field} must be exactly {count} {n, plural, one {character} other {characters}}.",
		"tern.validate.max": "{field} must be at most {count}.",
		"tern.validate.maxItems": "Choose at most {count} for {fieldLower}.",
		"tern.validate.maxLength": "{field} must be at most {count} {n, plural, one {character} other {characters}}.",
		"tern.validate.min": "{field} must be at least {count}.",
		"tern.validate.minItems": "Choose at least {count} for {fieldLower}.",
		"tern.validate.minLength": "{field} must be at least {count} {n, plural, one {character} other {characters}}.",
		"tern.validate.number": "{field} must be a number.",
		"tern.validate.oneof": "{field} must be one of {options}.",
		"tern.validate.or": "or",
		"tern.validate.pattern": "{field} isn't in the expected format.",
		"tern.validate.required": "{field} is required.",
		"tern.validate.same": "{field} must match {otherLower}.",
		"tern.validate.url": "{field} must be a web address starting with http:// or https://.",
		"tern.ui.chat.delivered": "Delivered",
		"tern.ui.chat.read": "Read",
		"tern.ui.composer.attachMenu": "Attach",
		"tern.ui.composer.attachFile": "Photo or file…"
	};
}));
// ../../packages/tern/dist/runtime/format.js
/** Formats one message in the given locale. */
function format(locale, message, params = {}) {
	let nodes = cache.get(message);
	if (nodes === void 0) {
		try {
			nodes = parse$1(message);
		} catch {
			nodes = null;
		}
		cache.set(message, nodes);
	}
	if (!nodes) return message;
	return render(nodes, locale, params, void 0);
}
function render(nodes, locale, params, hash) {
	let out = "";
	for (const n of nodes) switch (n.type) {
		case "text":
			out += n.text;
			break;
		case "hash":
			out += hash === void 0 ? "#" : formatNumber(hash);
			break;
		case "arg":
			out += n.name in params ? String(params[n.name]) : `{${n.name}}`;
			break;
		case "plural": {
			const num = Number(params[n.name] ?? 0) || 0;
			const body = n.options[`=${formatNumber(num)}`] ?? n.options[pluralCategory(locale, num)] ?? n.options.other;
			out += render(body, locale, params, num);
			break;
		}
		case "select": {
			const body = n.options[String(params[n.name])] ?? n.options.other;
			out += render(body, locale, params, hash);
		}
	}
	return out;
}
function formatNumber(n) {
	return String(n);
}
function parse$1(message) {
	const p = {
		s: [...message],
		i: 0
	};
	const nodes = parseNodes(p, false, false);
	if (p.i < p.s.length) throw new Error(`unexpected '}' at ${p.i}`);
	return nodes;
}
function parseNodes(p, inBranch, plural) {
	const out = [];
	let text = "";
	const flush = () => {
		if (text) out.push({
			type: "text",
			text
		});
		text = "";
	};
	while (p.i < p.s.length) {
		const c = p.s[p.i];
		if (c === "'") {
			const next = p.s[p.i + 1];
			if (next === "'") {
				text += "'";
				p.i += 2;
				continue;
			}
			if (next !== void 0 && "{}#".includes(next)) {
				let end = p.i + 1;
				while (end < p.s.length && p.s[end] !== "'") end++;
				text += p.s.slice(p.i + 1, end).join("");
				p.i = end + 1;
				continue;
			}
			text += c;
			p.i++;
		} else if (c === "{") {
			flush();
			out.push(parseArgument(p));
		} else if (c === "}") {
			if (!inBranch) throw new Error(`unexpected '}' at ${p.i}`);
			flush();
			return out;
		} else if (c === "#" && plural) {
			flush();
			out.push({ type: "hash" });
			p.i++;
		} else {
			text += c;
			p.i++;
		}
	}
	if (inBranch) throw new Error("unclosed '{'");
	flush();
	return out;
}
function until(p, stops) {
	const start = p.i;
	while (p.i < p.s.length && !stops.includes(p.s[p.i])) p.i++;
	return p.s.slice(start, p.i).join("");
}
function parseArgument(p) {
	p.i++;
	const name = until(p, ",}").trim();
	if (!name) throw new Error(`empty argument at ${p.i}`);
	if (p.i >= p.s.length) throw new Error("unclosed '{'");
	if (p.s[p.i] === "}") {
		p.i++;
		return {
			type: "arg",
			name
		};
	}
	p.i++;
	const kind = until(p, ",}").trim();
	if (kind !== "plural" && kind !== "select") throw new Error(`unknown argument type "${kind}"`);
	if (p.s[p.i] !== ",") throw new Error(`${kind} argument "${name}" needs options`);
	p.i++;
	const options = {};
	for (;;) {
		while (p.i < p.s.length && " \n	".includes(p.s[p.i])) p.i++;
		if (p.i >= p.s.length) throw new Error("unclosed '{'");
		if (p.s[p.i] === "}") {
			p.i++;
			break;
		}
		const key = until(p, "{").trim();
		if (!key || p.i >= p.s.length) throw new Error(`expected an option in "${name}"`);
		p.i++;
		options[key] = parseNodes(p, true, kind === "plural");
		p.i++;
	}
	if (!options.other) throw new Error(`${kind} argument "${name}" needs an 'other' option`);
	return {
		type: kind,
		name,
		options
	};
}
/** The CLDR cardinal plural category of n in locale (see the Go version). */
function pluralCategory(locale, n) {
	const lang = locale.toLowerCase().split(/[-_]/)[0];
	const i = Math.abs(Math.trunc(n));
	const isInt = n === Math.trunc(n);
	const mod10 = i % 10;
	const mod100 = i % 100;
	switch (lang) {
		case "ja":
		case "zh":
		case "ko":
		case "vi":
		case "th":
		case "id":
		case "ms":
		case "lo":
		case "my":
		case "km": return "other";
		case "fr":
		case "pt":
		case "hy":
		case "ff":
		case "kab":
			if (i === 0 || i === 1) return "one";
			break;
		case "ru":
		case "uk":
		case "be":
		case "sr":
		case "hr":
		case "bs":
			if (!isInt) return "other";
			if (mod10 === 1 && mod100 !== 11) return "one";
			if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "few";
			if (lang === "ru" || lang === "uk" || lang === "be") return "many";
			break;
		case "pl":
			if (!isInt) return "other";
			if (i === 1) return "one";
			if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "few";
			return "many";
		case "cs":
		case "sk":
			if (!isInt) return "many";
			if (i === 1) return "one";
			if (i >= 2 && i <= 4) return "few";
			break;
		case "ro":
			if (i === 1 && isInt) return "one";
			if (!isInt || i === 0 || mod100 >= 2 && mod100 <= 19) return "few";
			break;
		case "lt":
			if (mod10 === 1 && (mod100 < 11 || mod100 > 19)) return "one";
			if (mod10 >= 2 && (mod100 < 11 || mod100 > 19)) return "few";
			break;
		case "lv":
			if (mod10 === 0 || mod100 >= 11 && mod100 <= 19) return "zero";
			if (mod10 === 1 && mod100 !== 11) return "one";
			break;
		case "ar":
			if (n === 0) return "zero";
			if (n === 1) return "one";
			if (n === 2) return "two";
			if (mod100 >= 3 && mod100 <= 10) return "few";
			if (mod100 >= 11 && mod100 <= 99) return "many";
			break;
		case "he":
		case "iw":
			if (i === 1 && isInt) return "one";
			if (i === 2 && isInt) return "two";
			break;
		case "ga":
			if (n === 1) return "one";
			if (n === 2) return "two";
			if (n >= 3 && n <= 6) return "few";
			if (n >= 7 && n <= 10) return "many";
			break;
		case "cy":
			if (n === 0) return "zero";
			if (n === 1) return "one";
			if (n === 2) return "two";
			if (n === 3) return "few";
			if (n === 6) return "many";
			break;
		default: if (n === 1 && isInt) return "one";
	}
	return "other";
}
var cache;
var init_format = __esmMin((() => {
	cache = /* @__PURE__ */ new Map();
}));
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
	loaded.clear();
	if (c?.messages) for (const [l, m] of Object.entries(c.messages)) loaded.set(l, {
		...c.builtinMessages?.[l],
		...flatten(m)
	});
}
async function messagesFor(locale) {
	const hit = loaded.get(locale);
	if (hit) return hit;
	const loader = config?.load?.[locale];
	if (!loader) return {};
	const builtin = config?.builtin?.[locale];
	const [own, tern] = await Promise.all([loader(), builtin?.()]);
	const flat = {
		...tern?.default,
		...flatten(own.default)
	};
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
	return pickLocale(languages);
}
/** The first of languages the app has (by tag, then by language), else the default. */
function pickLocale(languages) {
	if (!config) return void 0;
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
/**
* Translates one of Tern's own texts, such as Tern UI's labels and the
* validation messages, into the current locale, as the server's TB does:
* the app's message for key in src/locales, else Tern's own text in the
* locale's language (English is always there, German loads with the
* locale), else the app's message in the default locale, else Tern's text
* in that, else Tern's English. Their keys start with "tern.".
*/
function tb(key, params) {
	const english = (state.locale || "en").toLowerCase().split(/[-_]/)[0] === "en";
	const message = state.messages[key] ?? (english ? builtin$1[key] : void 0) ?? state.fallback[key] ?? builtin$1[key] ?? key;
	return format(state.locale || config?.defaultLocale || "en", message, params);
}
/** @internal */
function setNativeLocale(fn) {
	nativeLocale = fn;
}
var I18nState, state, config, loaded, i18n, nativeLocale;
var init_i18n_svelte = __esmMin((() => {
	init_each();
	init_builtin();
	init_format();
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
	/** The current locale and the ones the app supports. */
	i18n = {
		/** The current locale, such as "de", or "" if the app has no src/locales. */
		get locale() {
			return state.locale;
		},
		/** Every locale in src/locales. */
		get locales() {
			return config?.locales ?? Object.keys(config?.messages ?? {});
		},
		/** The locale used for missing messages. */
		get defaultLocale() {
			return config?.defaultLocale ?? "";
		}
	};
}));
// ../../packages/tern/dist/native/texts.js
var nativeTexts;
var init_texts = __esmMin((() => {
	nativeTexts = {
		"de": {
			"tern.native.file.button": "Datei auswählen",
			"tern.native.file.count": "{count} Dateien",
			"tern.native.file.library": "Fotomediathek",
			"tern.native.file.camera": "Foto aufnehmen",
			"tern.native.file.cameraVideo": "Foto oder Video aufnehmen",
			"tern.native.file.files": "Datei auswählen",
			"tern.native.file.cancel": "Abbrechen"
		},
		"en": {
			"tern.native.file.button": "Choose File",
			"tern.native.file.count": "{count} files",
			"tern.native.file.library": "Photo Library",
			"tern.native.file.camera": "Take Photo",
			"tern.native.file.cameraVideo": "Take Photo or Video",
			"tern.native.file.files": "Choose File",
			"tern.native.file.cancel": "Cancel"
		}
	};
}));
// ../../packages/tern/dist/native/requests.js
/** The id the next request gets (ask's, watch's, request's). Experimental. */
function nextRequestId() {
	return nextRequest$1;
}
/** Asks the host for something (a device patch) and returns its answer. Experimental. */
function ask(api, args = {}) {
	return new Promise((answer) => {
		const id = nextRequest$1++;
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
		const id = nextRequest$1++;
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
function watch$1(api, args, answer) {
	const id = nextRequest$1++;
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
var requests, nextRequest$1;
var init_requests = __esmMin((() => {
	init_renderer();
	requests = /* @__PURE__ */ new Map();
	nextRequest$1 = 1;
}));
// ../../packages/tern/dist/native/webapis.js
function domError$3(name, message) {
	return new g$5.DOMException(message, name);
}
function failure$1(a) {
	return domError$3(a.error ?? "UnknownError", a.message ?? a.error ?? "failed");
}
function fireWindow(type, extra = {}) {
	const e = {
		type,
		target: g$5,
		currentTarget: g$5,
		defaultPrevented: false,
		preventDefault() {},
		stopPropagation() {},
		...extra
	};
	const on = g$5["on" + type];
	if (typeof on === "function") on(e);
	for (const f of [...windowListeners.get(type) ?? []]) f(e);
}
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
		if (d?.files !== void 0 && !shareableFiles(d.files)) throw domError$3("NotAllowedError", "These files can't be shared");
		throw new TypeError("navigator.share: give a title, text, url or files");
	}
	if (sharing) throw domError$3("InvalidStateError", "A share is already in progress");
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
/** source under another name, without reading a picked file into memory. */
function onDisk(source, name, type) {
	if (!source._data && source._path) return pickedFile({
		path: source._path,
		name,
		type,
		size: source.size
	});
	return new File([source], name, { type });
}
/** A URL's last path segment, decoded: a file's name. */
function urlName(u) {
	try {
		const seg = new URL(u).pathname.split("/").filter(Boolean).pop() ?? "";
		return decodeURIComponent(seg);
	} catch {
		return "";
	}
}
/**
* Shows a file in the system's preview, from which the user can share or
* save it (see @ternkit/tern/device's openFile). source is a Blob or File,
* or a URL, which is fetched as fetch does (with the app's cookies).
*/
async function openFile(source, options = {}) {
	if (opening$1) throw domError$3("InvalidStateError", "A file is already open");
	opening$1 = true;
	try {
		const { file, type } = await fileOf(source, options, "openFile");
		const f = shareFile(file);
		const a = await ask("file.open", {
			path: f.path,
			name: f.name,
			type: type || f.type
		});
		if (a.error) throw failure$1(a);
	} finally {
		opening$1 = false;
	}
}
/**
* A file's name with an extension for its type: name as given when it
* has one, else with the type's ("photo" and image/jpeg: "photo.jpg"); a
* file without a name is named for its kind ("image.jpg"). Experimental.
*/
function fileName(name, type) {
	const t = type.split(";")[0].trim().toLowerCase();
	const ext = EXTENSIONS[t] ?? "";
	const kind = t.startsWith("image/") ? "image" : t.startsWith("video/") ? "video" : t.startsWith("audio/") ? "audio" : "file";
	const base = name.trim() || kind;
	if (/\.[A-Za-z0-9]{1,8}$/.test(base) || !ext) return base;
	return `${base}.${ext}`;
}
/** source as a File, from a Blob or a URL, and its type. */
async function fileOf(source, options, fn) {
	let file;
	let name = options.name ? String(options.name) : "";
	let type = options.type ? String(options.type) : "";
	if (source instanceof Blob) {
		name ||= source instanceof File ? source.name : "";
		type ||= source.type;
		name = fileName(name, type);
		file = source instanceof File && name === source.name ? source : onDisk(source, name, type);
	} else if (source !== null && typeof source === "object" && "size" in source && typeof source.arrayBuffer === "function") {
		const b = source;
		name ||= typeof b.name === "string" ? b.name : "";
		type ||= b.type ?? "";
		name = fileName(name, type);
		file = new File([new Uint8Array(await b.arrayBuffer())], name, { type });
	} else {
		const raw = String(source);
		const local = /^(data|blob):/i.test(raw);
		const href = local ? raw : resolve$1(raw);
		if (!local) name ||= urlName(href);
		if (href.startsWith("file:")) {
			const path = decodeURI(href.slice(7));
			name = fileName(name, type);
			file = pickedFile({
				path,
				name,
				type,
				size: 0
			});
		} else {
			let r;
			try {
				r = await fetch$1(href);
			} catch (err) {
				throw domError$3("NetworkError", `${fn}: ${err instanceof Error ? err.message : String(err)}`);
			}
			if (!r.ok) throw domError$3("NetworkError", `${fn}: ${local ? href.slice(0, 5) : href}: ${r.status}`);
			const b = await r.blob();
			type ||= (b.type || r.headers.get("content-type") || "").split(";")[0].trim();
			name = fileName(name, type);
			file = new File([b], name, { type });
		}
	}
	return {
		file,
		type
	};
}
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
async function passkey(api, options) {
	if (!options?.publicKey) throw domError$3("NotSupportedError", "Only publicKey credentials are supported");
	if (options.signal?.aborted) throw domError$3("AbortError", "The operation was aborted");
	if (options.mediation === "conditional") throw domError$3("NotSupportedError", "Conditional mediation is not supported");
	if (!phone().passkeys) throw domError$3("NotSupportedError", "Passkeys need iOS 16 or Android 14");
	if (asking) throw domError$3("InvalidStateError", "A passkey request is already in progress");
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
/**
* One of Tern Native's own texts (a tern.native.* key), for a menu the host
* shows: in the app's locale when it has src/locales (its own message for
* the key wins), else in the first of the phone's languages Tern ships.
* @internal
*/
function nativeText(key, params) {
	if (i18n.locale) return tb(key, params);
	for (const l of phone().languages) {
		const lang = l.split(/[-_]/)[0].toLowerCase();
		const t = nativeTexts[lang]?.[key];
		if (t !== void 0) return format(lang, t, params);
	}
	return format("en", nativeTexts.en?.[key] ?? key, params);
}
function fileTexts() {
	const t = nativeText("tern.native.file.button");
	if (t === fileChoose) return;
	fileChoose = t;
	record([
		7,
		documentNode().id,
		"tern-file-choose",
		t
	]);
}
/**
* The nodes a file menu is shown from, nearest first: the input, then the
* element tapped and its parents up to the label or input, so the host
* anchors the menu at the first of them that has a view (an input with
* opacity: 0 over a button, a label around a hidden input).
*/
function anchors(input, from) {
	const ids = [input.id];
	for (let n = from ?? null; n && n !== input; n = n.parent) {
		if (n.kind === "element") ids.push(n.id);
		if (n.tag === "label") break;
	}
	return ids;
}
async function pick(input, from) {
	const capture = input.getAttribute("capture");
	const labels = {};
	for (const k of [
		"library",
		"camera",
		"cameraVideo",
		"files",
		"cancel"
	]) labels[k] = nativeText(`tern.native.file.${k}`);
	const a = await ask("file.pick", {
		accept: input.getAttribute("accept") ?? "",
		multiple: input.hasAttribute("multiple"),
		capture: capture === null ? null : capture || "environment",
		labels,
		anchor: anchors(input, from)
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
	record([
		7,
		input.id,
		"tern-files",
		picked.length > 1 ? nativeText("tern.native.file.count", { count: picked.length }) : ""
	]);
	dispatch(input.id, "input");
	dispatch(input.id, "change");
}
var g$5, DOMExceptionShim, windowListeners, page, env, nav, getter, watched, MediaQueryList, Storage, local, session, GeolocationPositionError, lastPosition, watches$1, geolocation, ClipboardItem, clipboard, sharing, maxShareFiles, maxShareBytes, opening$1, EXTENSIONS, b64url$1, descriptors, PublicKeyCredential, asking, credentials, fileChoose, U;
var init_webapis = __esmMin((() => {
	init_blob();
	init_timers();
	init_renderer();
	init_web();
	init_intl();
	init_i18n_svelte();
	init_texts();
	init_format();
	init_requests();
	g$5 = globalThis;
	/** A DOMException, as browsers reject with: name says what went wrong. */
	DOMExceptionShim = class extends Error {
		constructor(message = "", name = "Error") {
			super(message);
			this.name = name;
		}
	};
	g$5.DOMException ??= DOMExceptionShim;
	windowListeners = /* @__PURE__ */ new Map();
	g$5.window ??= g$5;
	g$5.self ??= g$5;
	g$5.reportError ??= (e) => {
		const report = g$5.__tern_report_error;
		if (typeof report !== "function") {
			console.error(e);
			return;
		}
		let parts;
		try {
			parts = e instanceof Error ? [
				String(e.name),
				String(e.message),
				String(e.stack ?? "")
			] : [
				"",
				String(e),
				""
			];
		} catch {
			parts = [
				"",
				"a value that has no string",
				""
			];
		}
		report(...parts);
	};
	g$5.addEventListener = (type, fn) => {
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
	g$5.removeEventListener = (type, fn) => {
		const list = windowListeners.get(type);
		if (list) windowListeners.set(type, list.filter((f) => f !== fn));
	};
	setWindowPhase((e) => {
		const ev = e;
		ev.currentTarget = g$5;
		const on = g$5["on" + e.type];
		if (typeof on === "function") on(ev);
		for (const f of [...windowListeners.get(e.type) ?? []]) f(ev);
	});
	g$5.dispatchEvent = (e) => {
		fireWindow(e.type, e);
		return true;
	};
	page = () => measure(null);
	g$5.scrollTo = (x, y) => documentNode().scrollTo(x, y);
	g$5.scroll = g$5.scrollTo;
	g$5.scrollBy = (x, y) => documentNode().scrollBy(x, y);
	for (const [name, get] of [
		["scrollX", () => page()?.sl ?? 0],
		["scrollY", () => page()?.st ?? 0],
		["pageXOffset", () => page()?.sl ?? 0],
		["pageYOffset", () => page()?.st ?? 0],
		["innerWidth", () => page()?.cw ?? 0],
		["innerHeight", () => page()?.ch ?? 0]
	]) Object.defineProperty(g$5, name, {
		get,
		configurable: true
	});
	env = null;
	g$5.navigator ??= { userAgent: "TernNative" };
	nav = g$5.navigator;
	getter = (name, get) => Object.defineProperty(nav, name, {
		get,
		configurable: true,
		enumerable: true
	});
	getter("language", () => phone().languages[0] ?? "en-US");
	getter("languages", () => phone().languages);
	getter("onLine", () => phone().online);
	getter("platform", () => phone().platform ?? "");
	setIntlDefaults({
		locale: () => phone().locale || phone().languages[0] || "en-US",
		timeZone: () => phone().timeZone || void 0
	});
	setNativeLocale(async (locale) => {
		const next = JSON.parse(String(host("language", locale)));
		Object.freeze(next.languages);
		env = next;
		const a = await ask("locale.set", { locale: locale ? next.languages[0] : "" });
		if (a.error && a.error !== "NotSupportedError") console.error(`setLocale: ${a.message ?? a.error}`);
		fileTexts();
		return next.languages;
	});
	watched = /* @__PURE__ */ new Set();
	/** The web's MediaQueryList. Experimental. */
	MediaQueryList = class {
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
	g$5.matchMedia = (q) => {
		const l = new MediaQueryList(String(q));
		watched.add(l);
		return l;
	};
	Storage = class {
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
			if (host("storage", this._area, "set", String(k), String(v)) === false) throw domError$3("QuotaExceededError", `Setting the value of '${k}' exceeded the quota.`);
		}
		removeItem(k) {
			host("storage", this._area, "remove", String(k));
		}
		clear() {
			host("storage", this._area, "clear");
		}
	};
	Object.defineProperty(g$5, "localStorage", {
		get: () => local ??= storage("local"),
		configurable: true
	});
	Object.defineProperty(g$5, "sessionStorage", {
		get: () => session ??= storage("session"),
		configurable: true
	});
	g$5.Storage ??= Storage;
	/** The web's GeolocationPositionError. Experimental. */
	GeolocationPositionError = class {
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
	g$5.GeolocationPositionError ??= GeolocationPositionError;
	lastPosition = null;
	watches$1 = /* @__PURE__ */ new Map();
	geolocation = {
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
			const id = watch$1("geo.watch", { high: !!options.enableHighAccuracy }, (a) => {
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
	ClipboardItem = class {
		#items;
		presentationStyle = "unspecified";
		constructor(items) {
			if (!items || typeof items !== "object" || Object.keys(items).length === 0) throw new TypeError("ClipboardItem: give at least one type");
			this.#items = { ...items };
		}
		get types() {
			return Object.keys(this.#items);
		}
		async getType(type) {
			if (!(type in this.#items)) throw domError$3("NotFoundError", `The type ${type} isn't in this item`);
			const v = await this.#items[type];
			return v instanceof Blob ? v : new Blob([String(v)], { type });
		}
		static supports(type) {
			return type === "text/plain";
		}
	};
	clipboard = {
		async writeText(text) {
			const a = await ask("clip.write", { text: String(text) });
			if (a.error) throw failure$1(a);
		},
		async readText() {
			const a = await ask("clip.read");
			if (a.error) throw failure$1(a);
			return String(a.value ?? "");
		},
		async read() {
			const text = await clipboard.readText();
			return text === "" ? [] : [new ClipboardItem({ "text/plain": new Blob([text], { type: "text/plain" }) })];
		},
		async write(items) {
			const item = Array.from(items ?? []).find((i) => i instanceof ClipboardItem && i.types.includes("text/plain"));
			if (!item) throw domError$3("NotAllowedError", "Only text/plain can be written to the clipboard");
			await clipboard.writeText(await (await item.getType("text/plain")).text());
		}
	};
	g$5.ClipboardItem ??= ClipboardItem;
	sharing = false;
	/** The most files one share takes, and their total size: a share sheet isn't a backup tool. */
	maxShareFiles = 64;
	maxShareBytes = 256 << 20;
	opening$1 = false;
	EXTENSIONS = {
		"image/jpeg": "jpg",
		"image/png": "png",
		"image/gif": "gif",
		"image/webp": "webp",
		"image/heic": "heic",
		"image/heif": "heif",
		"image/avif": "avif",
		"image/bmp": "bmp",
		"image/tiff": "tiff",
		"image/svg+xml": "svg",
		"video/mp4": "mp4",
		"video/quicktime": "mov",
		"video/webm": "webm",
		"video/x-m4v": "m4v",
		"video/3gpp": "3gp",
		"audio/mpeg": "mp3",
		"audio/mp4": "m4a",
		"application/pdf": "pdf",
		"application/json": "json",
		"application/zip": "zip",
		"text/plain": "txt",
		"text/csv": "csv",
		"text/html": "html"
	};
	nav.geolocation = geolocation;
	nav.clipboard = clipboard;
	nav.share = share;
	nav.canShare = (d) => shareable(d);
	b64url$1 = (b) => toBase64(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
	descriptors = (ds) => (ds ?? []).map((d) => ({
		type: d.type ?? "public-key",
		id: b64url$1(bytesOf(d.id)),
		...d.transports ? { transports: d.transports } : {}
	}));
	/** A passkey the host made or used, as WebAuthn's PublicKeyCredential. */
	PublicKeyCredential = class {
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
	asking = false;
	credentials = {
		create: (o) => passkey("passkey.create", o),
		get: (o) => passkey("passkey.get", o),
		store: () => Promise.reject(domError$3("NotSupportedError", "Only passkeys are supported")),
		preventSilentAccess: () => Promise.resolve()
	};
	getter("credentials", () => phone().passkeys ? credentials : void 0);
	g$5.PublicKeyCredential ??= PublicKeyCredential;
	/**
	* Tells Go the file input's Choose File text, in the app's locale or the
	* phone's language, on document.documentElement (every screen's <html>).
	* @internal
	*/
	fileChoose = "";
	setFilePicker((input, from) => void pick(input, from).catch((err) => console.error(err)));
	g$5.Blob ??= Blob;
	g$5.File ??= File;
	g$5.FileReader ??= FileReader;
	U = g$5.URL;
	if (U) {
		U.createObjectURL ??= createObjectURL;
		U.revokeObjectURL ??= () => {};
	}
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
	init_attachments$1();
	router = () => Promise.resolve().then(() => (init_router_svelte(), router_svelte_exports));
	/** The submit functions of enhanced forms. */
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
	/**
	* Connects the deferred placeholders of one response to the chunks that
	* resolve them. IDs are only unique within a response.
	*/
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
	/** The matchers Tern has built in; an app's own run in Go only. */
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
		for (const s of [...m.stack].reverse()) close$1(s);
		m.stack.length = 0;
		const i = stacks.indexOf(m.stack);
		stacks.splice(i, 1);
		record([26, i]);
	}
	const t = top();
	if (t) reflect(t);
}
/** The effect running, or null (a live binding of Svelte's runtime). */
function running() {
	return active_effect;
}
/**
* The screen whose components run the code that reads page now: the one
* whose root's effect is an ancestor of the effect running, else (an
* event handler, a timer) the screen on top.
*/
function pageFor() {
	for (let e = running(); e; e = e.parent) {
		const s = owners.get(e);
		if (s) return s.page;
	}
	return top()?.page ?? null;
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
	setPageSource(pageFor);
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
			if (a.attrs.download != null && (inApp(url) || url.protocol === "file:" || url.protocol === "data:")) {
				const name = String(a.attrs.download ?? "");
				openFile(url.href, name ? { name } : {}).catch((e) => console.error(`<a download>: ${e instanceof Error ? e.message : String(e)}`));
				return;
			}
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
			if (!t) return;
			t.page.status = result.status;
			t.page.form = result.data ?? null;
			t.props.form = result.data ?? null;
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
				route: t.page.route.id ?? void 0,
				params: t.page.params,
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
		} else {
			if (!opts.reload) screen.shallow = [];
			await show(screen, payload, url, state);
		}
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
		banner,
		register: () => {}
	});
	const s = {
		id: nextScreen++,
		root,
		props,
		page: new PageState(),
		inst: null,
		url,
		payload: {
			type: "data",
			status: 200
		},
		data: [],
		state: {},
		hist: null,
		shallow: [],
		stale: false
	};
	props.register = () => {
		const e = running();
		if (e) owners.set(e, s);
	};
	return s;
}
/** Pops the screens above s, in its stack. */
function popTo(s) {
	const stack = stackOf(s) ?? cur();
	while (stack.length && stack[stack.length - 1] !== s) close$1(stack.pop());
	reflect(s);
}
function close$1(s) {
	if (s.inst) unmount(s.inst);
	s.inst = null;
	screenRoot(s.root, false);
	record([12, s.id]);
}
/** Screen s is on top again: relative URLs resolve against its page's. */
function reflect(s) {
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
	fileTexts();
	s.url = url;
	s.payload = p;
	s.data = data;
	s.state = state;
	s.hist = state;
	applyPayloadToPage(p, url, state, data, s.page);
	s.stale = p.cached != null || isUnreachable(p);
	s.props.components = components;
	s.props.data = data;
	s.props.form = s.page.form;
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
	popstate(s);
	if (s.stale) invalidateAll();
}
/** The screens history goes back through, bottom first. */
function historyScreens() {
	return [...stacks[active], ...modals.flatMap((m) => m.stack)];
}
/** history.length: the entries of every screen there is to go back to. */
function historyLength() {
	return Math.max(1, historyScreens().reduce((n, s) => n + s.shallow.length + 1, 0));
}
/** Fires popstate on window, as a browser does on going back. */
function popstate(s) {
	globalThis.dispatchEvent?.({
		type: "popstate",
		state: s.hist
	});
}
/** Shows entry hist and url of screen s's page, without loading it: history's own entries. */
function setEntry(s, url, hist) {
	s.url = url;
	s.hist = hist;
	s.state = hist != null && typeof hist === "object" ? hist : {};
	s.page.url = url;
	s.page.state = s.state;
	if (s === top()) setHere(url.href);
	if (stackOf(s)) record([
		13,
		s.id,
		url.href
	]);
}
/**
* history.go(n): back n entries (n < 0), through the entries pushState
* added and then the screens, which pop, and a presented stack's first
* screen, which closes it; as far as there is history, else nothing, as
* in a browser. go(0) loads the page again. There is no forward.
*/
function historyGo(n) {
	n = Math.trunc(n);
	if (n === 0) {
		invalidateAll();
		return;
	}
	if (n > 0) return;
	const entries = [];
	for (const s of historyScreens()) for (let i = 0; i <= s.shallow.length; i++) entries.push({
		s,
		i
	});
	const to = entries[entries.length - 1 + n];
	if (!to) return;
	const t = top();
	if (to.s === t) {
		const e = t.shallow[to.i];
		t.shallow.length = to.i;
		setEntry(t, e.url, e.hist);
		popstate(t);
		return;
	}
	const s = to.s;
	const nav = {
		from: current(),
		to: target(s.url, s.payload),
		type: "popstate"
	};
	if (!runBefore(nav, false)) return;
	++token;
	const stack = stackOf(s);
	dismissTo(modals.findIndex((m) => m.stack === stack) + 1);
	popTo(s);
	if (to.i < s.shallow.length) {
		const e = s.shallow[to.i];
		s.shallow.length = to.i;
		setEntry(s, e.url, e.hist);
	}
	runAfter(nav);
	popstate(s);
	if (s.stale) invalidateAll();
}
/**
* history.pushState and replaceState: a new entry on the screen on top, or
* the entry it shows, with hist and url (relative to its page; another
* origin is ignored). The page doesn't load: page.url and page.state
* change, as with SvelteKit's shallow routing.
*/
function historyEntry(push, hist, href) {
	const t = top();
	if (!t) return;
	const url = href == null || href === "" ? t.url : new URL(String(href), t.url);
	if (url.origin !== t.url.origin) return;
	if (push) t.shallow.push({
		url: t.url,
		hist: t.hist
	});
	setEntry(t, url, hist);
}
var MAX_REDIRECTS, PRELOAD_TTL, RETRY_STALE, manifest, routeTable, tabs, stacks, active, modals, nextScreen, token, banner, preloads, retry, owners, opening;
var init_router_svelte = __esmMin((() => {
	init_each();
	init_index_client();
	init_DefaultError();
	init_Passthrough();
	init_Screen();
	init_base();
	init_webapis();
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
	/** The screens by the effect of their root component (see Screen.svelte's register). */
	owners = /* @__PURE__ */ new WeakMap();
	/** The opening of the first screens, which a deep link waits for. */
	opening = null;
	setHistory({
		length: historyLength,
		state: () => top()?.hist ?? null,
		go: historyGo,
		entry: historyEntry
	});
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
	else p.resolve(new Response(e.body64 !== void 0 ? fromBase64(e.body64) : e.body ?? "", {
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
/**
* The response to a fetch of a URL that names its bytes itself, without
* the network: a data: URL, or a file: URL of a file the user picked. In
* Tern Native URL.createObjectURL makes these (see blob.ts), so fetch
* reads an object URL back as a browser reads a blob: one. null for
* another URL. A blob: URL, which only a browser makes, is a network
* error, as a revoked one is in a browser.
*/
function localResponse(req) {
	const u = req.url;
	const scheme = u.slice(0, u.indexOf(":") + 1).toLowerCase();
	if (scheme !== "data:" && scheme !== "file:" && scheme !== "blob:") return null;
	if (req.method !== "GET" && req.method !== "HEAD") throw new TypeError(`fetch ${scheme}: only GET`);
	if (scheme === "data:") {
		const m = /^data:([^,]*?)(;base64)?,(.*)$/is.exec(u);
		if (!m) throw new TypeError("fetch failed: a malformed data: URL");
		const type = m[1] || "text/plain;charset=US-ASCII";
		let bytes;
		if (m[2]) bytes = fromBase64(m[3].replace(/[\s]/g, ""));
		else {
			const raw = m[3];
			const out = [];
			for (let i = 0; i < raw.length; i++) {
				const c = raw.charCodeAt(i);
				if (c === 37 && /^[0-9a-f]{2}$/i.test(raw.slice(i + 1, i + 3))) {
					out.push(parseInt(raw.slice(i + 1, i + 3), 16));
					i += 2;
				} else if (c < 128) out.push(c);
				else for (const b of new TextEncoder().encode(raw[i])) out.push(b);
			}
			bytes = new Uint8Array(out);
		}
		return new Response(req.method === "HEAD" ? null : bytes, {
			status: 200,
			statusText: "OK",
			headers: [["content-type", type]],
			url: u
		});
	}
	if (scheme === "file:") {
		const path = decodeURI(u.slice(u.startsWith("file://") ? 7 : 5));
		let b64;
		try {
			b64 = String(host("file", "read", path));
		} catch (err) {
			throw new TypeError(`fetch failed: ${err instanceof Error ? err.message : String(err)}`);
		}
		return new Response(req.method === "HEAD" ? null : fromBase64(b64), {
			status: 200,
			statusText: "OK",
			url: u
		});
	}
	throw new TypeError(`fetch failed: ${u}: no such blob (URL.createObjectURL makes data: and file: URLs in Tern Native)`);
}
/**
* fetch, through the host. Relative URLs are relative to the page the
* app shows, on its server. data: URLs and the file: URLs of picked
* files, which URL.createObjectURL makes, are read without the host.
*/
function fetch$1(input, init = {}) {
	const req = new Request(input, init);
	return new Promise((resolve, reject) => {
		if (req.signal?.aborted) {
			reject(abortError());
			return;
		}
		try {
			const local = localResponse(req);
			if (local) {
				resolve(local);
				return;
			}
		} catch (err) {
			reject(err);
			return;
		}
		const id = nextRequest++;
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
/** Sets what history does (the router does). Experimental. */
function setHistory(h) {
	hist = h;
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
var Headers, FormData$1, Request, Response, pending, nextRequest, here, loc, hist, historyGlobal, g$4, wrapped, capturing, body, head, isElement, svgTags, NoObserver;
var init_web = __esmMin((() => {
	init_timers();
	init_renderer();
	init_blob();
	/** fetch's Headers: names are case-insensitive, values joined with ", ". */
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
	/** A form's fields, or fields added by hand; a file input's files are Files. */
	FormData$1 = class {
		#list = [];
		constructor(form, submitter) {
			if (!form) return;
			for (const el of formControls(form, "input, textarea, select, button")) {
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
	/** fetch's Request, enough to pass one to fetch. */
	Request = class Request {
		url;
		method;
		headers;
		body;
		redirect;
		signal;
		constructor(input, init = {}) {
			const from = input instanceof Request ? input : null;
			const href = String(input);
			this.url = from ? from.url : /^(data|blob):/i.test(href) ? href : resolve$1(href);
			this.method = (init.method ?? from?.method ?? "GET").toUpperCase();
			this.headers = new Headers(init.headers ?? from?.headers);
			this.body = init.body ?? from?.body ?? null;
			this.redirect = init.redirect ?? from?.redirect ?? "follow";
			this.signal = init.signal ?? from?.signal ?? null;
		}
	};
	/** fetch's Response: the body is read whole, as text or as bytes. */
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
		#bytes;
		constructor(body, init = {}) {
			this.#text = null;
			this.#bytes = null;
			if (body == null) this.#text = "";
			else if (typeof body === "string") this.#text = body;
			else if (body instanceof Uint8Array) this.#bytes = body;
			else if (body instanceof ArrayBuffer) this.#bytes = new Uint8Array(body);
			else if (body instanceof Blob) this.#bytes = body._bytes();
			else this.#text = String(body);
			this.status = init.status ?? 200;
			this.statusText = init.statusText ?? "";
			this.headers = new Headers(init.headers);
			this.url = init.url ?? "";
		}
		get ok() {
			return this.status >= 200 && this.status < 300;
		}
		#take() {
			if (this.bodyUsed) throw new TypeError("Body has already been consumed.");
			this.bodyUsed = true;
		}
		#asBytes() {
			return this.#bytes ?? new TextEncoder().encode(this.#text ?? "");
		}
		async text() {
			this.#take();
			return this.#text ?? new TextDecoder().decode(this.#bytes);
		}
		async json() {
			return JSON.parse(await this.text());
		}
		async arrayBuffer() {
			this.#take();
			const b = this.#asBytes();
			return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength);
		}
		async bytes() {
			return new Uint8Array(await this.arrayBuffer());
		}
		async blob() {
			this.#take();
			return new Blob([this.#asBytes()], { type: this.headers.get("content-type") ?? "" });
		}
		clone() {
			if (this.bodyUsed) throw new TypeError("Body has already been consumed.");
			const init = {
				status: this.status,
				statusText: this.statusText,
				headers: this.headers,
				url: this.url
			};
			return new Response(this.#bytes ? this.#bytes.slice() : this.#text, init);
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
	nextRequest = 1;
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
	hist = null;
	historyGlobal = {
		get length() {
			return hist?.length() ?? 1;
		},
		get state() {
			return hist?.state() ?? null;
		},
		/** Kept for code that sets it; the router places the page itself. */
		scrollRestoration: "auto",
		back() {
			hist?.go(-1);
		},
		forward() {
			hist?.go(1);
		},
		go(n) {
			hist?.go(Number(n) || 0);
		},
		pushState(state, _unused, url) {
			hist?.entry(true, state, url);
		},
		replaceState(state, _unused, url) {
			hist?.entry(false, state, url);
		}
	};
	g$4 = globalThis;
	g$4.history = historyGlobal;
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
		/** The element that has focus, else document.body, as in a browser. */
		get activeElement() {
			return activeElement() ?? (body ??= new NativeNode("element", "body"));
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
		["HTMLIFrameElement", "iframe"],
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
init_intl();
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
if (typeof g$3.Intl === "undefined") installIntl(g$3);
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
// ../../packages/tern/dist/native/frames.js
init_renderer();
var g$2 = globalThis;
/** The app's own origin: its server's, or the location's stand-in. */
function appOrigin() {
	try {
		return String(g$2.location?.origin ?? "null");
	} catch {
		return "null";
	}
}
function domError$1(message, name) {
	const D = g$2.DOMException;
	if (D) return new D(message, name);
	const e = new Error(message);
	e.name = name;
	return e;
}
/**
* The origin a message may go to: "*", or the origin of an absolute URL;
* "/" is the sender's own. Anything else is a SyntaxError, as in a browser.
*/
function targetOrigin(target, own) {
	const t = target === void 0 ? "/" : String(target);
	if (t === "*") return "*";
	if (t === "/") return own;
	try {
		const o = new URL(t).origin;
		if (o && o !== "null") return o;
	} catch {}
	throw domError$1(`Failed to execute 'postMessage': Invalid target origin '${t}'.`, "SyntaxError");
}
/** The JSON of data; functions and symbols are a DataCloneError, as structured clone has it. */
function cloneJSON(data) {
	return JSON.stringify({ d: data }, (_k, v) => {
		if (typeof v === "function" || typeof v === "symbol" || typeof v === "bigint") throw domError$1(`Failed to execute 'postMessage': ${typeof v} could not be cloned.`, "DataCloneError");
		return v;
	});
}
/** An iframe's window as the app sees it: postMessage, and what code compares. Experimental. */
var FrameWindow = class {
	/** @internal */
	_frame;
	constructor(frame) {
		this._frame = frame;
	}
	/** Sends data to the iframe's page, if its origin is targetOrigin ("*": any; "/": the app's). */
	postMessage(message, targetOrOptions, _transfer) {
		const t = typeof targetOrOptions === "object" && targetOrOptions !== null ? targetOrOptions.targetOrigin : targetOrOptions;
		const own = appOrigin();
		const target = targetOrigin(t, own);
		const body = cloneJSON(message);
		record([
			27,
			this._frame.id,
			target,
			`{"data":${body.slice(5, -1) || "null"},"origin":${JSON.stringify(own)}}`
		]);
	}
	get closed() {
		return !this._frame.isConnected;
	}
	get frameElement() {
		return this._frame;
	}
};
var windows = /* @__PURE__ */ new WeakMap();
/** The iframe's window, the same object each time (event.source === iframe.contentWindow). */
function frameWindow(frame) {
	let w = windows.get(frame);
	if (!w) {
		w = new FrameWindow(frame);
		windows.set(frame, w);
	}
	return w;
}
/**
* A message the frame's page posted to window.parent: fired on window as
* a message event if its target origin allows the app's. Experimental.
*/
function frameMessage(frame, detail) {
	const origin = typeof detail.origin === "string" ? detail.origin : "null";
	const target = typeof detail.target === "string" ? detail.target : "*";
	const own = appOrigin();
	if (target !== "*") {
		let want;
		try {
			want = target === "/" ? origin : new URL(target).origin;
		} catch {
			return;
		}
		if (want !== own) return;
	}
	(0, g$2.dispatchEvent)?.({
		type: "message",
		data: detail.data,
		origin,
		source: frameWindow(frame),
		ports: [],
		lastEventId: ""
	});
}
setFrames(frameWindow, frameMessage);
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
init_requests();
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
	!prevented && e.url;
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
init_requests();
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
init_webapis();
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
		report(err);
	}
}
/**
* Reports an exception the app didn't catch, as a browser does (its
* reportError): the engine logs it, and the dev host shows it on its
* error screen. The app goes on.
*/
function report(err) {
	const r = globalThis.reportError;
	if (typeof r === "function") r(err);
	else console.error(err);
}
/**
* Runs a call of the host's as a browser runs an event's code: an
* exception is reported, and what ran before it (a handler's changes,
* the updates Svelte made) stays, and goes to the host with the
* operations recorded.
*/
function run(fn) {
	try {
		fn();
	} catch (err) {
		report(err);
	}
	return JSON.stringify(drain());
}
function flush() {
	return run(flushSync);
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
			fileTexts();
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
			return run(() => {
				dispatch(id, type, detail ? JSON.parse(detail) : void 0);
				flushSync();
			});
		},
		tick(events) {
			return run(() => {
				deliver(events);
				flushSync();
			});
		},
		back() {
			return "[]";
		},
		flush,
		unmount() {
			return run(() => {
				if (inst) unmount(inst);
				inst = void 0;
				flushSync();
			});
		}
	}, options);
}
// ../../packages/tern/dist/device/pan.js
init_attachments$1();
function pan(first, handler) {
	return typeof first === "function" ? fromAction(watch, () => first) : watch(first, handler);
}
function watch(node, handler) {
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
init_webapis();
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
// ../../packages/tern/dist/ui/Accordion.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Alert.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Button.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Dialog.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/AlertDialog.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/form.js
init_index_client();
// ../../packages/tern/dist/ui/Checkbox.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Empty.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/field.js
init_index_client();
// ../../packages/tern/dist/ui/Field.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/runtime/validate.js
init_i18n_svelte();
// ../../packages/tern/dist/ui/Form.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_index_client();
init_forms();
// ../../packages/tern/dist/ui/Input.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Pagination.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Select.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Textarea.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Admin.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_forms();
// ../../packages/tern/dist/ui/Avatar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/MenuList.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
// ../../packages/tern/dist/ui/Menu.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/AppBar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root$7());
});
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_1$4());
});
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_2$4());
});
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_3$3());
});
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_4$2());
});
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_5$1());
});
var root$7 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round"
	},
	["circle", {
		cx: "8",
		cy: "8",
		r: "2.75"
	}],
	["path", { d: "M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.06 1.06M11.54 11.54l1.06 1.06M3.4 12.6l1.06-1.06M11.54 4.46l1.06-1.06" }]
]], 4);
var root_1$4 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linejoin": "round"
	},
	["path", { d: "M13 9.5A5.5 5.5 0 0 1 6.5 3a5.5 5.5 0 1 0 6.5 6.5Z" }]
]], 4);
var root_2$4 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round",
		"stroke-linejoin": "round"
	},
	["rect", {
		x: "2",
		y: "2.5",
		width: "12",
		height: "8.5",
		rx: "1.5"
	}],
	["path", { d: "M6 14h4M8 11v3" }]
]], 4);
var root_3$3 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round"
	},
	["circle", {
		cx: "8",
		cy: "8",
		r: "2.75"
	}],
	["path", { d: "M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5" }]
]], 4);
var root_4$2 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4"
	},
	["circle", {
		cx: "8",
		cy: "8",
		r: "6.25"
	}],
	["path", { d: "M1.75 8h12.5M8 1.75c1.8 1.7 2.6 3.8 2.6 6.25S9.8 12.55 8 14.25C6.2 12.55 5.4 10.45 5.4 8S6.2 3.45 8 1.75Z" }]
]], 4);
var root_5$1 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round",
		"stroke-linejoin": "round"
	},
	["path", { d: "M6 2.5H4a1.5 1.5 0 0 0-1.5 1.5v8A1.5 1.5 0 0 0 4 13.5h2M10.5 11 13.5 8l-3-3M13.5 8H6" }]
]], 4);
// ../../packages/tern/dist/ui/Collapsible.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/ScrollArea.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/ChartFrame.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/dates.js
init_i18n_svelte();
// ../../packages/tern/dist/ui/LineChart.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/AreaChart.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/AspectRatio.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/AvatarGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Badge.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Banner.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/BarChart.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Breadcrumb.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor, item = noop, last = noop) => {
	var li = root_3$2();
	var node = child(li);
	var consequent = ($$anchor) => {
		var span = root$6();
		var text = only_child(span, true);
		template_effect(() => set_text(text, item().label));
		append($$anchor, span);
	};
	var consequent_1 = ($$anchor) => {
		var a = root_1$3();
		var text_1 = only_child(a, true);
		template_effect(() => {
			set_attribute(a, "href", item().href);
			set_text(text_1, item().label);
		});
		append($$anchor, a);
	};
	var alternate = ($$anchor) => {
		var span_1 = root_2$3();
		var text_2 = only_child(span_1, true);
		template_effect(() => set_text(text_2, item().label));
		append($$anchor, span_1);
	};
	if_block(node, ($$render) => {
		if (last()) $$render(consequent);
		else if (item().href) $$render(consequent_1, 1);
		else $$render(alternate, -1);
	});
	reset(li);
	append($$anchor, li);
});
var root$6 = /* @__PURE__ */ from_tree([[
	"span",
	{
		"aria-current": "page",
		class: "svelte-4g4q7b"
	},
	" "
]]);
var root_1$3 = /* @__PURE__ */ from_tree([[
	"a",
	{ class: "svelte-4g4q7b" },
	" "
]]);
var root_2$3 = /* @__PURE__ */ from_tree([[
	"span",
	null,
	" "
]]);
var root_3$2 = /* @__PURE__ */ from_tree([[
	"li",
	{ class: "svelte-4g4q7b" },
	,
]]);
// ../../packages/tern/dist/ui/ButtonGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Calendar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_index_client();
// ../../packages/tern/dist/ui/Card.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Page.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Section.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/CopyButton.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/KeyValueItem.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/KeyValueList.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Carousel.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Progress.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Checklist.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/presence.svelte.js
init_each();
init_index_client();
// ../../packages/tern/dist/ui/Spinner.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Combobox.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/hotkey.js
var aliases = {
	esc: "escape",
	space: " ",
	spacebar: " ",
	plus: "+",
	up: "arrowup",
	down: "arrowdown",
	left: "arrowleft",
	right: "arrowright",
	del: "delete",
	return: "enter"
};
/** Whether this is an Apple device, where mod is ⌘. */
function isApple() {
	if (typeof navigator === "undefined") return false;
	const nav = navigator;
	return /mac|iphone|ipad|ipod/i.test(nav.userAgentData?.platform || nav.platform || nav.userAgent || "");
}
/** Parses a combo such as "mod+shift+k"; mod becomes meta on Apple devices and ctrl elsewhere. */
function parseHotkey(combo, apple = isApple()) {
	const raw = combo.trim();
	const plus = raw.endsWith("++") || raw === "+";
	if (!plus && raw.endsWith("+")) throw new Error(`hotkey: no key in "${combo}"`);
	const parts = (plus ? raw.slice(0, -1) : raw).split("+").filter(Boolean);
	const keyPart = plus ? "+" : parts.pop() ?? "";
	const out = {
		key: "",
		ctrl: false,
		alt: false,
		shift: false,
		meta: false
	};
	for (const p of parts.map((x) => x.trim().toLowerCase())) if (p === "mod") out[apple ? "meta" : "ctrl"] = true;
	else if (p === "ctrl" || p === "control") out.ctrl = true;
	else if (p === "alt" || p === "option" || p === "opt") out.alt = true;
	else if (p === "shift") out.shift = true;
	else if (p === "meta" || p === "cmd" || p === "command" || p === "super" || p === "win") out.meta = true;
	else throw new Error(`hotkey: unknown modifier "${p}" in "${combo}"`);
	if (!keyPart) throw new Error(`hotkey: no key in "${combo}"`);
	const k = keyPart === " " ? " " : keyPart.trim().toLowerCase();
	out.key = aliases[k] ?? k;
	return out;
}
var codes = {
	"/": "Slash",
	".": "Period",
	",": "Comma",
	";": "Semicolon",
	"'": "Quote",
	"[": "BracketLeft",
	"]": "BracketRight",
	"\\": "Backslash",
	"-": "Minus",
	"=": "Equal",
	"`": "Backquote",
	" ": "Space"
};
function codeOf(key) {
	if (/^[a-z]$/.test(key)) return `Key${key.toUpperCase()}`;
	if (/^[0-9]$/.test(key)) return `Digit${key}`;
	return codes[key];
}
/** Whether a key event matches a parsed combo. */
function matchesHotkey(e, c, apple = isApple()) {
	if (e.ctrlKey !== c.ctrl || e.altKey !== c.alt || e.metaKey !== c.meta) return false;
	const key = (e.key ?? "").toLowerCase();
	const symbol = c.key.length === 1 && !/[a-z0-9 ]/.test(c.key);
	if (c.shift ? !e.shiftKey : e.shiftKey && !symbol) return false;
	if (key === c.key) return true;
	return c.alt && apple && !!e.code && e.code === codeOf(c.key);
}
/** Whether the event comes from somewhere the user types: a text input, textarea, select or contenteditable. */
function isEditable(target) {
	const el = target;
	if (!el || typeof el !== "object" || !("tagName" in el)) return false;
	if (el.isContentEditable) return true;
	const tag = el.tagName;
	if (tag === "TEXTAREA" || tag === "SELECT") return true;
	if (tag === "INPUT") {
		const type = (el.type || "text").toLowerCase();
		return ![
			"checkbox",
			"radio",
			"button",
			"submit",
			"reset",
			"range",
			"color",
			"file",
			"image"
		].includes(type);
	}
	return false;
}
/**
* Calls handler when the combo is pressed anywhere on the page, and returns
* a function that stops listening, for $effect. Ignores events while an IME
* composes text, held-down repeats, and (for combos without mod, ctrl, meta
* or alt) keys typed into fields. Calls preventDefault when it fires.
*
* Browsers keep some combos for themselves, and a page never sees them:
* Ctrl/⌘+N, ⌘T, ⌘W, Ctrl+Tab, ⌘Q and others. Pick ones they leave alone,
* such as mod+alt+n, or a single key such as c.
*/
function hotkey(combo, handler, options = {}) {
	const target = options.target ?? (typeof window === "undefined" ? void 0 : window);
	if (!target) return () => {};
	const apple = options.apple ?? isApple();
	const c = parseHotkey(combo, apple);
	const typingOk = options.whileTyping ?? (c.ctrl || c.meta || c.alt);
	const listener = (ev) => {
		const e = ev;
		if (e.isComposing || e.keyCode === 229) return;
		if (e.repeat && !options.repeat) return;
		if (!matchesHotkey(e, c, apple)) return;
		if (!typingOk && isEditable(e.composedPath?.()[0] ?? e.target)) return;
		if (options.preventDefault ?? true) e.preventDefault();
		handler(e);
	};
	target.addEventListener("keydown", listener);
	return () => target.removeEventListener("keydown", listener);
}
// ../../packages/tern/dist/ui/Command.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ConsentScreen.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/NativeMenu.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
var item = renderer_snippet(renderer, ($$anchor, it = noop) => {
	var fragment = comment();
	var node = first_child(fragment);
	var consequent = ($$anchor) => {
		var span = root$5();
		each(span, 21, () => it().items.flatMap((x) => x.row ?? [x]).filter((x) => !x.separator && x.heading === void 0), index, ($$anchor, sub) => {
			validate_snippet_renderer(item)($$anchor, () => get(sub));
		});
		reset(span);
		template_effect(() => {
			set_attribute(span, "aria-label", it().label);
			set_attribute(span, "data-native-icon", it().nativeIcon);
		});
		append($$anchor, span);
	};
	var consequent_1 = ($$anchor) => {
		var a = root_1$2();
		var text = only_child(a, true);
		template_effect(() => {
			set_attribute(a, "href", it().href);
			set_attribute(a, "aria-label", it().ariaLabel);
			set_attribute(a, "data-native-icon", it().nativeIcon);
			set_attribute(a, "data-native-role", it().danger ? "destructive" : void 0);
			set_text(text, it().label);
		});
		event("click", a, () => it().onselect?.());
		append($$anchor, a);
	};
	var alternate = ($$anchor) => {
		var button = root_2$2();
		var text_1 = only_child(button, true);
		template_effect(() => {
			set_attribute(button, "aria-label", it().ariaLabel);
			set_attribute(button, "aria-pressed", it().type ? !!it().checked : void 0);
			set_attribute(button, "disabled", it().disabled);
			set_attribute(button, "data-native-icon", it().nativeIcon);
			set_attribute(button, "data-native-role", it().danger ? "destructive" : void 0);
			set_text(text_1, it().label);
		});
		event("click", button, () => it().onselect?.());
		append($$anchor, button);
	};
	if_block(node, ($$render) => {
		if (it().items) $$render(consequent);
		else if (it().href && !it().disabled) $$render(consequent_1, 1);
		else $$render(alternate, -1);
	});
	append($$anchor, fragment);
});
var root$5 = /* @__PURE__ */ from_tree([["span", { role: "menu" }]]);
var root_1$2 = /* @__PURE__ */ from_tree([[
	"a",
	{ tabindex: "-1" },
	" "
]]);
var root_2$2 = /* @__PURE__ */ from_tree([[
	"button",
	{
		type: "button",
		tabindex: "-1"
	},
	" "
]]);
// ../../packages/tern/dist/ui/contextmenu.svelte.js
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ContextMenu.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/DataTable.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Popover.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/DatePicker.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/DateRangePicker.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/DonutChart.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Drawer.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Sheet.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/EmojiPicker.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
proxy({
	recent: [],
	tone: 0,
	read: false
});
// ../../packages/tern/dist/ui/FieldRow.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Highlight.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/HoverCard.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/InputGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/InputOTP.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Item.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Header.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Kbd.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Label.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/ListGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/ListRow.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Menubar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/NavigationMenu.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_state_svelte();
// ../../packages/tern/dist/ui/PasswordInput.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Skeleton.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/StatusDot.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/PersonCard.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor, kind = noop) => {
	var svg = root_4$1();
	var node = child(svg);
	var consequent = ($$anchor) => {
		var fragment = root$4();
		next$1();
		append($$anchor, fragment);
	};
	var consequent_1 = ($$anchor) => {
		append($$anchor, root_1$1());
	};
	var consequent_2 = ($$anchor) => {
		var fragment_1 = root_2$1();
		next$1();
		append($$anchor, fragment_1);
	};
	var alternate = ($$anchor) => {
		var fragment_2 = root_3$1();
		next$1();
		append($$anchor, fragment_2);
	};
	if_block(node, ($$render) => {
		if (kind() === "email") $$render(consequent);
		else if (kind() === "phone") $$render(consequent_1, 1);
		else if (kind() === "mobile") $$render(consequent_2, 2);
		else $$render(alternate, -1);
	});
	reset(svg);
	append($$anchor, svg);
});
var root$4 = /* @__PURE__ */ from_tree([["rect", {
	x: "2",
	y: "3.5",
	width: "12",
	height: "9",
	rx: "1.5"
}], ["path", { d: "m2.5 4.5 5.5 4 5.5-4" }]], 5);
var root_1$1 = /* @__PURE__ */ from_tree([["path", { d: "M5.5 2.5h-2a1 1 0 0 0-1 1.1c.5 5.3 4.6 9.4 9.9 9.9a1 1 0 0 0 1.1-1v-2l-2.6-1-1.4 1.4a8 8 0 0 1-3.4-3.4L7.5 5.1Z" }]], 4);
var root_2$1 = /* @__PURE__ */ from_tree([["rect", {
	x: "4.5",
	y: "1.5",
	width: "7",
	height: "13",
	rx: "1.5"
}], ["path", { d: "M7 12h2" }]], 5);
var root_3$1 = /* @__PURE__ */ from_tree([["path", { d: "M8 14.5s4.5-4.2 4.5-8a4.5 4.5 0 0 0-9 0c0 3.8 4.5 8 4.5 8Z" }], ["circle", {
	cx: "8",
	cy: "6.5",
	r: "1.6"
}]], 5);
var root_4$1 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		class: "icon svelte-g8ybqx",
		"aria-hidden": "true",
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round",
		"stroke-linejoin": "round"
	},
	,
]], 4);
// ../../packages/tern/dist/ui/RadioGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Resizable.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/SearchBox.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_router_svelte();
// ../../packages/tern/dist/ui/SelectMenu.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Separator.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Sidebar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_index_client();
init_state_svelte();
// ../../packages/tern/dist/ui/SignIn.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_router_svelte();
// ../../packages/tern/dist/ui/SignUp.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/AuthCard.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/ForgotPassword.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ResetPassword.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/AccountSection.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/accountDates.js
init_i18n_svelte();
// ../../packages/tern/dist/ui/Devices.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Passkeys.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
init_router_svelte();
// ../../packages/tern/dist/ui/LinkedAccounts.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TwoStep.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TwoStepCode.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/teams.js
init_i18n_svelte();
// ../../packages/tern/dist/ui/TeamMembers.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TeamInvitations.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TeamSettings.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TeamSwitcher.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/NewTeam.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/AcceptInvitation.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ActivityLog.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ToggleGroup.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
// ../../packages/tern/dist/ui/billing.js
init_i18n_svelte();
// ../../packages/tern/dist/ui/PricingTable.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/BillingSettings.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Slider.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
// ../../packages/tern/dist/ui/Sparkline.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/Stat.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Stepper.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Switch.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
// ../../packages/tern/dist/ui/Table.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Tabs.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
// ../../packages/tern/dist/ui/toast.svelte.js
init_each();
var EXIT_MS = 200;
var next = 1;
var toasts = proxy([]);
function find(id) {
	return toasts.find((t) => t.id === id);
}
/** Shows a toast and returns its id. With the id of a toast that is shown, updates it in place. */
function toast(message, opts = {}) {
	opts = Object.fromEntries(Object.entries(opts).filter(([, v]) => v !== void 0));
	const old = opts.id !== void 0 ? find(opts.id) : void 0;
	if (old && !old.removing) {
		const tone = opts.tone ?? old.tone;
		const set = {
			...opts,
			message,
			tone,
			version: old.version + 1
		};
		if (opts.duration === void 0 && old.defaultDuration) set.duration = tone === "danger" ? 8e3 : 5e3;
		else if (opts.duration !== void 0) set.defaultDuration = false;
		Object.assign(old, set);
		return old.id;
	}
	if (old) toasts.splice(toasts.indexOf(old), 1);
	const tone = opts.tone ?? "neutral";
	const t = {
		tone,
		duration: tone === "danger" ? 8e3 : 5e3,
		...opts,
		id: opts.id ?? next++,
		message,
		version: 0,
		defaultDuration: opts.duration === void 0
	};
	toasts.push(t);
	return t.id;
}
function close(t, auto) {
	if (t.removing) return;
	t.removing = true;
	(auto ? t.onAutoClose : t.onDismiss)?.(t);
	setTimeout(() => {
		const i = toasts.indexOf(t);
		if (i >= 0) toasts.splice(i, 1);
	}, EXIT_MS);
}
/** Closes a toast, or every toast without an id. */
function dismiss(id) {
	if (id === void 0) {
		for (const t of [...toasts]) close(t, false);
		return;
	}
	const t = find(id);
	if (t) close(t, false);
}
toast.success = (message, opts) => toast(message, {
	...opts,
	tone: "success"
});
toast.error = (message, opts) => toast(message, {
	...opts,
	tone: "danger"
});
toast.warning = (message, opts) => toast(message, {
	...opts,
	tone: "warning"
});
toast.info = (message, opts) => toast(message, {
	...opts,
	tone: "info"
});
/** A toast with a spinner that stays until it is updated by its id or dismissed. */
toast.loading = (message, opts) => toast(message, {
	...opts,
	tone: "loading"
});
/** A toast drawn by a snippet, which gets the toast's id and a dismiss function. */
toast.custom = (snippet, opts) => toast("", {
	...opts,
	custom: snippet
});
toast.dismiss = dismiss;
/**
* A loading toast that turns into a success or an error toast when the
* promise settles. Returns the toast's id; the promise is returned as is.
*/
toast.promise = (promise, msgs, opts) => {
	const id = toast.loading(msgs.loading, {
		...opts,
		description: msgs.description
	});
	const p = typeof promise === "function" ? promise() : promise;
	const rest = {
		...opts,
		id
	};
	p.then((v) => {
		toast(typeof msgs.success === "function" ? msgs.success(v) : msgs.success, {
			...rest,
			tone: "success"
		});
	}, (e) => {
		if (msgs.error === void 0) dismiss(id);
		else toast(typeof msgs.error === "function" ? msgs.error(e) : msgs.error, {
			...rest,
			tone: "danger"
		});
	}).finally(() => msgs.finally?.());
	return id;
};
// ../../packages/tern/dist/ui/Toaster.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Toggle.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
// ../../packages/tern/dist/ui/Tooltip.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
// ../../packages/tern/dist/ui/code.js
var words = (s) => new Set(s.split(" "));
words("abstract as async await break case catch class const continue debugger declare default delete do else enum export extends finally for from function get if implements import in infer instanceof interface keyof let namespace new of private protected public readonly return satisfies set static super switch this throw try type typeof var void while with yield"), words("true false null undefined NaN Infinity");
words("true false null yes no on off ~");
words("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var"), words("true false nil iota"), words("true false null"), words("if then else elif fi for while until do done case esac in function return export local set unset source exit"), words("true false"), words("add all alter and as asc begin between by case check column commit constraint create cross default delete desc distinct drop else end exists foreign from full group having if in index inner insert into is join key left like limit not null offset on or order outer primary references returning right rollback select set table then union unique update using values view when where with"), words("true false null");
// ../../packages/tern/dist/ui/CodeBlock.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/date.js
init_client();
init_sources();
init_tracing();
init_runtime();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/set.js
init_sources();
init_tracing();
init_runtime();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/map.js
init_sources();
init_effects();
init_tracing();
init_runtime();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/url-search-params.js
init_sources();
init_tracing();
init_runtime();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/url.js
init_sources();
init_tracing();
init_runtime();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/events/index.js
init_events();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/reactive-value.js
init_create_subscriber();
// ../../node_modules/.pnpm/svelte@5.63.0/node_modules/svelte/src/reactivity/index-client.js
init_create_subscriber();
// ../../packages/tern/dist/ui/Diff.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/cron.js
init_i18n_svelte();
var space = "\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000";
new RegExp(`[${space}]+`);
new RegExp(`^[${space}]+|[${space}]+$`, "g");
// ../../packages/tern/dist/ui/CronInput.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Duration.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/RelativeTime.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/FileUpload.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/FilterBar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Heatmap.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/KeyValueEditor.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/VirtualList.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
// ../../packages/tern/dist/ui/LogViewer.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/NumberInput.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TagsInput.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/UsageMeter.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Timeline.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/JsonViewer.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/snippet.svelte.js
init_each();
proxy({});
// ../../packages/tern/dist/ui/Snippet.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Terminal.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/TraceWaterfall.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root_7$1());
});
var root_7$1 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		viewBox: "0 0 16 16",
		"aria-hidden": "true",
		class: "svelte-1vwyypz"
	},
	["circle", {
		cx: "8",
		cy: "8",
		r: "6.25"
	}],
	["path", { d: "M8 4.75v3.75M8 11h.01" }]
]], 4);
// ../../packages/tern/dist/ui/Tree.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_router_svelte();
// ../../packages/tern/dist/ui/TimePicker.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/ColorPicker.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Rating.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Kanban.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/Composer.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root$3());
});
var root$3 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		class: "plus-icon svelte-6428yo",
		"aria-hidden": "true",
		viewBox: "0 0 16 16",
		width: "18",
		height: "18",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.6",
		"stroke-linecap": "round"
	},
	["path", { d: "M8 2.5v11M2.5 8h11" }]
]], 4);
// ../../packages/tern/dist/ui/ChatThread.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_index_client();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor) => {
	append($$anchor, root$2());
});
var root$2 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		"aria-hidden": "true",
		viewBox: "0 0 16 16",
		width: "16",
		height: "16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round",
		class: "svelte-1bkytjs"
	},
	["circle", {
		cx: "7",
		cy: "8.5",
		r: "5",
		class: "svelte-1bkytjs"
	}],
	["path", {
		d: "M5.2 9.8c.9 1 2.7 1 3.6 0M5.5 7h0M8.5 7h0M13 1.5v4M11 3.5h4",
		class: "svelte-1bkytjs"
	}]
]], 4);
// ../../packages/tern/dist/ui/NotificationInbox.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
renderer_snippet(renderer, ($$anchor, w = noop) => {
	var svg = root$1();
	template_effect(() => {
		set_attribute(svg, "width", w());
		set_attribute(svg, "height", w());
	});
	append($$anchor, svg);
});
var root$1 = /* @__PURE__ */ from_tree([[
	"svg",
	{
		"aria-hidden": "true",
		viewBox: "0 0 16 16",
		fill: "none",
		stroke: "currentColor",
		"stroke-width": "1.4",
		"stroke-linecap": "round",
		"stroke-linejoin": "round"
	},
	["path", { d: "M4 6.5a4 4 0 0 1 8 0c0 3.5 1.5 4.5 1.5 4.5h-11S4 10 4 6.5zM6.75 13.5a1.4 1.4 0 0 0 2.5 0" }]
]], 4);
// ../../packages/tern/dist/ui/EventCalendar.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/SwipeRow.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/PullToRefresh.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// ../../packages/tern/dist/ui/QRCode.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_i18n_svelte();
// ../../packages/tern/dist/ui/QRScanner.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/SortableList.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_index_client();
init_i18n_svelte();
// ../../packages/tern/dist/ui/MultiCombobox.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
init_attachments$1();
init_i18n_svelte();
// src/photo.js
var photo = "data:image/jpeg;base64,/9j/2wCEAAoHBwgHBgoICAgLCgoLDhgQDg0NDh0VFhEYIx8lJCIfIiEmKzcvJik0KSEiMEExNDk7Pj4+JS5ESUM8SDc9PjsBCgsLDg0OHBAQHDsoIig7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7O//AABEIAWgC0AMBIgACEQEDEQH/xAGiAAABBQEBAQEBAQAAAAAAAAAAAQIDBAUGBwgJCgsQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+gEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoLEQACAQIEBAMEBwUEBAABAncAAQIDEQQFITEGEkFRB2FxEyIygQgUQpGhscEJIzNS8BVictEKFiQ04SXxFxgZGiYnKCkqNTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqCg4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2dri4+Tl5ufo6ery8/T19vf4+fr/2gAMAwEAAhEDEQA/AOfoopa+8uecJS0UtFxiUUtFFxhRiilpXGJS0UUXGFFLRRcoKKKWlcYlFLRRcYUUtFK4woopaLjEopaKLjDFFFLSuMSlooouMKKWjFFxhRRS0rjEpaKKLjCiloouMKKKXFK4xKKWii4wopaKVxhRRS0XKEopcUUXGFFLRSuMSlooouMKKWii4wooxS0rjEpaKKLjCiloouMKKKXFK4xKKWii4wopaKLjEpaKWlcYlFLRii4wopaKVxiUtFFFxhRS0UXKDFFFLSuMSlooouMKKWii4woopaVxiYpaKKLjCiloouMSlopaVxiUuKKKLjCilopXGYdLRRXdc+PCiloouMKMUUuKVxiUtFFFxhRS0UrjCiilouMTFFLiii4woopaVxiUtFFFygopaKLjDFFGKWlcYlLRRRcYUUtGKVxhRiilxRcYlLRRRcYUUtFK4xKWiii4wopaMUXGFFLRSuMSlooouMKKXFFFxhRS4opXGJS0UUXKCiloouMKKKWlcYlLRiii4wopaKVxiUtFLii4xKWijFFxhRS0UXGJS0UtK4xKKWii4wopaMUrjEpaKKLjCiloouMMUUYpaVxiUtGKKLjCiloouUFFFLSuMSlooouMKKKWlcYlLRS0XGJRiloxRcYUUUtK4xKWiii4zEopaK7bnx4lLRS0XGJRiloouMKKWilcYlLRRRcYYopaKLjDFFFLSuMSlooouMKKWii4xKWilpXKExS0UUXGFFLRSuMSlxRS4ouMSlxRRRcYUUtFK4xKWiii4wopaKLjCjFFLSuMSlooouMKKWii4wxRRilpXGJS0UUXGFFLRSuMKKKWi4xKKWii5QUUtFK4xKWiii4woxS0YouMKKKWlcYlLRRRcYYopaKLjCiilpXGJS0UUXGFFLRSuMTFLRS0XGJiiloouMKKWilcYlLiilouMSiloouMKKKWlcoSlopaLjEoxS0UXGFGKKWlcYlLRRRcYUUtFK4zDpaKWu658eJRS0UrjCiilouMSlooouMKKWilcYYooxS0XGJS0UUXGFFLRSuMSlopaLjEpaKKLjCiilpXGJS0UYouUFGKWjFFxhRRS0rjEpaKKLjCilxRSuMKKKWi4xKWiii4wopaKVxhRRilouMSilxRRcYUUUtK4xKWilxRcYlFLRRcYUUUtK4xKWilouUJRS0YouMKKKXFK4xKKWii4wopaKLjDFFGKWlcYlFPjikmcRxIzueiqMk/hWlB4c1OYrmARKwzukYDHHcdf0rCriaNH+JJL1ZSTexl0Vu/8Inf/wDPa3/76b/Cj/hEr/8A57W//fTf4Vyf2rgv+fiK5WYVLWtL4Z1ONwEjSUYzuRwB9OcVmywTQOEmieJiMgOpBx+NdNLFUK38Oafows0R4opcUV0XAKKXFFK4xKWilouMSjFLRii4woopaVxiUtFFFxhRS0UXKCjFFLilcYlLRRRcYUUtFK4woopaLjMPFFLRXbc+PCiilouMSiloouMKKWilcYmKWilouMTFFLRRcYUUUtK4xKXFFLRcYlFLRRcYUUUtK4xKWiii4woxS0UrjCjFFLRcYlFLRRcYUUtFK5QYooxS0XGJRS0UXGFFLRSuMKKKWi4xMUUuKKLjCiilpXGJS0UUXGFGKWjFK4woopaLjEpaKKLjCilopXGFGKKXFFxiUUtFFxhRS0UrlCYpaKsWdnPfXKwQLuY9Seij1PtUznGEXKTskNEcEEtzMsMKF5HOFUd66TTfCyKPM1A7mPSJG4HHc+v09O9a2m6Xb6bCFjUNJj5pSPmb/Ae1Xa+LzDPalVuGH92Pfq/8vzOmNNLcit7aG1iEUESxoOyjr7n1PvUtFFfOSk5O8ndmoUUUUgCmyRRzRmOVFdD1VhkH8KdRQm07oDBv/C9vKm6xPkyDHysxKn+ZB/wrm7q1ns5vJuIzG+M4PcfWvQqr3ljb38JjnjDcYDY+Zfoe1fQYHPK1F8tb3o/iv8yHBPY8/pat6jps2m3HlS8qeUcDhh/j7VUr7SnVhVgpwd0zIKMUtFXcYlLiilouMSiloouMKKWilcYlLRS0XGJRiloouMKKWilcYUUUtFyhMUUtFIZiYoopa7rnx4lFLRSuMKKWii4xKWilouMTFFLRRcYUUUtK4xKWilouMSjFLRSuMKKKWi4xKWiii4wopaKVxhRiilouMSiloouMKKWilcYlLRiii5QUUtFFxhRRS0rjEpaKKLjCilopXGFFFLRcYlLRRRcYUUtGKVxhRRS0XGJRS0UXGFFLRSuMSlooouMKKWii4wopaKVxiUtFFFyh8MEtzMsMKF5HOAorutL02LTbRY1UeYwBlfrub/D0rK8L6aFQ6hJyzZWMYHA7n69R+frXRV8VnmPdWp9Xg/dW/m/+B+Z1UoWV2FFFFfOGwUUUUAFFFFABRRRQAUUUUAQXdpDfW7QTrlT0I6qfUe9cPd2c1jcNBOuGHQjow9R7V39Y/iLThdWhuU/1sCk9B8y9/wAuv5+te7k2PdCr7Kb92X4P+tyJK6ucjS4opa+4uZCUUtFFxhRS0UrjEpaKWi4xKKWii4woopaVxiUtFFFxhRS0UrlBiiilouMw8UUtFdtz48KKKWi4xKWiii4wopaKVxhiiilouMSlooouMKMUtGKVxiUuKKWi4xKKWii4wopcUUrjEpaKKLjCjFLRSuMKKWii4xKWjFFFxhiilxRRcYYoopaVyhKWijFFxhRS0UrjEpaKWi4xKWiii4wopaMUrjEpcUUuKLjEopaKVxhRS0UXGJS0YoouMKKWilcYUUUtFxiUtFFFxhinxRvNKkUYy7sFUepNNxWn4dhM2sxHYGWMF2zjjjg/mRWGIq+xpSqdk2XFXdjsLa3jtbeOCIYSNcD39/rUtFFfmMpOTbe7PQCiiikAUUUUAFFFFABRRRQAUUUUAFIyq6lWUMrDBBGQRS0UAcHfWxtL6a3wcIxC5OSR2/TFV8Vt+KISl/HKEAWSPGR3IPP6EVi1+kYOu62HhUe7X49TnejCilorquAlLRRRcYYopcUUrjCiilouMSlooouMKKWilcYmKWjFLRcYmKWiii4zEoopa7bnx4lLRRRcYUUtFK5QlLRS0XGJS0UUXGFFLRSuMSlxRS0XGJRS0UrjCiilouMSloxRRcYUUtFK4woopaLjEpaKKLjCilxRSuMSlopaLjEpaKKLjCiloxSuMSlopaLlCUUtFFxhRRS0rjEpaKMUXGFFLRSuMKKKWi4xKWiii4wopcUUrjCiilouMSiloouMKKWilcYlbnhT/kJyf9cT/wChLWJitvwr/wAhOT/rif8A0Ja8/M3/ALHU9DWn8aOsooor88O8KKKKACiiigAooooAKKKKACiiigAooooA57xX/wAun/A//Za56uh8Vf8ALr/wP/2Wufr7zKH/ALFD5/mznn8QlLRRXqXEFFLRSuMMUUUtFxiUtFFFxhRS0UrjEpaKWi4xMUUtFK4woopaLjMOloortufHhRiloxRcYlLRRRcYUUtFK5QUUUtFxiUuKKMUXGFGKWilcYUUUtFxiUtGKKLjDFFLiilcYUUUtFxiUUtFK4woopaLjExS0YpaLjExRS0UXGFFFLilcYlLiilxRcYlFLRSuMKKKWi5QlLRRRcYUYpaMUrjCiilouMSilopXGFFLiii4wxRRilouMSilopXGFFLRRcYlLRS0XGJitXw3K0esIoAxKrKc+mM/wBKy8U+GVoJ45lALRsGAPTIOa58TT9tRlT7plxdmmehUU2ORZYklQ5R1DKfUGnV+bNNOzPSCiiigAooooAKKKKACiiigAooooAKKKKAOa8USsbuGHA2rHuB75Jx/QVh1a1G4F3qE0wIKs3ykDGQOB+gqtX6HgqTo4eEH0X/AATlk7sKKWiuq4CYpaMUtFxiYopaKVxhRRS0XGJS0UtFxiUUtFK4wxRRS0XGJS0UYouMxKKKWu258eJS4ooouMKKWilcYUUUtFxiUtFFFxhRilopXGFFFLRcoSilopXGFFLiii4wxRRS0XGJRS0UrjCiilouMSlooouMKKWilcYUUUtFxiUtFGKLjCilopXGFFFLRcYlLRRRcYUUtFK4xKWilouMSilopXKCiloouMSloxRRcYUUtFK4woopaLjEpaKKLjCilopXGFFFLRcZ0/hm+WS1Nk3EkWWXjqpP88n+VblcDa3MlpcpcREb0ORkZBrt7K7jvrVJ4yPmHzAHO09xXxucYN0qvto/DL8/+Cd1Gd1Zk9FFFeGbhRRRQAUUUUAFFFFABRRRQAVm65era2DR9ZJwUUY7dz+Rq/NNHBE0srhEUZJNcZf3smoXJmkAXjCqP4R6e9etlWDdetzy+GP59v8AMzqSsrFailor7W5ziUtFFFxhiilopXGFFFLRcYlLRRRcYUUtFK4woopaLjEpaKKLjCilopXGYdLiijFd1z48KKWilcYUUUtFxiUtFFK4wopaKLjCiiii4wopaKVxhRRilouMTFLRiii5QUUtFK4woopcUXGJS0UUXGFFLRSuMKKKWi4xKWijFFxhRS0YpXGJS0UUXGFFLRSuMKKXFFFxiUtFFFxhRS0UrjCiloouMSloxRRcYUUuKKVyhKWilouMSlxRRii4wopaKVxhRRS0XGJS0UUrjCrWn6hNp1x5kZyp4dD0Yf4+9VqMVFSEakXCaumUm07o7u0u4b23WaFsqeo7g+h96mrhLS6ms7hZoWww6jsR6Gul0/X7e5Gy4KwSe5+VuOue34/rXyGNympRblT96P4r+u5206ylo9zWopFZXUMpDKRkEHIIpa8Y3CiiigAooooAKZNNHBE0srhEUZJNUL3XLS1T926zyHGFRuPxPSucvb6e/lEkxHAwqrwBXq4PK6td3n7sfx+RlOoo7EuqapJqMuBlIVPyJ/U+9UaKWvsKVOFKChBWSOZtt3YlLRRWlwDFFLiilcoKKKWi4xKWiilcYUYpaMUXGJS0UUXGFFLRSuMKKWii4xKXFFGKLjMSjFLRXbc+PEpaKKLjCilopXGGKKWii4xKWiii4wopaKVxhRRS0XGJiloxRSuMMUUtFFxhRRS0XKEpcUUYpXGFFLRRcYlLRS0XGJS0UUrjCjFLRii4xKWiii4wopaKVxhRRS0XGJiloxRRcYUUtFK4woopaLjEpaKKLjDFFLiilcYlLRS0XGJRilopXKCjFLRii4xKWilouMSilopXGFFLRRcYlLiiilcYUUtFFxk9te3Nof3E7oM52g8Z+nStKHxLdKVEsUcigc4ypP49P0rHormq4WhW1nFMuM5R2Zv/APCUf9Of/kX/AOtR/wAJR/05/wDkX/61YFFcv9lYP+T8X/mae2n3NqXxNcFv3UEaLjo5LHP6VnXGoXd0MTXDspGCo4B/AcVXoropYPD0neEEhOcnuxKWilrquSJS0UUrjCiloouMTFLRS0XGJS0UUrjCjFLRRcoSlxRRRcYUUtFK4woopaLjEpaKKLjCjFLRSuMw6Wiiu658eFFLRSuMKKWii4xMUtGKKVxhRS0UXGFFFLRcYlLRRSuMMUUuKKLjCiilouMSiloxSuMKKKXFFxiUtFFFygopaKVxhRRS0XGJS0UYouMKKWilcYUUUtFxiUtGKKVxhRS4oouMSlopaLjEopaKVxhRS0UXGJS0YpaLjEopaKVxhRiloxRcYlLRS4ouMSilopXKCiilouMSloopXGFFLRii4woopaLjEpaKKVxhiilxRRcYUUUtFxiUUtFK4wopaKLjEpaKKLjCilopXGFFFLRcYlLiijFK4wopaKLlBRRS0XGJS0YopXGFFLRRcYUUUtFxmHRS0V23PjwoopaLjExRS0UrjDFFLRRcYlLRS0XGJRS0UrjCiloouMTFLRS0rjEopaKLjCjFFLii4xKXFFFFxhRS0UrlBRRS0XGJRS0UrjCiloouMKKKWi4xKKWilcYYopcUUXGJS0UtFxiUtFFK4woopaLjEpaKKLjCilopXGFGKKWi4xKXFFGKVxhRS0UXGFFFLRcoTFFLRSuMKKKWi4xKWilpXGJRS0UXGGKKKWi4xMUtRfabf/nvH/32KY2oWqMVMwyPQEj9KnmS6i54rdliiqp1O0AJEpOOwU81H/bFv/cl/If41LqR7k+2prqX6MVQ/ti3/uS/kP8AGl/ti3/uS/kP8aPaR7h7en3L1LVD+2Lf+5L+Q/xo/ti3/uS/kP8AGl7SPcft6fcv0VQ/ti2/uS/kP8aP7Ztv7kv5D/Gj2ke4/rFLuaFFUU1e1c4benuy/wCFSf2nZ/8APb/x0/4U+ePcpVqb+0i1RioUvbV1DCeMA+rYP5GpY5Y5c+XIr467WzijmRqpxezHUYpaKdygoopaLlCUUtFK4wxRS0UXGFFFLRcYlFLRSuMxKKKWu658eJRS0UrjDFFLRRcYlLRS0rjEopaMUXGFFFLRcYlLRRSuMKKWii4woopcUXGJRS0UrjCiloouMKKKWi4xKKXFFK4wopaKLjEpaKKLlBRS0UrjCijFLRcYlLRS0rjEopaKLjCiilxRcYlLRRSuMKKWii4woopaLjEoxS0YpXGFFLRRcYUUUtFxiUUEhQSSABySagkv7aPrKGOM4XnNS5Jbg5JbljFFZ76vGMeXEzeu44/xqs+q3LDA2J7qP8azdaKIdaCNmmvJHHjzJFTPTccZrBe6uJCd0znPBAOB+VRVDr9kZvE9kbjajarn97kjsAeagfWIxjy4mb13HH+NZVFZutJmbxE3sX21iYsdsaAdgcmojqd2SSJAM9go4qrRUOpJ9SHVm+pIbmdgQZpCDwQWNR0UVN7mbbe4UUUUhBRRRQAUUUUAFFFFABRRRQAUUUUAFFFFADkkkibdG7IemVOKmj1C7jztnc5/vfN/Oq9FNNrYpSlHZl+PWbtFw2x+erL/AIYqZNdYKN9uC3chsCsqiqU5dzZYiqtpG9HrNo7Ybegx1Zf8M1Yjv7SRcrcIOcfMdv8AOuZoqlVZtHG1Fukddilrko5JIm3RuyHGMqcVZj1S8iCgTFgD0YA5/HrVqqup0Rx0ftI6SisWPXpRnzIEb02kr/jVuPWrR2w2+MY6sv8AhmqU0zojiqUupoUVHFcwT48qVHOM4B5x9KlqrnSmmrow6KprfPn5kUj24qVL2JvvZXjuK6FXg+p8lySRYxRTUkR/uuDxnANPrS6YhMUtFFFxhRS0YouMKMUUuKLjEpaKKVxhRS0UXGJS0UUXGFGKWjFK4woxS0UXGJS0UUXGFFLiilcYYopcUUXGJS0UtK4xKKWii4woopaLlCYpaMUUrjCiloouMKKKXFFxiUuKKMUrjCiloouMKKKWi4xKKR3SMZd1UdMscVXk1K2j6OXIOMKKlyS3DmS3LVGKy5NXbpFEBz1Y54+lVpL+5k6ylRnOF4xWbrRRDqxRuMyopZmCgdycVXk1G2jyPM3EdlGc/j0rDJLEkkknkk0Vm6z6Ih1n0Rpyax1EUX0LH+n/ANeq0mo3MmR5mwHsoxj8etVaKzc5PqZupJ9RWdnYszFie5OaTNFFQQGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGaM0UUAGamhvLmDHlTOoXoucj8ulQ0UDTcXdBRSUUALT0uJU+7IemMHmo6KabWwWLaX7j7yhuO3FTLfxHAYMvrxwKzqK1Vaa6k8iNdJopMbXUk9s8/lUlYlPSWSP7jlec4B4rRYjuieQ2KXFZi3865yVb6j/Cpk1Ecb4/qQf6Vqq8GLlZdoqut9ARksV9iP8KmWWNjhZFJPYMKtTi9mKzHUtFFO4wopaKLjCiloouMSloopXGFFLRRcYUUYpaLjEpaKKVxhRS0UXGFFFLRcYlLRRSuMKKWii4xKWoftlr/AM/MP/fYo+2Wv/PzD/32KnmXcd0TUVWfU7NCQZ1JHZec/wBKrvrUIxsQt67mA/xqXUiuocyNKisZ9YlYEKY0z0I5IqvJfSy/fuDgjBAbAP4CodaIvaI33kjjxvkVc9Nxxmqz6pbLjBZ8/wB1en51iAg9CD9KWodZ9Be0fQ0pNXb/AJZRAc9WOePpVaS/uZOspUZzheMVWoqHOT6kuUmKWLEkkknkk0UlFQSLRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUALRSUUAFFJRTGLRSUUALRSUUALRSUUALRSUUALRSUUAPWWRBhHZR6A4qUXtwAB5nT1AqvRTTa2YrF0alLkZRCO+M1Iupru+aIgeobNZ1FWqk11DlRqjUoCQCHHuQKk+3W3/PX/x01jUU/bSFyo3BcwEA+cnPqwpyzRO21ZUJPYMKwaKr2z7D5ToqK52in7byCx0WKWucppkQfxD8KXt/IDpaK5czjspP1phnc+gqXiV2FzI6uo5Lq3hLCSdFKjJBbn8q5Yux6sabUPE9kLnOhk1mzTG1nkz/AHV6fnioH15Qx2W5ZexLYP8AKsWis3iJsXOzRfW7tlIAjQ+oXkfmagk1O9kXDXDAZz8uF/lVWis3Um+pPMySS4mlXbJM7jOcMxNR0UVN7iCiiikAUUUUAFFFFABSgkHIOKSigBwkcHO4/nThO47g/UVHRTux3ZMLg91B+lOFwvcEVXop8zHzMtiVD/EPxp3WqVKCR0JFVzj5y5RVUSuO+frTxOe6/lVKaK5kT0VGJkPfH1p4IPQg1SaY9BaKSimMWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWikooAWiko6UALRTDKg/iz9KYZx2X86ltIV0TUVWMznuB+FMJJ6kn61LmieZFuiiitDQKKKKACiiigAooooAKKKKACiiigAooooAKKQso6kD8aaZkHcn8KV0hXQ+ioTP/dX86aZnPfH0qXNC50WKaZEH8Q/CqxJPUk0lS6hPOTm4HZSfrTDO57gfSo6KlyZLkxSxPUk/WkooqSQooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKOlFFADxK4/iz9aeLg91/KoaKpSaKUmiyJkPfH1p4IPQ5qnRVKbK52XKKqiRx/Efxp4nPdQfpVKaGponoqMTqeuRThIh/iFVdFXQ6iiimMKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiikLqOrAUALRUZmQep+gppnPZfzqXJC5kTUE4GScVWMrnvj6U0kk5JzUuaJcywZUHfP0phuP7q/nUNFS5slzY8yue+PpTSSTknNJRUttk3uFFFFIQUUUUATC4OOV/WlE645BqCir52VzssCdT6il85P736VWoo52PnZZ85P736Uecn979KrUUc7DnZZ85P736Uecn979KrUUc7DnZZ85P736U3z19DUFFHOw52TG454X9aQzt2AqKilzMXMyQzOT1x+FMLMRgsT+NJRSuxXYUUUUhBRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAUUUUAFFFFABRRRQAoJHQkU4SuP4jTKKd2O5L57+gpftH+z+tQ0U+Zj5mT+evoaUTIe+PwqvRT52PnZZ85P736Uecn979KrUUc7DnZZ85P736Uecn979KrUUc7DnZZ85P736UGZAOufwqtRRzsOdk/nr6Gk+0f7P61DRRzsOdkvnt6Cm+a/wDeplFLmZPMxSSepJ+tJRRUiCiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKACiiigAooooAKKKKAP/Z";
// src/App.svelte
init_renderer();
init_custom_renderer$1();
init_disclose_version();
init_each();
var root = /* @__PURE__ */ from_tree([[
	"button",
	{ class: "svelte-1n46o8q" },
	" "
]]);
var root_1 = /* @__PURE__ */ from_tree([[
	"button",
	null,
	" "
]]);
var root_2 = /* @__PURE__ */ from_tree([[
	"button",
	{ class: "filter svelte-1n46o8q" },
	"Laden"
]]);
var root_3 = /* @__PURE__ */ from_tree([[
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
var root_4 = /* @__PURE__ */ from_tree([[
	"li",
	{ class: "empty svelte-1n46o8q" },
	"Nichts zu tun."
]]);
var root_5 = /* @__PURE__ */ from_tree([[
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
			{
				class: "add svelte-1n46o8q",
				title: "Todo hinzufügen (Return)"
			},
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
var root_6 = /* @__PURE__ */ from_tree([[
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
var root_7 = /* @__PURE__ */ from_tree([[
	"p",
	{ class: "sub svelte-1n46o8q" },
	" "
]]);
var root_8 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "buttons svelte-1n46o8q" },
	[
		"button",
		{ class: "action quiet svelte-1n46o8q" },
		"Berichte löschen"
	]
]]);
var root_9 = /* @__PURE__ */ from_tree([[
	"button",
	{ class: "action quiet svelte-1n46o8q" },
	"Hochladen"
]]);
var root_10 = /* @__PURE__ */ from_tree([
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
var root_11 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "buttons svelte-1n46o8q" },
	[
		"button",
		{ class: "action quiet svelte-1n46o8q" },
		"Pünktlich erlauben"
	]
]]);
var root_12 = /* @__PURE__ */ from_tree([[
	"p",
	{ class: "note token svelte-1n46o8q" },
	" "
]]);
var root_13 = /* @__PURE__ */ from_tree([[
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
var root_14 = /* @__PURE__ */ from_tree([[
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
var root_15 = /* @__PURE__ */ from_tree([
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
var root_16 = /* @__PURE__ */ from_tree([[
	"div",
	{ class: "app svelte-1n46o8q" },
	[
		"div",
		{
			hidden: "",
			"data-native-menu": "Todos"
		},
		[
			"button",
			{
				"data-native-shortcut": "mod+n",
				class: "svelte-1n46o8q"
			},
			"Neues Todo"
		],
		" ",
		,
	],
	" ",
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
		let newField = /* @__PURE__ */ state$1(void 0);
		let pointed = /* @__PURE__ */ state$1("");
		function newTodo() {
			set(tab, "todos");
			get(newField)?.focus();
		}
		user_effect(() => hotkey("/", newTodo));
		user_effect(() => hotkey("mod+k", () => {
			set(status, "⌘K");
			setTimeout(() => set(status, ""), 1500);
		}));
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
		var div = root_16();
		var div_1 = child(div);
		var button = child(div_1);
		each(sibling(button, 2), 19, () => filters, (f) => f.id, ($$anchor, f, i) => {
			var button_1 = root();
			var text_1 = only_child(button_1);
			template_effect(() => {
				set_attribute(button_1, "data-native-shortcut", `mod+${get(i) + 1}`);
				set_text(text_1, `${get(f).label ?? ""} zeigen`);
			});
			event("click", button_1, () => (set(tab, "todos"), set(filter, get(f).id, true)));
			append($$anchor, button_1);
		});
		reset(div_1);
		var header = sibling(div_1, 2);
		var h1 = child(header);
		var text_2 = only_child(h1, true);
		var nav = sibling(h1, 2);
		var button_2 = child(nav);
		var button_3 = sibling(button_2, 2);
		var text_3 = only_child(button_3);
		var button_4 = sibling(button_3, 2);
		var button_5 = sibling(button_4, 2);
		reset(nav);
		reset(header);
		var node_1 = sibling(header, 2);
		var consequent_1 = ($$anchor) => {
			var main = root_5();
			var p_1 = child(main);
			var text_4 = only_child(p_1);
			var div_2 = sibling(p_1, 2);
			var input = child(div_2);
			remove_input_defaults(input);
			bind_this(input, ($$value) => set(newField, $$value), () => get(newField));
			var button_6 = sibling(input, 2);
			reset(div_2);
			var div_3 = sibling(div_2, 2);
			var node_2 = child(div_3);
			each(node_2, 17, () => filters, (f) => f.id, ($$anchor, f) => {
				var button_7 = root_1();
				var text_5 = only_child(button_7, true);
				template_effect(() => {
					set_class(button_7, 0, clsx(["filter", { active: get(filter) === get(f).id }]), "svelte-1n46o8q");
					set_text(text_5, get(f).label);
				});
				event("click", button_7, () => set(filter, get(f).id, true));
				append($$anchor, button_7);
			});
			var node_3 = sibling(node_2, 2);
			var consequent = ($$anchor) => {
				var button_8 = root_2();
				event("click", button_8, load);
				append($$anchor, button_8);
			};
			if_block(node_3, ($$render) => {
				if (remote()) $$render(consequent);
			});
			reset(div_3);
			var ul = sibling(div_3, 2);
			each(ul, 21, () => get(shown), (todo) => todo.id, ($$anchor, todo) => {
				var li = root_3();
				var button_9 = child(li);
				var text_6 = only_child(button_9, true);
				var span = sibling(button_9, 2);
				var text_7 = only_child(span, true);
				var span_1 = sibling(span, 2);
				var button_10 = only_child(span_1);
				var span_2 = sibling(span_1, 2);
				var button_11 = child(span_2);
				var text_8 = only_child(button_11, true);
				reset(span_2);
				var menu = sibling(span_2, 2);
				var button_12 = child(menu);
				var text_9 = only_child(button_12, true);
				var button_13 = sibling(button_12, 2);
				var button_14 = sibling(button_13, 2);
				reset(menu);
				reset(li);
				template_effect(() => {
					set_class(li, 0, clsx({ done: get(todo).done }), "svelte-1n46o8q");
					set_text(text_6, get(todo).done ? "✓" : "");
					set_text(text_7, get(todo).title);
					set_attribute(button_11, "data-native-icon", get(todo).done ? "arrow.uturn.backward" : "checkmark");
					set_text(text_8, get(todo).done ? "Offen" : "Erledigt");
					set_attribute(button_12, "data-native-icon", get(todo).done ? "circle" : "checkmark.circle");
					set_text(text_9, get(todo).done ? "Als offen markieren" : "Erledigt");
				});
				event("pointerenter", li, () => set(pointed, get(todo).title, true));
				event("pointerleave", li, () => get(pointed) === get(todo).title && set(pointed, ""));
				event("click", button_9, () => toggle(get(todo)));
				event("click", button_10, () => remove(get(todo)));
				event("click", button_11, () => toggle(get(todo)));
				event("click", button_12, () => toggle(get(todo)));
				event("click", button_13, () => toTop(get(todo)));
				event("click", button_14, () => remove(get(todo)));
				append($$anchor, li);
			}, ($$anchor) => {
				append($$anchor, root_4());
			});
			reset(ul);
			reset(main);
			template_effect(() => {
				set_text(text_4, `${get(left) ?? ""} offen · ${todos.length ?? ""} insgesamt${get(status) ? ` · ${get(status)}` : ""}${get(pointed) ? ` · zeigt auf ${get(pointed)}` : ""}`);
				set_value(input, get(draft));
			});
			event("refresh", main, refresh);
			event("input", input, (__tern_e) => {
				set(draft, __tern_e.target.value, true);
			});
			event("keydown", input, (e) => e.key === "Enter" && add());
			event("click", button_6, add);
			append($$anchor, main);
		};
		var consequent_2 = ($$anchor) => {
			var main_1 = root_6();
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
			var text_10 = child(label_2);
			var input_1 = sibling(text_10);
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
			var div_4 = sibling(label_5, 2);
			var text_11 = only_child(div_4, true);
			attach(div_4, () => pan(dragged));
			var text_12 = only_child(sibling(div_4, 2));
			reset(main_1);
			template_effect(($0, $1) => {
				set_value(select, get(prio));
				set_value(textarea, get(text));
				set_text(text_10, `Lautstärke ${get(level) ?? ""} `);
				set_value(input_1, get(level));
				set_checked(input_2, get(alerts));
				set_checked(input_3, get(done));
				set_value(input_4, get(due));
				set_class(div_4, 0, clsx(["drag", { moving: get(drag).moving }]), "svelte-1n46o8q");
				set_style(div_4, `left: ${get(drag).x ?? ""}px; top: ${get(drag).y ?? ""}px`);
				set_text(text_11, $0);
				set_text(text_12, `${get(prio) ?? ""} · ${$1 ?? ""} Zeilen · ${get(level) ?? ""} · ${get(alerts) ? "an" : "aus"} · ${get(done) ? "erledigt" : "offen"} · ${get(due) ?? ""}`);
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
			var main_2 = root_13();
			var section = child(main_2);
			var p_3 = sibling(child(section), 2);
			var text_13 = only_child(p_3);
			var node_4 = sibling(p_3, 2);
			each(node_4, 17, () => get(crashReports), (r) => r.id, ($$anchor, r) => {
				var p_4 = root_7();
				var text_14 = only_child(p_4);
				template_effect(() => set_text(text_14, `${get(r).kind ?? ""}: ${get(r).message ?? ""}`));
				append($$anchor, p_4);
			});
			var node_5 = sibling(node_4, 2);
			var consequent_3 = ($$anchor) => {
				var div_5 = root_8();
				event("click", only_child(div_5), clearCrashes);
				append($$anchor, div_5);
			};
			if_block(node_5, ($$render) => {
				if (get(crashReports).length) $$render(consequent_3);
			});
			reset(section);
			var section_1 = sibling(section, 2);
			var p_5 = sibling(child(section_1), 2);
			var text_15 = only_child(p_5, true);
			var div_6 = sibling(p_5, 2);
			var button_16 = child(div_6);
			var button_17 = sibling(button_16, 2);
			var text_16 = only_child(button_17, true);
			reset(div_6);
			reset(section_1);
			var section_2 = sibling(section_1, 2);
			var input_5 = sibling(child(section_2), 2);
			remove_input_defaults(input_5);
			var div_7 = sibling(input_5, 2);
			var button_18 = child(div_7);
			var button_19 = sibling(button_18, 2);
			var text_17 = only_child(sibling(button_19, 2), true);
			reset(div_7);
			reset(section_2);
			var section_3 = sibling(section_2, 2);
			var div_8 = sibling(child(section_3), 2);
			var button_20 = child(div_8);
			var text_18 = only_child(sibling(button_20, 2), true);
			reset(div_8);
			reset(section_3);
			var section_4 = sibling(section_3, 2);
			var input_6 = sibling(child(section_4), 2);
			bind_this(input_6, ($$value) => set(photoInput, $$value), () => get(photoInput));
			var input_7 = sibling(input_6, 2);
			bind_this(input_7, ($$value) => set(cameraInput, $$value), () => get(cameraInput));
			var div_9 = sibling(input_7, 2);
			var button_21 = child(div_9);
			var button_22 = sibling(button_21, 2);
			reset(div_9);
			var node_6 = sibling(div_9, 2);
			var consequent_5 = ($$anchor) => {
				var fragment = root_10();
				var img = first_child(fragment);
				var p_6 = sibling(img, 2);
				var text_19 = only_child(p_6);
				var node_7 = sibling(p_6, 2);
				var consequent_4 = ($$anchor) => {
					var button_23 = root_9();
					event("click", button_23, send);
					append($$anchor, button_23);
				};
				if_block(node_7, ($$render) => {
					if (upload()) $$render(consequent_4);
				});
				template_effect(() => {
					set_attribute(img, "src", get(photo$1).url);
					set_attribute(img, "alt", get(photo$1).name);
					set_text(text_19, `${get(photo$1).name ?? ""} · ${get(photo$1).kb ?? ""} KB${get(uploadNote) ? ` · ${get(uploadNote)}` : ""}`);
				});
				append($$anchor, fragment);
			};
			if_block(node_6, ($$render) => {
				if (get(photo$1)) $$render(consequent_5);
			});
			reset(section_4);
			var section_5 = sibling(section_4, 2);
			var div_10 = sibling(child(section_5), 2);
			var span_5 = child(div_10);
			var text_20 = only_child(span_5, true);
			var button_24 = sibling(span_5, 2);
			var button_25 = sibling(button_24, 2);
			reset(div_10);
			reset(section_5);
			var section_6 = sibling(section_5, 2);
			var div_11 = sibling(child(section_6), 2);
			var input_8 = child(div_11);
			remove_input_defaults(input_8);
			reset(div_11);
			var div_12 = sibling(div_11, 2);
			var button_26 = child(div_12);
			var button_27 = sibling(button_26, 2);
			var button_28 = sibling(button_27, 2);
			reset(div_12);
			var text_21 = only_child(sibling(div_12, 2));
			reset(section_6);
			var section_7 = sibling(section_6, 2);
			var div_13 = sibling(child(section_7), 2);
			var button_29 = only_child(div_13);
			var text_22 = only_child(sibling(div_13, 2), true);
			reset(section_7);
			var section_8 = sibling(section_7, 2);
			var p_9 = sibling(child(section_8), 2);
			var text_23 = only_child(p_9);
			var div_14 = sibling(p_9, 2);
			var button_30 = child(div_14);
			var button_31 = sibling(button_30, 2);
			var button_32 = sibling(button_31, 2);
			var button_33 = sibling(button_32, 2);
			reset(div_14);
			var div_15 = sibling(div_14, 2);
			var button_34 = child(div_15);
			var button_35 = sibling(button_34, 2);
			reset(div_15);
			var div_16 = sibling(div_15, 2);
			var button_36 = child(div_16);
			var button_37 = sibling(button_36, 2);
			reset(div_16);
			var node_8 = sibling(div_16, 2);
			var consequent_6 = ($$anchor) => {
				var div_17 = root_11();
				event("click", only_child(div_17), allowExact);
				append($$anchor, div_17);
			};
			if_block(node_8, ($$render) => {
				if (get(exact) === false && notifications.available) $$render(consequent_6);
			});
			var div_18 = sibling(node_8, 2);
			var button_39 = only_child(div_18);
			var node_9 = sibling(div_18, 2);
			var consequent_7 = ($$anchor) => {
				var p_10 = root_12();
				var text_24 = only_child(p_10, true);
				template_effect(() => set_text(text_24, get(token)));
				append($$anchor, p_10);
			};
			if_block(node_9, ($$render) => {
				if (get(token)) $$render(consequent_7);
			});
			var text_25 = only_child(sibling(node_9, 2), true);
			reset(section_8);
			var section_9 = sibling(section_8, 2);
			var div_19 = sibling(child(section_9), 2);
			var span_6 = child(div_19);
			var text_26 = only_child(span_6, true);
			var button_40 = sibling(span_6, 2);
			reset(div_19);
			var text_27 = only_child(sibling(div_19, 2), true);
			reset(section_9);
			var text_28 = only_child(sibling(section_9, 2));
			reset(main_2);
			template_effect(($0) => {
				set_text(text_13, `${get(crashReports).length ?? ""} gespeichert`);
				set_text(text_15, get(where) || "–");
				set_text(text_16, get(watchId) === null ? "Verfolgen" : "Stopp");
				set_value(input_5, get(clip));
				set_text(text_17, get(clipNote));
				set_attribute(button_20, "disabled", $0);
				set_text(text_18, get(shareNote));
				set_text(text_20, get(count));
				set_value(input_8, get(secret));
				set_text(text_21, `${get(secretNote) ?? ""}${get(lastChange) ? ` · Ereignis: ${get(lastChange)}` : ""}`);
				set_text(text_22, get(randomNote));
				set_text(text_23, `Berechtigung: ${{
					granted: "erlaubt",
					denied: "abgelehnt",
					default: "nicht gefragt",
					unsupported: "nicht verfügbar"
				}[get(permission)] ?? ""}${get(exact) === null ? "" : get(exact) ? " · pünktlich" : " · ungefähr pünktlich"}`);
				set_attribute(button_30, "disabled", get(permission) !== "default");
				set_attribute(button_31, "disabled", get(permission) !== "granted");
				set_attribute(button_32, "disabled", get(permission) !== "granted");
				set_attribute(button_33, "disabled", get(permission) !== "granted");
				set_attribute(button_34, "disabled", get(permission) !== "granted");
				set_attribute(button_35, "disabled", get(permission) !== "granted");
				set_attribute(button_36, "disabled", get(permission) !== "granted");
				set_attribute(button_37, "disabled", get(permission) !== "granted" || get(badge) === 0);
				set_text(text_25, get(notifyNote));
				set_text(text_26, get(powerText));
				set_text(text_27, get(powerNote) || `Modul battery · ${get(powerEvents)} Ereignisse`);
				set_text(text_28, `${navigator.language ?? ""} · ${get(online) ? "online" : "offline"} · Bewegung ${reduced ? "reduziert" : "normal"}`);
			}, [() => !navigator.canShare?.(shareData)]);
			event("click", button_16, locate);
			event("click", button_17, follow);
			event("input", input_5, (__tern_e) => {
				set(clip, __tern_e.target.value, true);
			});
			event("click", button_18, copy);
			event("click", button_19, paste);
			event("click", button_20, shareIt);
			event("change", input_6, picked);
			event("change", input_7, picked);
			event("click", button_21, () => get(photoInput).click());
			event("click", button_22, () => get(cameraInput).click());
			event("click", button_24, () => bump(1));
			event("click", button_25, () => bump(0));
			event("input", input_8, (__tern_e) => {
				set(secret, __tern_e.target.value, true);
			});
			event("click", button_26, () => secure("set"));
			event("click", button_27, () => secure("get"));
			event("click", button_28, () => secure("remove"));
			event("click", button_29, random);
			event("click", button_30, allow);
			event("click", button_31, notifyNow);
			event("click", button_32, () => notifyLater(5));
			event("click", button_33, () => notifyLater(120));
			event("click", button_34, notifyActions);
			event("click", button_35, notifyImage);
			event("click", button_36, () => setBadge(get(badge) + 1));
			event("click", button_37, () => setBadge(0));
			event("click", button_39, subscribe);
			event("click", button_40, readPower);
			append($$anchor, main_2);
		};
		var alternate = ($$anchor) => {
			var fragment_1 = root_15();
			var div_20 = first_child(fragment_1);
			var input_9 = child(div_20);
			remove_input_defaults(input_9);
			var text_29 = only_child(sibling(input_9, 2));
			reset(div_20);
			var main_3 = sibling(div_20, 2);
			each(main_3, 21, () => rows, (row) => row.id, ($$anchor, row, $$index_4) => {
				var div_21 = root_14();
				var input_10 = child(div_21);
				remove_input_defaults(input_10);
				var span_8 = sibling(input_10, 2);
				var text_30 = only_child(span_8, true);
				var text_31 = only_child(sibling(span_8, 2));
				reset(div_21);
				template_effect(() => {
					set_class(div_21, 0, clsx(["row", { ticked: get(row).done }]), "svelte-1n46o8q");
					set_checked(input_10, get(row).done);
					set_text(text_30, get(row).title);
					set_text(text_31, `#${get(row).id ?? ""}`);
				});
				event("change", input_10, (__tern_e) => {
					get(row).done = __tern_e.target.checked;
				});
				append($$anchor, div_21);
			});
			reset(main_3);
			template_effect(() => {
				set_value(input_9, get(note));
				set_text(text_29, `${get(note).length ?? ""} Zeichen · ${get(ticked) ?? ""} ✓`);
			});
			event("input", input_9, (__tern_e) => {
				set(note, __tern_e.target.value, true);
			});
			append($$anchor, fragment_1);
		};
		if_block(node_1, ($$render) => {
			if (get(tab) === "todos") $$render(consequent_1);
			else if (get(tab) === "form") $$render(consequent_2, 1);
			else if (get(tab) === "device") $$render(consequent_8, 2);
			else $$render(alternate, -1);
		});
		reset(div);
		template_effect(() => {
			set_text(text_2, get(tab) === "todos" ? "Todos" : get(tab) === "rows" ? "Liste" : get(tab) === "device" ? "Gerät" : "Formular");
			set_class(button_2, 0, clsx(["tab", { active: get(tab) === "todos" }]), "svelte-1n46o8q");
			set_class(button_3, 0, clsx(["tab", { active: get(tab) === "rows" }]), "svelte-1n46o8q");
			set_text(text_3, `${rows.length ?? ""} Zeilen`);
			set_class(button_4, 0, clsx(["tab", { active: get(tab) === "form" }]), "svelte-1n46o8q");
			set_class(button_5, 0, clsx(["tab", { active: get(tab) === "device" }]), "svelte-1n46o8q");
		});
		event("click", button, newTodo);
		event("click", button_2, () => set(tab, "todos"));
		event("click", button_3, () => set(tab, "rows"));
		event("click", button_4, () => set(tab, "form"));
		event("click", button_5, () => set(tab, "device"));
		append($$anchor, div);
		pop();
	} finally {
		pop_renderer($$previous_renderer);
	}
}
// src/native.js
createNativeApp(App);
