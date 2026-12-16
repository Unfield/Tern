// Calls: exceptions through calls, recursion, generators resumed at
// another depth than they were left, arguments objects, and the engine's
// shortcuts for calls (direct calls to known functions, built-in methods
// called without lookup), each with what must turn them off.
export {}; // an ES module, strict, as the compiler sees it
const out = {};

// Exceptions thrown through many calls, caught, many times: nothing is
// left behind, the catching function's arguments are intact.
function thrower(x) {
	throw new Error('no ' + x);
}
function through(n, x) {
	return n > 0 ? through(n - 1, x) : thrower(x);
}
function catcher(a, b) {
	let caught = 0;
	for (let i = 0; i < 20000; i++) {
		try {
			through(5, a);
		} catch (e) {
			caught++;
		}
	}
	return [caught, a, b];
}
out.caught = catcher('a', 'b');

// Finally blocks see their function's arguments after a throw, and a
// finally's return replaces the exception.
function fin(a) {
	try {
		through(3, a);
	} finally {
		// eslint-disable-next-line no-unsafe-finally
		return 'finally ' + a;
	}
}
out.finally = [fin('x'), fin('y')];

// Recursion: deep, and past the limit (a RangeError, caught), then deep
// again.
function depth(n) {
	return n === 0 ? 0 : 1 + depth(n - 1);
}
let overflow;
function forever(n) {
	return forever(n + 1) + 1;
}
try {
	forever(0);
} catch (e) {
	overflow = e instanceof RangeError;
}
out.recursion = [depth(5000), overflow, depth(5000)];

// A generator left inside a try block and resumed deeper in the stack,
// where it throws and catches: the frames between are untouched.
function* gen() {
	try {
		yield 1;
		throw new Error('in gen');
	} catch (e) {
		yield 'caught ' + e.message;
	}
	try {
		yield 2;
		thrower('gen');
	} finally {
		// eslint-disable-next-line no-unsafe-finally
		yield 'finally';
	}
}
function resumeAt(n, it, a, b) {
	if (n > 0) return resumeAt(n - 1, it, a, b);
	const r = it.next().value;
	return [r, a, b];
}
const it = gen();
it.next();
out.generator = [resumeAt(40, it, 'a', 'b'), resumeAt(3, it, 'c', 'd'), resumeAt(70, it, 'e', 'f')];
try {
	resumeAt(10, it, 'g', 'h');
} catch (e) {
	out.generatorThrew = e.message;
}

// Async functions resumed by the job queue, throwing after an await.
async function later(a) {
	await null;
	through(3, a);
}
out.async = [];
later('p').catch((e) => out.async.push(e.message));
later('q').catch((e) => out.async.push(e.message));

// arguments objects.
function args() {
	return [arguments.length, Array.prototype.slice.call(arguments)];
}
function argsKept(a) {
	const kept = arguments;
	through(0, 'x').catch?.(() => {});
	return kept;
}
function argsLater(a, b) {
	const kept = (function () {
		return arguments;
	})(a, b, 'c');
	depth(100);
	return [kept[0], kept[1], kept[2], kept.length];
}
let keptArgs;
try {
	argsKept(1, 2);
} catch (e) {
	keptArgs = e.message;
}
out.arguments = [args(), args(1, 2, 3), args.apply(null, [4, 5]), argsLater('a', 'b'), keptArgs];

// Direct calls: functions declared at the top level and never assigned.
out.hoisted = hoisted(2);
function hoisted(a, b) {
	return [a, b, this === undefined];
}
function whatThis() {
	return this === undefined ? 'undefined' : this.tag;
}
function withDefault(a, b = 'dflt') {
	return [a, b];
}
function withRest(a, ...more) {
	return [a, more.length];
}
function withPattern({ x }, [y]) {
	return [x, y];
}
function usesArgs(a) {
	return [a, arguments.length];
}
function readsArrowArgs(a) {
	return (() => arguments.length)();
}
function swapped() {
	return 'before';
}
const swappedFirst = swapped();
swapped = function () {
	return 'after';
};
function bumped() {
	return 1;
}
function inner() {
	const hoisted = () => 'shadowed';
	return hoisted();
}
let counter = 0;
function count(n) {
	counter += n;
	return counter;
}
const asValue = hoisted;
out.direct = [
	hoisted(1, 2, 3),
	hoisted(),
	whatThis(),
	whatThis.call({ tag: 'obj' }),
	whatThis.apply({ tag: 'applied' }),
	{ tag: 'method', whatThis }.whatThis(),
	withDefault(1),
	withRest(1, 2, 3),
	withPattern({ x: 'x' }, ['y']),
	usesArgs(1, 2, 3),
	readsArrowArgs(1, 2),
	swappedFirst,
	swapped(),
	inner(),
	asValue(7),
	[hoisted.name, hoisted.length, typeof hoisted],
	count(1) + count(2) + count(3),
	[1, 2, 3].map(count),
	new hoisted(5) instanceof hoisted,
	count(...[10]),
];
out.direct.push(bumped());
bumped++;
out.direct.push(typeof bumped);
// Arguments are evaluated in order, before the call, also around calls
// that change what they read.
let seq = 0;
function next() {
	return ++seq;
}
function three(a, b, c) {
	return [a, b, c];
}
out.order = [three(seq, next(), seq), three(next(), seq, next())];

