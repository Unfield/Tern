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

globalThis.out = out;
