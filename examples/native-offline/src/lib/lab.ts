// The JS lab: what crypto libraries such as @noble/curves and
// @noble/ciphers use (BigInt, typed arrays, DataView, private class
// members, TextEncoder), checked against known answers. The /lab page
// runs every check on the device; TestNative checks that all pass in
// QuickJS (tern native dev) and in the compiled bundle (a release build).
import { docs } from './docs.svelte';

export interface Check {
	name: string;
	ok: boolean;
	detail: string;
}

// app, as a module's own name: the bundle runs as one script in tern
// native dev, where a top-level name of a lazily loaded module once
// replaced the global app the host calls.
export const app = { name: 'lab' };

const hex = (b: Uint8Array): string => Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
const unhex = (s: string): Uint8Array => Uint8Array.from(s.match(/../g) ?? [], (h) => parseInt(h, 16));

// throws reports the name of the error f throws, or 'none'.
function throws(f: () => unknown): string {
	try {
		f();
		return 'none';
	} catch (e) {
		return (e as Error).name;
	}
}

// X25519 (RFC 7748) with BigInt: a Montgomery ladder over 2^255 - 19.
const P = 2n ** 255n - 19n;
const A24 = 121665n;
const mod = (a: bigint): bigint => {
	const r = a % P;
	return r >= 0n ? r : r + P;
};
function pow(b: bigint, e: bigint): bigint {
	let r = 1n;
	b = mod(b);
	while (e > 0n) {
		if (e & 1n) r = mod(r * b);
		b = mod(b * b);
		e >>= 1n;
	}
	return r;
}
function leToBig(b: Uint8Array): bigint {
	let n = 0n;
	for (let i = b.length - 1; i >= 0; i--) n = (n << 8n) | BigInt(b[i]!);
	return n;
}
function bigToLe(n: bigint, len: number): Uint8Array {
	const out = new Uint8Array(len);
	for (let i = 0; i < len; i++) {
		out[i] = Number(n & 0xffn);
		n >>= 8n;
	}
	return out;
}
export function x25519(scalar: Uint8Array, u: Uint8Array): Uint8Array {
	const k = scalar.slice();
	k[0]! &= 248;
	k[31]! &= 127;
	k[31]! |= 64;
	const kn = leToBig(k);
	const uu = u.slice();
	uu[31]! &= 127;
	const x1 = mod(leToBig(uu));
	let [x2, z2, x3, z3] = [1n, 0n, x1, 1n];
	let swap = 0n;
	for (let t = 254n; t >= 0n; t--) {
		const kt = (kn >> t) & 1n;
		swap ^= kt;
		if (swap) [x2, x3, z2, z3] = [x3, x2, z3, z2];
		swap = kt;
		const a = mod(x2 + z2), aa = mod(a * a), b = mod(x2 - z2), bb = mod(b * b), e = mod(aa - bb);
		const c = mod(x3 + z3), d = mod(x3 - z3), da = mod(d * a), cb = mod(c * b);
		x3 = mod((da + cb) ** 2n);
		z3 = mod(x1 * mod((da - cb) ** 2n));
		x2 = mod(aa * bb);
		z2 = mod(e * (aa + A24 * e));
	}
	if (swap) [x2, z2] = [x3, z3];
	return bigToLe(mod(x2 * pow(z2, P - 2n)), 32);
}

// ChaCha20's block function (RFC 8439 2.3), on a Uint32Array view of
// the key's bytes, as @noble/ciphers reads them.
export function chachaBlock(key: Uint8Array, counter: number, nonce: Uint8Array): Uint8Array {
	const k32 = new Uint32Array(key.buffer, key.byteOffset, 8);
	const n = new DataView(nonce.buffer, nonce.byteOffset, nonce.byteLength);
	const s = new Uint32Array(16);
	s.set([0x61707865, 0x3320646e, 0x79622d32, 0x6b206574]);
	s.set(k32, 4);
	s[12] = counter;
	for (let i = 0; i < 3; i++) s[13 + i] = n.getUint32(i * 4, true);
	const x = s.slice();
	const rotl = (v: number, c: number) => (v << c) | (v >>> (32 - c));
	const qr = (a: number, b: number, c: number, d: number) => {
		x[a] = (x[a]! + x[b]!) | 0; x[d] = rotl(x[d]! ^ x[a]!, 16);
		x[c] = (x[c]! + x[d]!) | 0; x[b] = rotl(x[b]! ^ x[c]!, 12);
		x[a] = (x[a]! + x[b]!) | 0; x[d] = rotl(x[d]! ^ x[a]!, 8);
		x[c] = (x[c]! + x[d]!) | 0; x[b] = rotl(x[b]! ^ x[c]!, 7);
	};
	for (let i = 0; i < 10; i++) {
		qr(0, 4, 8, 12); qr(1, 5, 9, 13); qr(2, 6, 10, 14); qr(3, 7, 11, 15);
		qr(0, 5, 10, 15); qr(1, 6, 11, 12); qr(2, 7, 8, 13); qr(3, 4, 9, 14);
	}
	for (let i = 0; i < 16; i++) x[i] = (x[i]! + s[i]!) >>> 0;
	return new Uint8Array(x.buffer);
}

