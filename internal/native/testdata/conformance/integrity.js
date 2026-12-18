// Object.preventExtensions, seal and freeze, their tests, and what a
// strict mode program may then do: a TypeError where it may not. (Node
// runs this file as a script: it needs the directive to be strict.)
'use strict';
const out = {};
const t = (name, fn) => {
	try {
		const r = fn();
		out[name] = r === undefined ? 'ok' : r;
	} catch (e) {
		out[name] = e instanceof TypeError ? 'TypeError' : e instanceof RangeError ? 'RangeError' : 'other: ' + e;
	}
};
const tests = (o) => [Object.isExtensible(o), Object.isSealed(o), Object.isFrozen(o)];
const desc = (o, k) => {
	const d = Object.getOwnPropertyDescriptor(o, k);
	return d && [d.writable, d.enumerable, d.configurable, 'value' in d ? d.value : 'accessor'];
};

// Ordinary objects.
const pe = Object.preventExtensions({ a: 1 });
t('pe.tests', () => tests(pe));
t('pe.add', () => {
	pe.b = 2;
});
t('pe.write', () => {
	pe.a = 5;
	return pe.a;
});
t('pe.defineNew', () => {
	Object.defineProperty(pe, 'c', { value: 1 });
});
t('pe.delete', () => delete pe.a);
t('pe.empty', () => tests(pe));
t('pe.returns', () => Object.preventExtensions(pe) === pe);
t('pe.proto', () => {
	Object.setPrototypeOf(pe, {});
});
t('pe.sameProto', () => Object.setPrototypeOf(pe, Object.prototype) === pe);
t('pe.reflectProto', () => Reflect.setPrototypeOf(pe, Array.prototype));
t('pe.symbol', () => {
	pe[Symbol.iterator] = 1;
});

const se = Object.seal({ a: 1, get g() { return 2; } });
t('se.tests', () => tests(se));
t('se.add', () => {
	se.b = 2;
});
t('se.write', () => {
	se.a = 3;
	return se.a;
});
t('se.delete', () => delete se.a);
t('se.deleteMissing', () => delete se.nope);
t('se.desc', () => desc(se, 'a'));
t('se.enumerable', () => {
	Object.defineProperty(se, 'a', { enumerable: false });
});
t('se.configurable', () => {
	Object.defineProperty(se, 'a', { configurable: true });
});
t('se.toAccessor', () => {
	Object.defineProperty(se, 'a', { get() {} });
});
t('se.toData', () => {
	Object.defineProperty(se, 'g', { value: 1 });
});
t('se.readOnly', () => {
	Object.defineProperty(se, 'a', { writable: false });
	return desc(se, 'a');
});
t('se.writeAfter', () => {
	se.a = 4;
});
t('se.writableAgain', () => {
	Object.defineProperty(se, 'a', { writable: true });
});
t('se.sameValue', () => {
	Object.defineProperty(se, 'a', { value: 3 });
	return se.a;
});
t('se.otherValue', () => {
	Object.defineProperty(se, 'a', { value: 4 });
});
t('se.frozenNow', () => tests(se));
t('se.reflect', () => [Reflect.defineProperty(se, 'a', { value: 9 }), Reflect.defineProperty(se, 'z', { value: 1 }), Reflect.deleteProperty(se, 'a'), Reflect.set(se, 'z', 1)]);

const fr = Object.freeze({ a: 1, nested: { b: 2 }, set s(v) {} });
t('fr.tests', () => tests(fr));
t('fr.write', () => {
	fr.a = 2;
});
t('fr.setter', () => {
	fr.s = 1;
	return 'set';
});
t('fr.nested', () => {
	fr.nested.b = 3;
	return fr.nested.b;
});
t('fr.desc', () => [desc(fr, 'a'), desc(fr, 's')]);
t('fr.same', () => {
	Object.defineProperty(fr, 'a', { value: 1, writable: false });
	return fr.a;
});
t('fr.assign', () => {
	Object.assign(fr, { a: 2 });
});
t('fr.sealed', () => Object.isSealed(Object.freeze({})));

// The fresh object's last configurable property makes it unsealed.
t('manual', () => {
	const o = Object.preventExtensions(Object.defineProperties({}, { x: { value: 1 }, y: { value: 2, configurable: true } }));
	const before = tests(o);
	Object.defineProperty(o, 'y', { configurable: false });
	return [before, tests(o)];
});

