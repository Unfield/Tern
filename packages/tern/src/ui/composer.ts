// The text work of Composer: finding a trigger such as @ or # before the
// caret, and putting the chosen suggestion in its place.
import type { Snippet } from 'svelte';

/**
 * What a character such as @ suggests as the user types after it: people
 * for @, channels for #, emoji for :. The type of the items is the app's.
 */
// The items are the app's own type; any keeps a list of triggers of
// different item types assignable, with item's snippet typed by each.
export type ComposerTrigger<I = any> = {
	/** The character that starts it, at the start of a word. */
	char: string;
	/** The suggestions for what was typed after char, such as "ad" for "@ad". */
	search: (query: string) => I[] | Promise<I[]>;
	/** The text that replaces char and the query, such as "@ada". A space follows it. */
	insert: (item: I) => string;
	/** A suggestion's text, for the list and screen readers; String(item) by default. */
	label?: (item: I) => string;
	/** Draws a suggestion; its label by default. */
	item?: Snippet<[I]>;
	/** Characters typed after char before suggestions show; 0 by default, so @ alone lists everyone. */
	minLength?: number;
	/** Called when a suggestion was inserted, such as to remember a mention's id. */
	onselect?: (item: I) => void;
};

/** A trigger found before the caret: its character, what follows it, and the text it spans. */
export type TriggerMatch = { char: string; query: string; start: number; end: number };

// Characters after which a word starts, besides white space.
const opens = '([{"\'«“‘';

/**
 * The trigger the caret is in: the nearest of chars at the start of the
 * word before the caret, with no space between it and the caret. end is
 * where that word ends, which can be after the caret.
 */
export function findTrigger(text: string, caret: number, chars: string[]): TriggerMatch | null {
	if (!chars.length) return null;
	caret = Math.max(0, Math.min(caret, text.length));
	for (let i = caret - 1; i >= 0; i--) {
		const c = text[i]!;
		if (/\s/.test(c)) return null;
		if (!chars.includes(c)) continue;
		const before = i === 0 ? '' : text[i - 1]!;
		if (before !== '' && !/\s/.test(before) && !opens.includes(before)) {
			// Inside a word, as in an email address or a time: no trigger.
			return null;
		}
		let end = caret;
		while (end < text.length && !/\s/.test(text[end]!)) end++;
		return { char: c, query: text.slice(i + 1, caret), start: i, end };
	}
	return null;
}

/** The text with the match replaced by insertion and a space, and where the caret goes. */
export function applyTrigger(text: string, m: TriggerMatch, insertion: string): { text: string; caret: number } {
	const rest = text.slice(m.end);
	const space = /^\s/.test(rest) ? '' : ' ';
	const head = text.slice(0, m.start) + insertion + space;
	return { text: head + rest, caret: head.length + (space ? 0 : 1) };
}

/** Files from a paste or a drop: the files themselves, not their names as text. */
export function filesOf(data: DataTransfer | null | undefined): File[] {
	if (!data) return [];
	const files = Array.from(data.files ?? []);
	if (files.length) return files;
	const out: File[] = [];
	for (const it of Array.from(data.items ?? [])) {
		if (it.kind !== 'file') continue;
		const f = it.getAsFile();
		if (f) out.push(f);
	}
	return out;
}

/** What Enter does in the composer. */
export type EnterMode = 'send' | 'newline';

/** Whether a key press sends: Enter (not Shift+Enter) with 'send', Ctrl or Cmd+Enter with either. */
export function sends(e: Pick<KeyboardEvent, 'key' | 'shiftKey' | 'ctrlKey' | 'metaKey' | 'altKey' | 'isComposing'>, mode: EnterMode): boolean {
	if (e.key !== 'Enter' || e.isComposing) return false;
	if (e.ctrlKey || e.metaKey) return true;
	return mode === 'send' && !e.shiftKey && !e.altKey;
}

/** What a reply or an edit banner shows: whose message and its text. */
export type ComposerQuote = { id?: string | number; author?: string; text: string };

/** What Composer's onsend gets besides the text. */
export type ComposerSend = {
	/** The pending attachments. */
	files: File[];
	/** The message being answered, when replying. */
	replying: ComposerQuote | null;
	/** The message being changed, when editing: send means save. */
	editing: ComposerQuote | null;
};
