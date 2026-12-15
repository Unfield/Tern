// Map and Set keys by SameValueZero, and iteration across clear().
const m = new Map([[1, 'a'], ['1', 'b'], [NaN, 'c'], [-0, 'd'], [10n, 'e']]);
const out = [m.get(1), m.get('1'), m.get(NaN), m.get(0), m.get(10n), m.size];
const s = new Set([1, 2, 3]);
const seen = [];
for (const v of s) {
	seen.push(v);
	if (v === 1) {
		s.clear();
		s.add(7);
		s.add(8);
	}
}
out.push(seen, s.size);
const t = new Set(['x', 'y']);
t.delete('x');
t.clear();
t.add('z');
out.push([...t], t.has('x'));
globalThis.out = out;
