// BigInt64Array, BigUint64Array and DataView's BigInt methods, as
// @noble/hashes and @noble/ciphers use them; Object.freeze of a typed
// array.
const out = [];
const name = (f) => {
	try {
		f();
		return 'none';
	} catch (e) {
		return e.name;
	}
};
const u = new BigUint64Array(3);
u[0] = 2n ** 64n - 1n;
u[1] = 2n ** 64n + 5n;
u[2] = -1n;
const i = new BigInt64Array(u.buffer);
out.push(u.join(), i.join(), u.length, u.BYTES_PER_ELEMENT, BigUint64Array.BYTES_PER_ELEMENT);
out.push(typeof u[0], u.at(-1) === 2n ** 64n - 1n, [...u.subarray(1)].join(), u.slice(0, 1).join());
out.push(BigInt64Array.from([1n, -2n]).join(), BigInt64Array.of(3n, 4n).join());
out.push(new BigInt64Array([5n, -6n, 7n]).sort().join(), new BigUint64Array([3n, 1n, 2n]).toSorted().join());
out.push(new BigInt64Array(2).fill(-9n).join(), new BigInt64Array([1n, 2n]).with(0, 8n).join());
out.push(new BigInt64Array([1n, 2n, 3n]).map((x) => x * 2n).join(), new BigInt64Array([1n, 2n]).reduce((a, b) => a + b, 0n));
out.push(new BigInt64Array([1n, 2n]).includes(2n), new BigInt64Array([1n, 2n]).indexOf(2n));
const b = new BigInt64Array(2);
b.set([3n, 4n]);
out.push(b.join(), Object.prototype.toString.call(b), ArrayBuffer.isView(b));
out.push(name(() => new BigInt64Array([1])), name(() => (b[0] = 1)), name(() => new BigInt64Array(new Uint8Array(2))), name(() => new Uint8Array(new BigInt64Array(1))));
out.push(name(() => b.set(new Uint8Array(1))), name(() => b.fill(1)), name(() => new BigInt64Array(['x'])));
b[0] = '12';
b[1] = true;
out.push(b.join());
const v = new DataView(new ArrayBuffer(16));
v.setBigUint64(0, 0x0102030405060708n, true);
v.setBigInt64(8, -2n);
out.push([...new Uint8Array(v.buffer)].join());
out.push(v.getBigUint64(0, true), v.getBigUint64(0), v.getBigInt64(8), v.getBigUint64(8), v.getBigInt64(0, true));
out.push(name(() => v.setBigUint64(0, 1)), name(() => v.getBigInt64(12)));
out.push(Object.isFrozen(Object.freeze(new Uint8Array(0))), name(() => Object.freeze(new Uint8Array(1))), name(() => Object.freeze(new BigInt64Array(1))));
globalThis.out = out.map(String);
