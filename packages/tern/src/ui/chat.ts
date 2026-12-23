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
	/**
	 * sending while it's on its way, failed if it didn't arrive; sent, delivered and read after. My messages'
	 * delivered and read show under the last of them (see ChatThread's status).
	 */
	status?: 'sending' | 'sent' | 'delivered' | 'read' | 'failed';
	/**
	 * What the message snippet draws: true for only an image or a video, which is then the bubble itself, with
	 * rounded corners and its time on it; 'top' for an image or a video with text under it, at the bubble's top
	 * edge. ChatThread tells by itself when a snippet draws nothing but an img, video or picture; false turns that off.
	 */
	media?: boolean | 'top';
	/** The message it answers: its id, or its id with its author and text for when it isn't loaded. */
	replyTo?: ChatID | ChatQuote;
	/** Reactions under the message, in the order shown. */
	reactions?: ChatReaction[];
	/** Changed after it was sent: true, or when. */
	edited?: boolean | Date | number | string;
	/** Deleted: shown as a placeholder, without its text, reactions or actions. */
	deleted?: boolean;
	/** Pinned to the conversation: the menus then offer Unpin. */
	pinned?: boolean;
};

/** A message another one answers, as far as the app knows it. */
export type ChatQuote = { id: ChatID; author?: ChatAuthor; text?: string };

/** A reaction: an emoji or a short text, how many gave it, and whether I did. */
export type ChatReaction = {
	key: string;
	count: number;
	mine?: boolean;
	/** Who reacted, for the chip's label, such as "Ada, Grace". */
	by?: string;
};

/** How far a reader has read: up to and including message. */
export type ChatRead = { author: ChatAuthor; message: ChatID };

/**
 * A row of a chat: a day's separator, or a message with its place in its
 * group. pause marks the last message before the conversation pauses: the
 * next message, of anyone, comes more than gap minutes later, on another
 * day, or not yet.
 */
export type ChatItem =
	| { kind: 'day'; key: string; day: string }
	| { kind: 'message'; key: string; message: ChatMessage; own: boolean; first: boolean; last: boolean; pause: boolean };

/**
 * Which messages show their time under them: 'pause' the last before the
 * conversation pauses for more than gap minutes (so a quick exchange shows
 * one time), 'group' the last of each group of one author's messages,
 * 'every' each one.
 */
export type ChatTimes = 'pause' | 'group' | 'every';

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
 * avatar go; pause marks where the conversation pauses.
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
		const soon = !!prev && t - prev.t <= gap * 60_000;
		const together = soon && prev!.author === m.author.id;
		if (!together && open) open.last = true;
		if (!soon && open) open.pause = true;
		const item = { kind: 'message' as const, key: `m-${m.id}`, message: m, own: me !== undefined && m.author.id === me, first: !together, last: false, pause: false };
		out.push(item);
		open = item;
		prev = { author: m.author.id, t };
	}
	if (open) open.last = open.pause = true;
	return out;
}

/** The id a reply points at. */
export function replyId(m: ChatMessage): ChatID | undefined {
	const r = m.replyTo;
	return r === undefined || r === null ? undefined : typeof r === 'object' ? r.id : r;
}

/**
 * The quote a reply shows: the original from the loaded messages, else
 * what the reply carries about it.
 */
export function quoteOf(m: ChatMessage, byId: Map<ChatID, ChatMessage>): { id: ChatID; author?: ChatAuthor; text?: string; deleted?: boolean } | null {
	const id = replyId(m);
	if (id === undefined) return null;
	const o = byId.get(id);
	if (o) return { id, author: o.author, text: o.text, deleted: o.deleted };
	return typeof m.replyTo === 'object' && m.replyTo ? { ...m.replyTo } : { id };
}

