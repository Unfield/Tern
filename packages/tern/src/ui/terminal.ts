// Helpers for Terminal: what a command returns, and its history.

/** What oncommand may return: nothing, lines, or lines that arrive later. */
export type CommandResult = void | undefined | null | string | string[] | AsyncIterable<string> | Iterable<string> | Promise<void | undefined | null | string | string[] | AsyncIterable<string>>;

/** Text as lines: a string is split at newlines, a trailing newline adds no empty line. */
export function toLines(out: string | readonly string[]): string[] {
	const list = typeof out === 'string' ? [out] : out;
	const lines: string[] = [];
	for (const s of list) lines.push(...s.replace(/\r\n/g, '\n').replace(/\n$/, '').split('\n'));
	return lines;
}

export function isAsyncIterable(v: unknown): v is AsyncIterable<string> {
	return v != null && typeof (v as AsyncIterable<string>)[Symbol.asyncIterator] === 'function';
}

export function isPromise(v: unknown): v is PromiseLike<unknown> {
	return v != null && typeof (v as PromiseLike<unknown>).then === 'function';
}

/**
 * Walks command history like a shell: up goes back, down forward, and
 * past the newest entry returns what was typed before walking.
 */
export class History {
	entries: string[];
	/** entries.length while not walking. */
	at: number;
	private draft = '';

	constructor(entries: string[] = []) {
		this.entries = entries;
		this.at = entries.length;
	}

	/** Records a command run, skipping empty ones and repeats of the last. */
	push(cmd: string) {
		if (cmd.trim() && this.entries[this.entries.length - 1] !== cmd) this.entries.push(cmd);
		this.at = this.entries.length;
		this.draft = '';
	}

	/** The entry before, or null at the oldest. current is what the input holds now. */
	up(current: string): string | null {
		if (this.at === 0) return null;
		if (this.at === this.entries.length) this.draft = current;
		this.at--;
		return this.entries[this.at] ?? null;
	}

	/** The entry after, the draft past the newest, or null if not walking. */
	down(): string | null {
		if (this.at >= this.entries.length) return null;
		this.at++;
		return this.at === this.entries.length ? this.draft : (this.entries[this.at] ?? null);
	}
}

/** What a screen reader hears for new output: the first lines, then how many more. */
export function summarize(lines: readonly string[], max: number, more: (n: number) => string): string {
	const shown = lines.slice(0, max).filter((l) => l.trim());
	const rest = lines.length - Math.min(lines.length, max);
	return [...shown, ...(rest > 0 ? [more(rest)] : [])].join('\n');
}
