// A Proxy of an array is an array to Array.isArray (and concat), as
// Svelte's $state arrays are: Tern's progressive {#each} slices them.
const log = [];
log.push(Array.isArray(new Proxy([], {})), Array.isArray(new Proxy({}, {})), [0].concat(new Proxy([1, 2], {})));
function inner(node, flags, get) {
	log.push(['inner', node, flags]);
	const a = get();
	log.push(Array.isArray(a), a.length, a.slice(0, 3).length);
}
const EACH_IS_CONTROLLED = 4;
const EACH_IS_ANIMATED = 8;
function inSelect(node, controlled) {
	const tag = (controlled ? node : node?.parent)?.tag;
	return tag === 'select' || tag === 'optgroup' || tag === 'datalist';
}
function wrap(node, flags, getCollection) {
	const run = inner;
	if ((flags & EACH_IS_ANIMATED) !== 0 || inSelect(node, (flags & EACH_IS_CONTROLLED) !== 0)) {
		log.push('plain');
		run(node, flags, getCollection);
		return;
	}
	let shown = 40;
	let whole = false;
	let armed = false;
	const view = () => {
		const c = getCollection();
		if (whole) return c;
		if (!Array.isArray(c)) {
			whole = true;
			log.push('not array');
			return c;
		}
		const n = shown;
		if (c.length <= (n === 40 ? 80 : n)) {
			whole = true;
			log.push('short');
			return c;
		}
		if (!armed) armed = true;
		return c.slice(0, n);
	};
	run(node, flags, view);
	log.push(whole, armed);
}
const rows = new Proxy(Array.from({ length: 1000 }, (_, i) => ({ id: i })), {
	get(t, p, r) {
		return Reflect.get(t, p, r);
	},
});
wrap({ tag: 'main' }, 21, () => rows);
globalThis.out = log;
