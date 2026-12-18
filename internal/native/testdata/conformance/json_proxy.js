// JSON.stringify of a Proxy of an array, as Svelte's $state arrays are:
// an array (the spec's IsArray sees through proxies), through its traps.
const results = {};
results.plain = JSON.stringify(new Proxy([1, 2], {}));
const h = {
	get(t, k, r) {
		return Reflect.get(t, k, r);
	},
	has(t, k) {
		return k in t;
	},
	ownKeys(t) {
		return Reflect.ownKeys(t);
	},
	getOwnPropertyDescriptor(t, k) {
		return Reflect.getOwnPropertyDescriptor(t, k);
	},
};
results.trapped = JSON.stringify(new Proxy([{ id: 1 }, undefined, () => 1], h));
results.nested = JSON.stringify({ a: new Proxy([1], h) }, null, 2);
results.empty = JSON.stringify(new Proxy([], h));
results.parsed = Array.isArray(JSON.parse(JSON.stringify(new Proxy([3], h))));
globalThis.out = results;
