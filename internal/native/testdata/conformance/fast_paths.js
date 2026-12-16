// The engine's fast paths: comparisons with literals, bitwise operators on
// int32s, %, ++, typeof as a value, object literals of one shape, property
// descriptors, inline caches that see two shapes, methods on prototypes,
// fn.call, proxies through property access, built-in iterators, and Map
// and Set storage.
const out = {};

// Comparisons with literals, either side.
const vals = [undefined, null, 0, -0, 1, NaN, '', '0', 'a', true, false, 0n, 1n, {}, [], () => 1, Symbol('s')];
out.eq = vals.map((v) => [
	v === null, v !== null, null === v, v === undefined, v !== void 0, undefined == v, v != null,
	v === 0, 0 === v, v !== 1, v === -1, v === 'a', 'a' !== v, v === '', v === true, false === v,
	typeof v === 'object', typeof v !== 'function', 'number' === typeof v, typeof v === 'bigint',
]);
let undef;
out.typeofGlobal = [typeof notDeclaredAnywhere === 'undefined', typeof globalThis === 'object'];
const kinds = vals.map((v) => typeof v);
const t = typeof kinds;
out.typeofValue = [kinds, t, t === 'object', typeof undef];

// Bitwise operators: int32s, values out of range, -0, NaN, strings, BigInts.
const nums = [0, -0, 1, 2, 3, -1, 255, 1 << 30, 2 ** 31, 2 ** 32 + 5, -(2 ** 31), -(2 ** 31) - 1, 2 ** 53, 1.5, -2.5, NaN, Infinity, '6', true];
out.bits = nums.map((a) => [a & 6, a | 1, a ^ 3, ~a, (a & 2) === 0, (a & 2) !== 0, (a & 4) === 4, (a & -1) === a, !!(a & 1), (a & 1) ? 'y' : 'n']);
out.bigbits = [(6n & 3n) === 2n, (6n & 3n) === 2, (6n & 2n) !== 0, (5n | 2n) === 7n, String(5n ^ 1n), (4n & 4n) ? 1 : 0, (4n & 3n) ? 1 : 0];
try {
	out.mix = 1n & 1;
} catch (e) {
	out.mix = e.constructor.name;
}
const flags = { f: 0 };
flags.f |= 1 << 23;
flags.f = (flags.f & ~(1 << 23)) | (1 << 12) | 3;
out.flags = [flags.f, (flags.f & (1 << 12)) !== 0, (flags.f & (1 << 23)) === 0];

// %, with integers, -0 and the rest.
const mods = [[5, 3], [-5, 3], [5, -3], [-4, 2], [4, -2], [0, 5], [-0, 5], [5, 0], [5.5, 2], [-5.5, 2], [2 ** 53, 3], [2 ** 60, 7], [7, Infinity], [Infinity, 7], [NaN, 2], [1e300, 7]];
out.mod = mods.map(([a, b]) => [a % b, Object.is(a % b, -0)]);
out.modBig = [String(7n % 3n), String(-7n % 3n)];

// ++ and --, as values: small and large numbers, prefix and postfix.
let n = 1023;
const counter = { c: 2 ** 40 };
out.inc = [n++, n, ++n, n--, --n, counter.c++, counter.c, ++counter.c, -0 + 0];
let s = '5';
out.incString = [s++, s];

// Object literals of one shape, made many times, and duplicate keys.
const made = [];
for (let i = 0; i < 5; i++) {
	made.push({ v: i, wv: i * 2, e: i % 2 === 0, assigned: false, async: null });
}
made[2].extra = 'x';
delete made[3].e;
out.literals = [made, made.map((o) => Object.keys(o).join()), { a: 1, b: 2, a: 3 }, Object.keys({ b: 1, 2: 'x', a: 3, 1: 'y' })];

// Property descriptors: their keys' order and values.
const target = { x: 1, get y() { return 2; } };
Object.defineProperty(target, 'z', { value: 3, enumerable: false });
const arr = [7, 8];
out.descriptors = [
	Object.getOwnPropertyDescriptor(target, 'x'),
	Object.keys(Object.getOwnPropertyDescriptor(target, 'x')),
	Object.keys(Object.getOwnPropertyDescriptor(target, 'y')),
	Object.getOwnPropertyDescriptor(target, 'z'),
	Object.getOwnPropertyDescriptor(arr, 0),
	Object.getOwnPropertyDescriptor(arr, 'length'),
	Object.getOwnPropertyDescriptor(Object.freeze([1]), 0),
	Object.getOwnPropertyDescriptor(target, 'nope'),
];

// One access site, objects of three shapes in turn, and shapes changing.
function readF(o) {
	return o.f;
}
const shapes = [{ f: 1 }, { g: 0, f: 2 }, { h: 0, i: 0, f: 3 }, Object.create({ f: 4 }), { get f() { return 5; } }];
const reads = [];
for (let round = 0; round < 3; round++) {
	for (const o of shapes) {
		reads.push(readF(o));
	}
}
const proto = { f: 'proto' };
const child = Object.create(proto);
reads.push(readF(child));
proto.f = 'changed';
reads.push(readF(child));
Object.defineProperty(proto, 'f', { get() { return 'getter'; } });
reads.push(readF(child));
Object.defineProperty(child, 'f', { value: 'own', writable: true, configurable: true });
reads.push(readF(child));
delete child.f;
reads.push(readF(child));
out.reads = reads;

