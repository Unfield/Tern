// Array methods called on a Proxy of an array, as Svelte's client runtime
// does with $state arrays: they must take the spec's generic steps.
const results = {};
for (const [name, run] of Object.entries({
	push: (a) => a.push(4, 5),
	pop: (a) => a.pop(),
	shift: (a) => a.shift(),
	unshift: (a) => a.unshift(0),
	splice: (a) => a.splice(1, 1, 'x'),
	reverse: (a) => (a.reverse(), 'ok'),
	sort: (a) => (a.sort((x, y) => y - x), 'ok'),
	fill: (a) => (a.fill(7, 1), 'ok'),
})) {
	const a = new Proxy([1, 2, 3], {});
	try {
		const r = run(a);
		results[name] = [r, [...a]];
	} catch (e) {
		results[name] = String(e);
	}
}
globalThis.out = results;
