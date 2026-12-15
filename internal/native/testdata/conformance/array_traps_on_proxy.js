// Array methods on a Proxy of an array touch only what the spec says,
// in its order: each trap the method runs is logged.
const results = {};
for (const [name, run] of Object.entries({
	push: (a) => a.push(9),
	pop: (a) => a.pop(),
	shift: (a) => a.shift(),
	unshift: (a) => a.unshift(0),
	spliceDel: (a) => a.splice(1, 1),
	spliceIns: (a) => a.splice(1, 0, 'x', 'y'),
	spliceRep: (a) => a.splice(-2, 1, 'z'),
	spliceAll: (a) => a.splice(1),
	indexOf: (a) => a.indexOf(2),
	indexOfMiss: (a) => a.indexOf(7, -2),
	lastIndexOf: (a) => a.lastIndexOf(1),
	includes: (a) => a.includes(3),
	find: (a) => a.find((x) => x > 1),
	findIndex: (a) => a.findIndex((x) => x > 5),
	findLast: (a) => a.findLast((x) => x < 3),
	findLastIndex: (a) => a.findLastIndex((x) => x === 1),
	some: (a) => a.some((x) => x === 2),
	every: (a) => a.every((x) => x < 3),
})) {
	const log = [];
	const target = [1, 2, , 3];
	const a = new Proxy(target, {
		get(t, p, r) {
			if (typeof p === 'string') log.push('get ' + p);
			return Reflect.get(t, p, r);
		},
		set(t, p, v, r) {
			log.push('set ' + p + '=' + String(v));
			return Reflect.set(t, p, v, r);
		},
		has(t, p) {
			log.push('has ' + String(p));
			return Reflect.has(t, p);
		},
		deleteProperty(t, p) {
			log.push('delete ' + p);
			return Reflect.deleteProperty(t, p);
		},
	});
	let r;
	try {
		r = run(a);
	} catch (e) {
		r = String(e);
	}
	results[name] = [r, Object.keys(target), target.length, log];
}
globalThis.out = results;