// Methods on prototypes: replaced, shadowed, and on fresh arrays.
class A {
	m() { return 'A'; }
}
const a1 = new A();
const calls = [a1.m()];
A.prototype.m = function () { return 'A2'; };
calls.push(a1.m());
a1.m = () => 'own';
calls.push(a1.m(), new A().m());
const pushes = [];
for (let i = 0; i < 3; i++) {
	const fresh = [];
	fresh.push(i);
	pushes.push(fresh.length, fresh.includes(i), fresh.indexOf(i), fresh.indexOf(99));
}
const savedPush = Array.prototype.push;
Array.prototype.push = function (x) { return 'patched ' + x; };
calls.push([].push(1));
Array.prototype.push = savedPush;
const withOwn = [];
withOwn.push = () => 'own push';
calls.push(withOwn.push(1), [].push(1, 2));
out.methods = [calls, pushes];

// fn.call and fn.apply, and objects with their own call.
function who(...args) {
	return [this === undefined ? 'undefined' : this === null ? 'null' : typeof this === 'object' ? this.name : this, args.length, ...args];
}
const callable = { call: (x) => 'own call ' + x };
out.call = [
	who.call({ name: 'o' }, 1, 2),
	who.call(),
	who.call(null),
	who.call(5, 'x'),
	who.apply({ name: 'p' }, [3]),
	callable.call(1),
	Array.prototype.includes.call([1, 2, 3], 2),
	Array.prototype.indexOf.call([1, 2, 3], 3),
	Math.max.call(null, 4, 9, 2),
];
const savedCall = Function.prototype.call;
Function.prototype.call = function () { return 'patched call'; };
out.patchedCall = who.call({ name: 'q' });
Function.prototype.call = savedCall;

// Proxies through property access, assignment and method calls.
const log = [];
const handler = {
	get(t, k, r) {
		log.push('get ' + String(k));
		return k === 'greet' ? () => 'hi from ' + r.name : Reflect.get(t, k, r);
	},
	set(t, k, v) {
		log.push('set ' + String(k));
		t[k] = v * 2;
		return true;
	},
};
const p = new Proxy({ name: 'p', n: 1 }, handler);
const pv = [p.name, p.n, p.greet()];
p.n = 5;
pv.push(p.n);
handler.get = (t, k) => (log.push('get2 ' + String(k)), t[k]);
pv.push(p.n);
delete handler.get;
pv.push(p.n, p.name);
out.proxy = [pv, log];

// Built-in iterators: next on the prototype, replaced next, Map and Set.
const it = [1, 2, 3][Symbol.iterator]();
out.iterator = [Object.prototype.hasOwnProperty.call(it, 'next'), typeof it.next, it.next(), it.next(), it.next(), it.next()];
const it2 = [1, 2, 3].values();
it2.next = () => ({ done: true });
const fromIt2 = [];
for (const v of { [Symbol.iterator]: () => it2 }) fromIt2.push(v);
out.replacedNext = fromIt2;
try {
	it.next.call({});
	out.nextOnOther = 'no error';
} catch (e) {
	out.nextOnOther = e.constructor.name;
}

// Map and Set: keys by SameValueZero, deletes, many entries, iteration
// while changing, forEach, entries.
const m = new Map();
const objs = [];
for (let i = 0; i < 300; i++) {
	const o = { i };
	objs.push(o);
	m.set(o, i);
	m.set('k' + i, i);
	m.set(i, 'n' + i);
}
for (let i = 0; i < 300; i += 3) {
	m.delete(objs[i]);
	m.delete('k' + i);
	m.delete(i);
}
for (let i = 0; i < 300; i += 6) {
	m.set(objs[i], 'again');
}
const mapState = [m.size, m.get(objs[1]), m.get(objs[0]), m.get(objs[3]), m.get('k1'), m.get('k3'), m.get(1), m.get(3), m.has(objs[6]), m.get('1'), m.has(1n)];
m.set(NaN, 'nan').set(-0, 'zero').set(1n, 'big').set('', 'empty').set(true, 't').set(null, 'null').set(undefined, 'u');
mapState.push(m.get(NaN), m.get(0), m.get(+0), m.get(1n), m.get(''), m.get(true), m.get(false), m.get(null), m.get(undefined), Object.is([...m.keys()].find((k) => k === 0), -0));
const iterated = [];
const live = new Map([['a', 1], ['b', 2], ['c', 3]]);
for (const [k, v] of live) {
	iterated.push(k + v);
	if (k === 'a') {
		live.delete('b');
		live.set('d', 4);
	}
}
const fe = [];
new Map([['x', 1], ['y', 2]]).forEach(function (v, k, map) {
	fe.push(k, v, map.size, this.tag);
}, { tag: 't' });
new Set(['p', 'q']).forEach((v, k, set) => fe.push(v, k, set.size));
const set = new Set([3, 1, 3, 2, NaN, NaN, 0, -0]);
set.delete(1);
set.add(1);
out.collections = [mapState, iterated, fe, [...set], [...set.entries()], Array.from(new Set('hello')), [...new Map([[1, 2]]).entries()], m.size];

// BigInts as strings, for JSON.
globalThis.out = JSON.parse(JSON.stringify(out, (_k, v) => (typeof v === "bigint" ? v + "n" : typeof v === "symbol" ? String(v) : v)));

// A module, so strict in Node too, as the engine runs it.
export {};
