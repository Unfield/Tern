// base64 of bytes as @ternkit/tern/native's toBase64 writes it (the data:
// URL URL.createObjectURL gives), through JSON as the renderer's ops go.
const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
function toBase64(b) {
	let out = '';
	const n = b.length;
	let i = 0;
	for (; i + 2 < n; i += 3) {
		const v = (b[i] << 16) | (b[i + 1] << 8) | b[i + 2];
		out += B64[v >> 18] + B64[(v >> 12) & 63] + B64[(v >> 6) & 63] + B64[v & 63];
	}
	if (i < n) {
		const v = (b[i] << 16) | ((i + 1 < n ? b[i + 1] : 0) << 8);
		out += B64[v >> 18] + B64[(v >> 12) & 63] + (i + 1 < n ? B64[(v >> 6) & 63] : '=') + '=';
	}
	return out;
}
function hash(s) {
	let h = 2166136261;
	for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619) >>> 0;
	return h;
}
let seed = 7;
function bytes(n) {
	const b = new Uint8Array(n);
	for (let i = 0; i < n; i++) {
		seed = (Math.imul(seed, 1103515245) + 12345) >>> 0;
		b[i] = seed >>> 24;
	}
	return b;
}
globalThis.out = [];
for (const n of [0, 1, 2, 3, 4, 5, 776, 3856, 8369]) {
	const src = bytes(n);
	const copy = new Uint8Array(src.buffer.slice(src.byteOffset, src.byteOffset + src.byteLength));
	const url = 'data:image/png;base64,' + toBase64(copy);
	const ops = [];
	ops.push(7, 12, 'src', url);
	const back = JSON.parse(JSON.stringify(ops))[3];
	const pre = [];
	for (let k = 0; k < 9 && k < n; k++) pre.push(src[k]);
	out.push([n, url.length, hash(url), back === url, url.slice(-8), url.slice(22, 40), pre]);
}
