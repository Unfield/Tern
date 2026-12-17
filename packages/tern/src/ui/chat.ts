// Lists of things that happened, by day: the messages of ChatThread and
// the notifications of NotificationInbox.
import { toTime } from './time.js';

export type ChatID = string | number;

export type ChatAuthor = { id: ChatID; name: string; avatar?: string | null };

export type ChatMessage = {
	id: ChatID;
	author: ChatAuthor;
	text: string;
	/** When it was sent: a Date, a timestamp in milliseconds or an ISO string. */
	at: Date | number | string;
	/** sending while it's on its way, failed if it didn't arrive. */
	status?: 'sending' | 'sent' | 'failed';
};

/** A row of a chat: a day's separator, or a message with its place in its group. */
export type ChatItem =
	| { kind: 'day'; key: string; day: string }
	| { kind: 'message'; key: string; message: ChatMessage; own: boolean; first: boolean; last: boolean };

/** The local calendar day of a time, "2026-12-17". */
export function localDay(t: number): string {
	const d = new Date(t);
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

/** today, yesterday or null for a local day, as seen at now. */
export function relativeDay(day: string, now: number): 'today' | 'yesterday' | null {
	if (day === localDay(now)) return 'today';
	const y = new Date(now);
	y.setDate(y.getDate() - 1);
	return day === localDay(y.getTime()) ? 'yesterday' : null;
}

/**
 * The rows of a chat: a separator before each new day, and messages
 * grouped while one author writes without a pause of more than gap
 * minutes. first and last mark a group's ends, where the name and the
 * time go.
 */
export function chatItems(messages: ChatMessage[], me: ChatID | undefined, gap = 5): ChatItem[] {
	const out: ChatItem[] = [];
	let day = '';
	let prev: { author: ChatID; t: number } | null = null;
	let open: Extract<ChatItem, { kind: 'message' }> | null = null;
	for (const m of messages) {
		const t = toTime(m.at);
		const d = localDay(t);
		if (d !== day) {
			day = d;
			out.push({ kind: 'day', key: `day-${d}`, day: d });
			prev = null;
		}
		const together = !!prev && prev.author === m.author.id && t - prev.t <= gap * 60_000;
		if (!together && open) open.last = true;
		const item = { kind: 'message' as const, key: `m-${m.id}`, message: m, own: me !== undefined && m.author.id === me, first: !together, last: false };
		out.push(item);
		open = item;
		prev = { author: m.author.id, t };
	}
	if (open) open.last = true;
	return out;
}

/** Groups things by their local day, newest day first, keeping their order within a day. */
export function byDay<T>(items: T[], at: (item: T) => Date | number | string): { day: string; items: T[] }[] {
	const groups: { day: string; items: T[] }[] = [];
	const index = new Map<string, number>();
	for (const it of items) {
		const d = localDay(toTime(at(it)));
		let i = index.get(d);
		if (i === undefined) {
			i = groups.length;
			index.set(d, i);
			groups.push({ day: d, items: [] });
		}
		groups[i]!.items.push(it);
	}
	return groups.sort((a, b) => (a.day < b.day ? 1 : a.day > b.day ? -1 : 0));
}