// Poly1305 (RFC 8439 2.5) with BigInt.
export function poly1305(msg: Uint8Array, key: Uint8Array): Uint8Array {
	const r = leToBig(key.subarray(0, 16)) & 0x0ffffffc0ffffffc0ffffffc0fffffffn;
	const s = leToBig(key.subarray(16, 32));
	const p = (1n << 130n) - 5n;
	let acc = 0n;
	for (let i = 0; i < msg.length; i += 16) {
		const block = new Uint8Array(17);
		const part = msg.subarray(i, i + 16);
		block.set(part);
		block[part.length] = 1;
		acc = ((acc + leToBig(block)) * r) % p;
	}
	return bigToLe(BigInt.asUintN(128, acc + s), 16);
}

class Counter {
	#n = 0n;
	static #made = 0;
	static last: string;
	static {
		Counter.last = 'static block ran';
	}
	constructor() {
		Counter.#made++;
	}
	#step(by: bigint): void {
		this.#n += by;
	}
	get #twice(): bigint {
		return this.#n * 2n;
	}
	add(by: bigint): bigint {
		this.#step(by);
		return this.#twice;
	}
	static made(): number {
		return Counter.#made;
	}
	static has(o: object): boolean {
		return #n in o;
	}
}

/** Runs every check. */
export function runLab(): Check[] {
	const out: Check[] = [];
	const check = (name: string, got: unknown, want: unknown) => {
		const g = typeof got === 'bigint' ? `${got}n` : String(got);
		const w = typeof want === 'bigint' ? `${want}n` : String(want);
		out.push({ name, ok: g === w, detail: g === w ? g : `got ${g}, want ${w}` });
	};
	const run = (name: string, f: () => void) => {
		try {
			f();
		} catch (e) {
			out.push({ name, ok: false, detail: `threw ${(e as Error)?.name}: ${(e as Error)?.message}` });
		}
	};

	run('bigint', () => {
		const a = 0x1234567890abcdef1234567890abcdefn;
		const b = 0n;
		check('bigint +', a + 1n, 24197857200151252728969465429440056816n);
		check('bigint -', 5n - 7n, -2n);
		check('bigint *', a * a, 585536293078911823873449732631875052105262499430366876419070347270427944225n);
		check('bigint /', -7n / 2n, -3n);
		check('bigint %', -7n % 2n, -1n);
		check('bigint **', 2n ** 100n, 1267650600228229401496703205376n);
		check('bigint <<', 1n << 70n, 1180591620717411303424n);
		check('bigint >>', -9n >> 1n, -5n);
		check('bigint & | ^ ~', [a & 0xffn, 0xf0n | 0x0fn, 0xffn ^ 0x0fn, ~0n].join(), '239,255,240,-1');
		check('bigint unary -', -a < b, true);
		check('bigint compare', [1n == 1, 1n === 1n, 2n > 1.5, 1n < 2, 0n ? 't' : 'f', typeof b].join(), 'true,true,true,true,f,bigint');
		check('bigint mixing throws', throws(() => (1n as unknown as number) + 1), 'TypeError');
		check('BigInt(1.5) throws', throws(() => BigInt(1.5)), 'RangeError');
		check('JSON bigint throws', throws(() => JSON.stringify({ a: 1n })), 'TypeError');
		check('BigInt()', [BigInt('0x1f'), BigInt(true), BigInt(' 42 '), BigInt(Number.MAX_SAFE_INTEGER)].join(), '31,1,42,9007199254740991');
		check('BigInt hex', BigInt('0x' + 'ff'.repeat(32)) === 2n ** 256n - 1n, true);
		check('toString(16)', (255n).toString(16) + ' ' + (-255n).toString(2) + ' ' + a.toString(36), 'ff -11111111 12srde1xpfeunnr6aa7s0b4z3');
		check('asUintN', BigInt.asUintN(64, -1n), 18446744073709551615n);
		check('asUintN more', [BigInt.asUintN(32, -(2n ** 40n) - 1n), BigInt.asUintN(130, -3n), BigInt.asUintN(8, -1n), BigInt.asUintN(0, 5n), BigInt.asUintN(64, 2n ** 64n + 5n)].join(), '4294967295,1361129467683753853853498429727072845821,255,0,5');
		check('asUintN length', BigInt.asUintN.length + ' ' + BigInt.asUintN.name, '2 asUintN');
		check('asIntN', BigInt.asIntN(8, 255n), -1n);
		check('Number(bigint)', Number(2n ** 53n) + Number(-3n), 9007199254740989);
		check('template bigint', `${10n}`, '10');
	});

	run('BigUint64Array', () => {
		const u = new BigUint64Array(2);
		u[0] = 2n ** 64n - 1n;
		u[1] = 2n ** 64n + 5n; // wraps
		const i = new BigInt64Array(u.buffer);
		check('BigUint64Array', [u[0], u[1], i[0], u.length, u.BYTES_PER_ELEMENT].join(), '18446744073709551615,5,-1,2,8');
		check('BigInt64Array.from', BigInt64Array.from([1n, -2n]).join(), '1,-2');
		check('BigUint64Array of number throws', throws(() => new BigUint64Array([1 as unknown as bigint])), 'TypeError');
	});

	run('DataView', () => {
		const v = new DataView(new ArrayBuffer(16));
		v.setBigUint64(0, 0x0102030405060708n, true);
		v.setBigInt64(8, -2n);
		check('DataView setBigUint64 LE', hex(new Uint8Array(v.buffer, 0, 8)), '0807060504030201');
		check('DataView getBigUint64', [v.getBigUint64(0, true), v.getBigUint64(0), v.getBigInt64(8), v.getBigUint64(8)].join(), '72623859790382856,578437695752307201,-2,18446744073709551614');
		check('DataView getUint32', v.getUint32(0, true), 0x05060708);
	});

	run('classes', () => {
		const c = new Counter();
		check('private fields and methods', c.add(3n), 6n);
		check('static private, #x in', [Counter.made(), Counter.has(c), Counter.has({}), Counter.last].join(), '1,true,false,static block ran');
	});

	run('TextEncoder', () => {
		const s = 'héllo € 😀';
		const b = new TextEncoder().encode(s);
		check('TextEncoder', hex(b), '68c3a96c6c6f20e282ac20f09f9880');
		check('TextDecoder', new TextDecoder().decode(b), s);
		check('TextDecoder subarray', new TextDecoder().decode(b.subarray(0, 6)), 'héllo');
	});

	run('typed arrays', () => {
		const a = Uint8Array.from([1, 2, 3, 4, 5, 6]);
		const sub = a.subarray(2, 4);
		sub[0] = 9;
		const sl = a.slice(1, 3);
		sl[0] = 7;
		const b = new Uint8Array(8);
		b.set(a.subarray(0, 3), 2);
		b.fill(0xff, 6);
		check('subarray shares, slice copies', [a.join(), sub.byteOffset, sl.join()].join(' '), '1,2,9,4,5,6 2 7,9');
		check('set, fill', b.join(), '0,0,1,2,9,0,255,255');
		check('iterate', [...a.subarray(0, 3)].join() + ' ' + Array.from(a.entries()).length, '1,2,9 6');
		let sum = 0;
		for (const x of a) sum += x;
		check('for of', sum, 27);
		check('isView, name', [ArrayBuffer.isView(a), a instanceof Uint8Array, a.constructor.name, Object.prototype.toString.call(a)].join(), 'true,true,Uint8Array,[object Uint8Array]');
		check('little endian', new Uint8Array(new Uint32Array([0x11223344]).buffer)[0], 0x44);
		check('Uint32Array of bytes', new Uint32Array(Uint8Array.from([1, 0, 0, 0, 2, 0, 0, 0]).buffer).join(), '1,2');
		check('freeze empty', Object.isFrozen(Object.freeze(new Uint8Array(0))), true);
		check('freeze non-empty throws', throws(() => Object.freeze(new Uint8Array(1))), 'TypeError');
		check('freeze object', Object.isFrozen(Object.freeze({ n: 1n })), true);
		check('Math.imul, >>> 0', [Math.imul(0xffffffff, 5), -1 >>> 0].join(), '-5,4294967295');
		check('getRandomValues', crypto.getRandomValues(new Uint8Array(32)).length, 32);
	});

	run('syntax', () => {
		let a: number | undefined;
		a ??= 1;
		let b = 0;
		b ||= 2;
		let c = 1;
		c &&= 3;
		let caught = 'no';
		try {
			throw new Error('x');
		} catch {
			caught = 'yes';
		}
		check('logical assignment', [a, b, c, caught].join(), '1,2,3,yes');
		check('globalThis', typeof globalThis === 'object' && globalThis.Math === Math, true);
		const m = /(?<y>\d{4})-(?<m>\d\d)/dsu.exec('on 2026-12');
		check('regexp d s u, named groups', [m?.groups?.y, m?.indices?.[1]?.join(), /a.b/s.test('a\nb')].join(' '), '2026 3,7 true');
		const y = /\d/y;
		y.lastIndex = 1;
		check('regexp y, lookbehind', [y.test('a1'), 'x$5'.match(/(?<=\$)\d/)?.[0]].join(), 'true,5');
		check('structuredClone', typeof structuredClone, 'function');
		// A module's top-level names are its own, as in a browser.
		const g = globalThis as Record<string, unknown>;
		check('module names stay out of globalThis', ['runLab', 'x25519', 'leToBig', 'Counter', 'app', 'notes'].filter((k) => k in g).join() || 'none', 'none');
	});

	run('x25519', () => {
		// RFC 7748 5.2, the first vector.
		const k = unhex('a546e36bf0527c9d3b16154b82465edd62144c0ac1fc5a18506a2244ba449ac4');
		const u = unhex('e6db6867583030db3594c1a424b15f7c726624ec26b3353b10a903a6d0ab1c4c');
		check('x25519', hex(x25519(k, u)), 'c3da55379de9c6908e94ea4df28d084f32eccf03491c71f754b4075577a28552');
	});

	run('chacha20', () => {
		// RFC 8439 2.3.2.
		const key = unhex('000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f');
		const nonce = unhex('000000090000004a00000000');
		check('chacha20 block', hex(chachaBlock(key, 1, nonce)).slice(0, 32), '10f1e7e4d13b5915500fdd1fa32071c4');
	});

	run('poly1305', () => {
		// RFC 8439 2.5.2.
		const key = unhex('85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b');
		const msg = new TextEncoder().encode('Cryptographic Forum Research Group');
		check('poly1305', hex(poly1305(msg, key)), 'a8061dc1305136c6c22b8baf0c0127a9');
	});
	run('$state arrays', () => {
		check('flatMap of $state arrays', JSON.stringify(docs.flatMap((d) => d.tags)), '["a","b",["c"]]');
		check('flat, concat, isArray', [JSON.stringify(docs.map((d) => d.tags).flat(2)), [0].concat(docs[1].tags).length, Array.isArray(docs[0].tags)].join(' '), '["a","b","c"] 3 true');
		check('spread, from, toString', [[...docs[1].tags].length, Array.from(docs[1].tags).join(), String(docs[1].tags), Object.prototype.toString.call(docs)].join(' '), '2 a,b a,b [object Array]');
		check('JSON of $state', JSON.stringify(docs[1]), '{"tags":["a","b"]}');
	});
	run('length blocks', () => {
		// The 16-byte length blocks @noble/ciphers writes with DataView's
		// BigInt setters: u64Lengths (Poly1305, little-endian) and GHASH's
		// bit lengths (big-endian). The bytes are Go's encoding/binary's.
		const block = (a: bigint, b: bigint, le: boolean) => {
			const out = new Uint8Array(16);
			const v = new DataView(out.buffer);
			v.setBigUint64(0, a, le);
			v.setBigUint64(8, b, le);
			return [...out].join(' ');
		};
		check('u64Lengths', block(BigInt(13), BigInt(37), true), '13 0 0 0 0 0 0 0 37 0 0 0 0 0 0 0');
		check('ghash lengths', block(BigInt(13 * 8), BigInt(37 * 8), false), '0 0 0 0 0 0 0 104 0 0 0 0 0 0 1 40');
		const v = new DataView(new ArrayBuffer(8));
		v.setBigUint64(0, (1n << 63n) + 5n);
		check('getBigUint64', [[...new Uint8Array(v.buffer)].join(' '), v.getBigUint64(0), v.getBigInt64(0)].join(), '128 0 0 0 0 0 0 5,9223372036854775813,-9223372036854775803');
		let err = '';
		try {
			v.setBigUint64(0, 1 as unknown as bigint);
		} catch (e) {
			err = (e as Error).name;
		}
		check('setBigUint64 of a number', err, 'TypeError');
	});
	return out;
}