/** The last of my messages that isn't deleted, or undefined: where ChatThread shows delivered or read. */
export function lastOwn(messages: ChatMessage[], me: ChatID | undefined): ChatMessage | undefined {
	if (me === undefined) return undefined;
	for (let i = messages.length - 1; i >= 0; i--) {
		const m = messages[i]!;
		if (m.author.id === me && !m.deleted) return m;
	}
	return undefined;
}

/** Whether the messages are from more than one person besides me: a group, whose messages show their authors' names. */
export function manyAuthors(messages: ChatMessage[], me: ChatID | undefined): boolean {
	let one: ChatID | undefined;
	for (const m of messages) {
		if (m.author.id === me) continue;
		if (one === undefined) one = m.author.id;
		else if (m.author.id !== one) return true;
	}
	return false;
}

/**
 * What a message's content is, from its bubble's elements: 'only' when it is
 * nothing but images or videos (an img, video or picture, alone or in a
 * wrapper of its own, such as a link), 'top' when one comes first and text
 * or more follows, else null. The lead is that first image or video. skip
 * tells which elements aren't content, such as screen reader text.
 */
export function mediaKind(el: Element, skip: (e: Element) => boolean): { kind: 'only' | 'top'; lead: Element } | null {
	// firstChild and nextSibling rather than childNodes, which Tern Native's nodes don't have.
	const content = (p: Node) => {
		const out: Node[] = [];
		for (let n = p.firstChild; n; n = n.nextSibling) {
			if (n.nodeType === 1 ? !skip(n as Element) : n.nodeType === 3 && (n.textContent ?? '').trim() !== '') out.push(n);
		}
		return out;
	};
	const isMedia = (n: Node) => n.nodeType === 1 && MEDIA.has((n as Element).tagName.toLowerCase());
	// The image a node is, or holds as its only content.
	const alone = (n: Node | undefined): Element | null => {
		while (n && n.nodeType === 1) {
			if (isMedia(n)) return n as Element;
			const kids = content(n);
			if (kids.length !== 1) return null;
			n = kids[0];
		}
		return null;
	};
	// The image a node is, or starts with.
	const first = (n: Node | undefined): Element | null => {
		while (n && n.nodeType === 1) {
			if (isMedia(n)) return n as Element;
			n = content(n)[0];
		}
		return null;
	};
	const nodes = content(el);
	if (!nodes.length) return null;
	const lead = alone(nodes[0]);
	if (lead && nodes.every((n) => alone(n))) return { kind: 'only', lead };
	const top = lead ?? first(nodes[0]);
	return top ? { kind: 'top', lead: top } : null;
}
const MEDIA = new Set(['img', 'video', 'picture']);

/** The readers to show under each message: each reader once, at the last message they read, without me. */
export function readsByMessage(reads: ChatRead[] | undefined, me: ChatID | undefined): Map<ChatID, ChatAuthor[]> {
	const out = new Map<ChatID, ChatAuthor[]>();
	const seen = new Set<ChatID>();
	for (const r of reads ?? []) {
		if (r.author.id === me || seen.has(r.author.id)) continue;
		seen.add(r.author.id);
		const list = out.get(r.message);
		if (list) list.push(r.author);
		else out.set(r.message, [r.author]);
	}
	return out;
}

/** Which text says who is typing, with its parameters: one, two, or two and n others. */
export function typingText(names: string[]): { key: 'typingOne' | 'typingTwo' | 'typingMany'; params: Record<string, string | number> } | null {
	if (names.length === 0) return null;
	if (names.length === 1) return { key: 'typingOne', params: { name: names[0]! } };
	if (names.length === 2) return { key: 'typingTwo', params: { a: names[0]!, b: names[1]! } };
	return { key: 'typingMany', params: { a: names[0]!, b: names[1]!, n: names.length - 2 } };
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

/** What ChatThread's onsend gets besides the text. */
export type ChatSend = {
	/** The message this one answers, when the reader chose Reply. */
	replyTo?: ChatMessage;
	/** Files from the composer's attach button, a drop or a paste. */
	files: File[];
};