// Built-in methods called without a call: arrays, Map and Set, and what
// must turn that off.
const arr = [1, 2, NaN, 'x', undefined];
const holes = [1, , 3];
out.arrays = [
	arr.includes(2), arr.includes(NaN), arr.includes('y'), arr.includes(undefined), arr.includes(1, 1), arr.includes(1, -5),
	arr.indexOf(2), arr.indexOf(NaN), arr.indexOf('x', -2), arr.indexOf(1, 1),
	holes.includes(undefined), holes.indexOf(undefined), [].includes(), [undefined].includes(),
];
const pushed = [];
out.push = [pushed.push(1), pushed.push(), pushed.push(2, 3), pushed.slice()];
const spliced = [0, 1, 2, 3, 4, 5];
out.splice = [spliced.splice(1, 2), spliced.splice(-1), spliced.splice(1, 0, 'a', 'b'), spliced.splice(), spliced.splice(2), spliced.slice()];
try {
	Object.freeze([1]).push(2);
} catch (e) {
	out.frozenPush = e instanceof TypeError;
}
const m = new Map([[1, 'one']]);
const key = {};
const s = new Set();
out.collections = [
	m.get(1), m.get(2), m.set(key, 'obj') === m, m.get(key), m.has(key), m.has({}), m.delete(key), m.delete(key), m.size,
	m.set(-0, 'zero').get(0), m.set(NaN, 'nan').get(NaN),
	s.add(1) === s, s.add(key).has(key), s.has(2), s.delete(1), s.delete(1), s.size,
	Map.prototype.get.call(m, 1), Set.prototype.has.call(s, key), [].includes.call('abc', 'b'), Array.prototype.indexOf.call({ length: 2, 0: 'a', 1: 'b' }, 'b'),
];
// The same call site sees an array, an array-like and a proxy.
const kinds = [[1, 2], { 0: 1, length: 1, includes: Array.prototype.includes, indexOf: Array.prototype.indexOf }, new Proxy([1, 2], {}), Object.create(Array.prototype)];
out.mixedSites = kinds.map((k) => [k.includes(1), k.indexOf(2)]);
const weak = new WeakMap([[key, 'weak']]);
out.weak = [weak.get(key), weak.has({}), new WeakSet([key]).has(key)];
try {
	Map.prototype.get.call(weak, key);
} catch (e) {
	out.weakReceiver = e instanceof TypeError;
}
try {
	Object.create(Map.prototype).get(1);
} catch (e) {
	out.noSlot = e instanceof TypeError;
}
try {
	new Proxy(new Map(), {}).get(1);
} catch (e) {
	out.mapProxy = e instanceof TypeError;
}
// Subclasses, with and without their own methods.
class Stack extends Array {
	push(x) {
		return super.push('<' + x + '>');
	}
}
class Plain extends Array {}
class Counting extends Map {
	get(k) {
		Counting.reads = (Counting.reads || 0) + 1;
		return super.get(k);
	}
}
const st = new Stack();
st.push(1);
const pl = new Plain();
pl.push(1);
const cm = new Counting([[1, 'a']]);
out.subclasses = [st.slice(), st.includes('<1>'), pl.includes(1), pl.indexOf(1), cm.get(1), cm.get(1), Counting.reads, cm.has(1)];
// A method replaced on the prototype mid-loop, then restored, and an
// own method on one array.
const log = [];
const origIncludes = Array.prototype.includes;
const origSet = Map.prototype.set;
const sites = [];
const mm = new Map();
for (let i = 0; i < 6; i++) {
	if (i === 2) {
		Array.prototype.includes = function (x) {
			log.push('replaced includes ' + x);
			return 'replaced';
		};
		Map.prototype.set = function (k, v) {
			log.push('replaced set ' + k);
			return origSet.call(this, k, v * 10);
		};
	}
	if (i === 4) {
		Array.prototype.includes = origIncludes;
		Map.prototype.set = origSet;
	}
	sites.push([1, 2].includes(i));
	mm.set(i, i);
}
const own = [1];
own.push = function (x) {
	log.push('own push ' + x);
	return 0;
};
sites.push(own.push(5), own.length);
// A getter in place of the method. (Node runs every case in one realm:
// Set.prototype.has is put back.)
const origHas = Object.getOwnPropertyDescriptor(Set.prototype, 'has');
Object.defineProperty(Set.prototype, 'has', {
	configurable: true,
	get() {
		log.push('getter');
		return () => 'from getter';
	},
});
sites.push(new Set([1]).has(1));
delete Set.prototype.has;
try {
	new Set().has(1);
} catch (e) {
	sites.push('deleted ' + (e instanceof TypeError));
}
Object.defineProperty(Set.prototype, 'has', origHas);
sites.push(new Set([2]).has(2));
out.replaced = [sites, [...mm], log];