// Inline caches that learned to add a property don't add it to an
// object that can't take it.
function addZ(o) {
	o.z = 1;
}
function addK(o) {
	o.k = 1;
}
for (let i = 0; i < 5; i++) {
	addZ({ a: i });
	addK({});
}
t('ic.closed', () => addZ(Object.preventExtensions({ a: 9 })));
t('ic.sealed', () => addZ(Object.seal({ a: 9 })));
t('ic.frozenEmpty', () => addK(Object.freeze({})));
t('ic.closedEmpty', () => addK(Object.preventExtensions({})));

// Class fields on an instance its base constructor closed.
t('class', () => {
	class Base {
		constructor() {
			Object.preventExtensions(this);
		}
	}
	class Sub extends Base {
		field = 1;
	}
	new Sub();
});

// Arrays.
const pa = Object.preventExtensions([1, 2, 3]);
t('pa.tests', () => tests(pa));
t('pa.push', () => {
	pa.push(4);
});
t('pa.index', () => {
	pa[3] = 4;
});
t('pa.write', () => {
	pa[0] = 9;
	return pa.join();
});
t('pa.pop', () => [pa.pop(), pa.length]);
t('pa.grow', () => {
	pa.length = 4;
	return [pa.length, 3 in pa];
});
t('pa.fillHole', () => {
	pa[3] = 1;
});
t('pa.shrink', () => {
	pa.length = 1;
	return pa.join();
});
t('pa.unshift', () => {
	pa.unshift(0);
});
t('pa.lengthDesc', () => desc(pa, 'length'));
// (Object.isFrozen of it is false by the spec and in QuickJS, true in V8.)
t('pa.emptyTests', () => tests(Object.preventExtensions([])).slice(0, 2));

const sa = Object.seal([3, 1, 2]);
t('sa.tests', () => tests(sa));
t('sa.write', () => {
	sa[0] = 4;
	return sa.join();
});
t('sa.sort', () => sa.sort().join());
t('sa.reverse', () => sa.reverse().join());
t('sa.pop', () => {
	sa.pop();
});
t('sa.afterPop', () => [sa.length, sa.join()]);
t('sa.shift', () => {
	sa.shift();
});
t('sa.splice', () => {
	sa.splice(0, 1);
});
t('sa.spliceInsert', () => {
	sa.splice(0, 0, 7);
});
t('sa.delete', () => delete sa[0]);
t('sa.shrink', () => {
	sa.length = 0;
});
t('sa.afterShrink', () => sa.length);
t('sa.grow', () => {
	sa.length = 5;
	return sa.length;
});
t('sa.desc', () => [desc(sa, 0), desc(sa, 'length')]);
t('sa.defineElement', () => {
	Object.defineProperty(sa, 0, { value: 8 });
	return sa[0];
});
t('sa.defineElementConfigurable', () => {
	Object.defineProperty(sa, 0, { configurable: true });
});

const fa = Object.freeze([2, 1]);
t('fa.tests', () => tests(fa));
t('fa.write', () => {
	fa[0] = 5;
});
t('fa.push', () => {
	fa.push(3);
});
t('fa.pop', () => {
	fa.pop();
});
t('fa.length', () => {
	fa.length = 2;
});
t('fa.lengthDesc', () => desc(fa, 'length'));
t('fa.sort', () => {
	fa.sort();
});
t('fa.reverse', () => {
	fa.reverse();
});
t('fa.fill', () => {
	fa.fill(0);
});
t('fa.fillNone', () => fa.fill(0, 2).join());
t('fa.copyWithin', () => {
	fa.copyWithin(0, 1);
});
t('fa.readers', () => [fa.map((x) => x * 2).join(), fa.slice().join(), [...fa].join(), fa.toSorted().join(), fa.with(0, 9).join()]);
t('fa.emptyPop', () => {
	Object.freeze([]).pop();
});
t('fa.emptySort', () => Object.freeze([]).sort().length);
t('fa.define', () => {
	Object.defineProperty(fa, 0, { value: 2 });
	return 'same';
});
t('fa.defineOther', () => {
	Object.defineProperty(fa, 0, { value: 3 });
});
t('fa.elementDesc', () => desc(fa, 1));
t('fa.reflectSet', () => Reflect.set(fa, 0, 1));

