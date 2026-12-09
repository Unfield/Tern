// Line diffs for the Diff component: Myers' algorithm, which finds the
// fewest added and removed lines, then hunks with lines of context.

export interface DiffLine {
	kind: 'same' | 'add' | 'del';
	/** Line numbers in the old and new text, counted from 1. */
	old?: number;
	new?: number;
	text: string;
}

export type DiffPart = { kind: 'lines'; lines: DiffLine[] } | { kind: 'gap'; lines: DiffLine[] };

/** The lines of before and after, each marked as kept, added or removed. */
export function diffLines(before: string, after: string): DiffLine[] {
	const a = split(before);
	const b = split(after);
	// Lines both ends share are trimmed first: most edits are small.
	let start = 0;
	while (start < a.length && start < b.length && a[start] === b[start]) start++;
	let endA = a.length;
	let endB = b.length;
	while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
		endA--;
		endB--;
	}
	const middle = myers(a.slice(start, endA), b.slice(start, endB));
	const out: DiffLine[] = [];
	let i = 0;
	let j = 0;
	const same = () => {
		out.push({ kind: 'same', old: i + 1, new: j + 1, text: a[i]! });
		i++;
		j++;
	};
	while (i < start) same();
	for (const op of middle) {
		if (op === '=') same();
		else if (op === '-') out.push({ kind: 'del', old: ++i, text: a[i - 1]! });
		else out.push({ kind: 'add', new: ++j, text: b[j - 1]! });
	}
	while (i < a.length) same();
	return out;
}

function split(s: string): string[] {
	if (s === '') return [];
	const lines = s.split(/\r?\n/);
	if (lines[lines.length - 1] === '') lines.pop();
	return lines;
}

/** The edit script turning a into b: '=' keeps, '-' removes, '+' adds. */
function myers(a: string[], b: string[]): string[] {
	const n = a.length;
	const m = b.length;
	if (n === 0) return Array(m).fill('+');
	if (m === 0) return Array(n).fill('-');
	const max = n + m;
	const v = new Int32Array(2 * max + 2);
	const trace: Int32Array[] = [];
	outer: for (let d = 0; d <= max; d++) {
		trace.push(v.slice());
		for (let k = -d; k <= d; k += 2) {
			let x = k === -d || (k !== d && v[max + k - 1]! < v[max + k + 1]!) ? v[max + k + 1]! : v[max + k - 1]! + 1;
			let y = x - k;
			while (x < n && y < m && a[x] === b[y]) {
				x++;
				y++;
			}
			v[max + k] = x;
			if (x >= n && y >= m) break outer;
		}
	}
	// Walk back through the trace to recover the path.
	const ops: string[] = [];
	let x = n;
	let y = m;
	for (let d = trace.length - 1; d >= 0; d--) {
		const t = trace[d]!;
		const k = x - y;
		const prevK = k === -d || (k !== d && t[max + k - 1]! < t[max + k + 1]!) ? k + 1 : k - 1;
		const prevX = t[max + prevK]!;
		const prevY = prevX - prevK;
		while (x > prevX && y > prevY) {
			ops.push('=');
			x--;
			y--;
		}
		if (d > 0) ops.push(x === prevX ? '+' : '-');
		x = prevX;
		y = prevY;
	}
	return ops.reverse();
}

/** Splits lines into changes with context lines around them and gaps of unchanged lines. */
export function hunks(lines: DiffLine[], context = 3): DiffPart[] {
	const keep = new Uint8Array(lines.length);
	lines.forEach((l, i) => {
		if (l.kind === 'same') return;
		for (let k = Math.max(0, i - context); k <= Math.min(lines.length - 1, i + context); k++) keep[k] = 1;
	});
	const parts: DiffPart[] = [];
	for (let i = 0; i < lines.length; ) {
		const kind = keep[i] ? 'lines' : 'gap';
		let j = i;
		while (j < lines.length && (keep[j] ? 'lines' : 'gap') === kind) j++;
		// Folding one or two lines away hides more than it saves.
		const part = { kind: j - i < 3 ? 'lines' : kind, lines: lines.slice(i, j) } as DiffPart;
		const prev = parts[parts.length - 1];
		if (prev && prev.kind === part.kind) prev.lines.push(...part.lines);
		else parts.push(part);
		i = j;
	}
	return parts;
}