// Property caches: one site, objects of many shapes. The property in
// the same slot, after other properties; a getter, a read-only and a
// deleted one in that slot; a prototype default read from many shapes,
// shadowed by an own property on one.
function makeNode(kind) {
	const n = { kind, first: null, next: null };
	if (kind % 2) n.text = 't' + kind;
	if (kind % 3 === 0) n.listeners = { click: kind };
	if (kind % 4 === 0) n.value = 'v' + kind;
	if (kind === 5) Object.defineProperty(n, 'extra', { get: () => 'getter', enumerable: true });
	return n;
}
const shapes = [];
for (let k = 0; k < 12; k++) shapes.push(makeNode(k));
const getterFirst = {};
Object.defineProperty(getterFirst, 'kind', { get: () => 'kind getter' });
const readOnly = { kind: 'ro' };
Object.defineProperty(readOnly, 'first', { value: 'fixed', writable: false });
const deleted = { kind: 'del', first: 1, next: 2 };
delete deleted.first;
const frozen = Object.freeze({ kind: 'frozen', first: 0, next: 0 });
const all = [...shapes, getterFirst, readOnly, deleted, frozen];
const reads = [];
for (let round = 0; round < 3; round++) {
	for (const n of all) {
		reads.push(n.kind, n.first);
		try {
			n.first = round;
		} catch (e) {
			reads.push(e.constructor.name);
		}
	}
}
out.polymorphic = [reads.length, reads.slice(-40), all.map((n) => n.first)];
class Base {}
Base.prototype.gone = false;
Base.prototype.listeners = null;
const kinds2 = [];
for (let k = 0; k < 8; k++) {
	const b = new Base();
	for (let j = 0; j < k; j++) b['p' + j] = j;
	if (k === 6) b.gone = 'own';
	kinds2.push(b);
}
const protoReads = [];
for (let round = 0; round < 3; round++) {
	if (round === 2) Base.prototype.gone = 'changed';
	for (const b of kinds2) protoReads.push(b.gone, b.listeners);
}
out.protoDefaults = protoReads;
// Object.prototype and Function.prototype are cached now: changes to
// them are seen.
const plain = { a: 1 };
const absent = [];
for (let i = 0; i < 4; i++) {
	if (i === 2) Object.prototype.lateProp = 'late';
	absent.push(plain.lateProp, plain.hasOwnProperty('a'));
}
delete Object.prototype.lateProp;
absent.push(plain.lateProp, plain.hasOwnProperty('a'));
function addOne(x) {
	return x + 1;
}
const callResults = [];
const origCall = Function.prototype.call;
for (let i = 0; i < 4; i++) {
	if (i === 2) {
		Function.prototype.call = function (t, x) {
			return 'patched ' + x;
		};
	}
	callResults.push(addOne.call(null, i));
}
Function.prototype.call = origCall;
callResults.push(addOne.call(null, 9));
const origTrim = String.prototype.trim;
const strs = [];
for (let i = 0; i < 3; i++) {
	if (i === 1) String.prototype.trim = () => 'own trim';
	if (i === 2) String.prototype.trim = origTrim;
	strs.push(' x '.trim(), 'abc'.split('').length);
}
out.builtinsCached = [absent, callResults, strs, [1, 2].includes.call([3], 3), [...'ab'], [...new Set([1])]];

globalThis.out = out;
