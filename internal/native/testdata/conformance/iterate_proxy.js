// Iterating a Proxy of an array, as Svelte's {#each} does with a $state
// array: each step reads the length and one element, as the spec says,
// not the whole array again.
const reads = [];
const p = new Proxy(['a', 'b', 'c'], {
	get(t, k, r) {
		if (typeof k === 'string') reads.push(k);
		return Reflect.get(t, k, r);
	},
});
const seen = [];
for (const v of p) seen.push(v);
globalThis.out = { seen, reads, spread: [...p].join(''), holes: [...new Proxy([1, , 3], {})] };
