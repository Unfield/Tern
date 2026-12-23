// data: URLs as @ternkit/tern/native's fetch reads them (web.ts,
// localResponse): the media type, base64 or percent-encoded bytes, and
// fromBase64 (blob.ts) of the payload.
const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
const B64_INDEX = new Uint8Array(128);
for (let i = 0; i < B64.length; i++) B64_INDEX[B64.charCodeAt(i)] = i;
function fromBase64(s) {
	let len = s.length;
	while (len > 0 && s.charCodeAt(len - 1) === 61) len--;
	const out = new Uint8Array(Math.floor((len * 3) / 4));
	let o = 0;
	let i = 0;
	for (; i + 3 < len; i += 4) {
		const v = (B64_INDEX[s.charCodeAt(i)] << 18) | (B64_INDEX[s.charCodeAt(i + 1)] << 12) | (B64_INDEX[s.charCodeAt(i + 2)] << 6) | B64_INDEX[s.charCodeAt(i + 3)];
		out[o++] = v >> 16;
		out[o++] = (v >> 8) & 255;
		out[o++] = v & 255;
	}
	if (len - i >= 2) {
		const v = (B64_INDEX[s.charCodeAt(i)] << 18) | (B64_INDEX[s.charCodeAt(i + 1)] << 12) | (len - i > 2 ? B64_INDEX[s.charCodeAt(i + 2)] << 6 : 0);
		out[o++] = v >> 16;
		if (len - i > 2) out[o++] = (v >> 8) & 255;
	}
	return out;
}
function utf8(s) {
	const out = [];
	for (const ch of s) {
		const c = ch.codePointAt(0);
		if (c < 0x80) out.push(c);
		else if (c < 0x800) out.push(0xc0 | (c >> 6), 0x80 | (c & 63));
		else if (c < 0x10000) out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
		else out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 63), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
	}
	return out;
}
function decode(u) {
	const m = /^data:([^,]*?)(;base64)?,(.*)$/is.exec(u);
	if (!m) return null;
	const type = m[1] || 'text/plain;charset=US-ASCII';
	if (m[2]) return [type, Array.from(fromBase64(m[3].replace(/[\s]/g, '')))];
	const raw = m[3];
	const out = [];
	for (let i = 0; i < raw.length; i++) {
		const c = raw.charCodeAt(i);
		if (c === 37 && /^[0-9a-f]{2}$/i.test(raw.slice(i + 1, i + 3))) {
			out.push(parseInt(raw.slice(i + 1, i + 3), 16));
			i += 2;
		} else if (c < 128) out.push(c);
		else for (const b of utf8(raw[i])) out.push(b);
	}
	return [type, out];
}
globalThis.out = [
	'data:,Hello%2C%20World%21',
	'data:text/plain;charset=utf-8,Gr%C3%BC%C3%9Fe%20%e2%82%ac',
	'data:image/png;base64,iVBORw0KGgo=',
	'DATA:image/jpeg;BASE64,/9j/4AAQ',
	'data:application/json;base64,eyJh\nIjox fQ==',
	'data:;base64,AA==',
	'data:text/plain,a\nb%zz€',
	'data:nocomma',
	'blob:http://localhost/1',
].map(decode);
