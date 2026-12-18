// flat, flatMap, concat, Array.from, spread and JSON.stringify of
// Proxies of arrays, as Svelte's deep $state arrays are: a proxy whose
// target is an array is an array (the spec's IsArray), so flatMap
// flattens `docs.flatMap((d) => d.tags)`.
const out = [];
const name = (f) => {
	try {
		return JSON.stringify(f());
	} catch (e) {
		return e.name;
	}
};
// The shape of Svelte's $state proxy: a get trap that reads the target.
const state = (a) =>
	new Proxy(a, {
		get(t, p, r) {
			return Reflect.get(t, p, r);
		},
		has(t, p) {
			return p in t;
		},
		ownKeys(t) {
			return Reflect.ownKeys(t);
		},
	});
for (const wrap of [(a) => new Proxy(a, {}), state]) {
	const docs = wrap([{ tags: wrap([]) }, { tags: wrap(['a', 'b']) }, { tags: wrap([wrap(['c'])]) }]);
	out.push(docs.flatMap((d) => d.tags).length, JSON.stringify(docs.flatMap((d) => d.tags)));
	out.push(JSON.stringify(wrap([wrap([1, wrap([2])]), 3]).flat()), JSON.stringify(wrap([wrap([1, wrap([2])]), 3]).flat(Infinity)));
	out.push(JSON.stringify([0].concat(wrap([1, 2]), wrap([]))), JSON.stringify(wrap([1]).concat(wrap([2]))));
	out.push(JSON.stringify(Array.from(wrap([1, 2]))), JSON.stringify([...wrap([3, 4])]), JSON.stringify(Array.of(...wrap([5]))));
	out.push(JSON.stringify({ a: wrap([1, wrap([2])]) }), Array.isArray(wrap(wrap([]))), Array.isArray(wrap({})));
	out.push(
		JSON.stringify(Array.prototype.map.call(wrap([1, 2]), (x) => x * 2)),
		JSON.stringify(wrap([3, 1, 2]).toSorted()),
		wrap([1, 2]).join('-'),
		JSON.stringify(wrap([1, 2, 3]).filter((x) => x > 1)),
		JSON.stringify(wrap([1, 2, 3]).slice(1)),
		JSON.stringify(wrap([1, 2]).toReversed()),
		JSON.stringify(wrap([wrap([1])]).flatMap((x) => x)),
		String(wrap([1, 2])),
		Object.prototype.toString.call(wrap([])),
	);
	const s = [1];
	s[Symbol.isConcatSpreadable] = false;
	out.push(JSON.stringify([0].concat(s).length), JSON.stringify([0].concat(wrap({ length: 1, 0: 'x', [Symbol.isConcatSpreadable]: true }))));
}
const { proxy, revoke } = Proxy.revocable([], {});
revoke();
out.push(name(() => Array.isArray(proxy)), name(() => [].concat(proxy)), name(() => [proxy].flat()));
globalThis.out = out;