// Typed arrays: their elements are always writable and configurable.
t('ta.seal', () => {
	Object.seal(new Uint8Array(2));
});
t('ta.freeze', () => {
	Object.freeze(new Uint8Array(2));
});
t('ta.empty', () => [tests(Object.freeze(new Uint8Array(0))), tests(Object.seal(new Float64Array(0)))]);
t('ta.closed', () => {
	const u = Object.preventExtensions(new Uint8Array(2));
	u[0] = 7;
	// Object.isSealed(u) is false by the spec, true in V8.
	return [Object.isExtensible(u), Object.isFrozen(u), u[0], desc(u, 0)];
});
t('ta.closedAdd', () => {
	Object.preventExtensions(new Uint8Array(2)).x = 1;
});
t('ta.define', () => {
	const u = new Uint8Array(2);
	Object.defineProperty(u, 1, { value: 300 });
	return u[1];
});
t('ta.defineFixed', () => {
	Object.defineProperty(new Uint8Array(2), 0, { value: 1, configurable: false });
});
t('ta.delete', () => {
	delete new Uint8Array(2)[0];
});

// Proxies: the traps, and the targets they fall back to.
t('proxy', () => {
	const log = [];
	const target = { a: 1 };
	const p = new Proxy(target, {
		preventExtensions(t) {
			log.push('pe');
			return Reflect.preventExtensions(t);
		},
		isExtensible(t) {
			log.push('ie');
			return Reflect.isExtensible(t);
		},
		defineProperty(t, k, d) {
			log.push('dp:' + String(k) + ':' + Object.keys(d).sort().join('+'));
			return Reflect.defineProperty(t, k, d);
		},
	});
	Object.freeze(p);
	return [log.join(' '), tests(target), Object.isFrozen(p), log.length];
});
t('proxy.plain', () => {
	const target = { a: 1 };
	const p = new Proxy(target, {});
	Object.seal(p);
	return [tests(p), tests(target)];
});
t('proxy.refuse', () => {
	const p = new Proxy({}, { preventExtensions: () => false });
	return [Reflect.preventExtensions(p), Object.isExtensible(p)];
});
t('proxy.refuseThrows', () => {
	Object.preventExtensions(new Proxy({}, { preventExtensions: () => false }));
});
t('proxy.lie', () => {
	Object.isExtensible(new Proxy({}, { isExtensible: () => false }));
});
t('proxy.lieClosed', () => {
	Object.preventExtensions(new Proxy({}, { preventExtensions: () => true }));
});
t('proxy.deleteFalse', () => {
	const p = new Proxy({ a: 1 }, { deleteProperty: () => false });
	delete p.a;
});

// Primitives.
t('prim', () => [Object.isExtensible(1), Object.isSealed('a'), Object.isFrozen(undefined), Object.seal(1), Object.freeze('s'), Object.preventExtensions(true)]);
t('prim.reflect', () => {
	Reflect.isExtensible(1);
});
t('prim.reflectPe', () => {
	Reflect.preventExtensions('a');
});

// Functions: their name, length and prototype too.
t('fn', () => {
	function f() {}
	Object.freeze(f);
	return [tests(f), desc(f, 'prototype'), desc(f, 'name')];
});
t('fn.sealed', () => {
	const g = () => {};
	Object.seal(g);
	return [tests(g), desc(g, 'length')];
});

// Object.defineProperty keeps what a descriptor leaves out.
t('define.keeps', () => {
	const o = { a: 1 };
	Object.defineProperty(o, 'a', { value: 2 });
	return desc(o, 'a');
});
t('define.accessorKeeps', () => {
	const o = {};
	const get = () => 1;
	Object.defineProperty(o, 'a', { get, configurable: true });
	Object.defineProperty(o, 'a', { set() {} });
	return [Object.getOwnPropertyDescriptor(o, 'a').get === get, desc(o, 'a')];
});
t('define.badGetter', () => {
	Object.defineProperty({}, 'a', { get: 1 });
});
t('define.mixed', () => {
	Object.defineProperty({}, 'a', { get() {}, value: 1 });
});
t('define.fixedDelete', () => {
	const o = {};
	Object.defineProperty(o, 'a', { value: 1 });
	delete o.a;
});
t('define.lengthDelete', () => {
	delete [].length;
});

globalThis.out = out;
