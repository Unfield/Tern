import type { Component } from 'svelte';

// EmojiPicker's logic: the data, loaded when a picker opens, search in the
// page's language and English, recently used emoji and skin tones. The
// data comes from emojibase-data 18.0.0 (MIT), trimmed by
// scripts/emoji-data.mjs into ./emojibase.

/** The reactions a chat offers first: 👍 ❤️ 😂 🎉 😮 🙏. */
export const quickReactions: readonly string[] = ['👍', '❤️', '😂', '🎉', '😮', '🙏'];

/** The emoji categories, in the order the picker shows them. */
export const emojiCategories = ['smileys', 'people', 'animals', 'food', 'travel', 'activities', 'objects', 'symbols', 'flags'] as const;
export type EmojiCategory = (typeof emojiCategories)[number];
// emojibase's group numbers; 2 (components) isn't shown.
const groups: Record<number, EmojiCategory> = { 0: 'smileys', 1: 'people', 3: 'animals', 4: 'food', 5: 'travel', 6: 'activities', 7: 'objects', 8: 'symbols', 9: 'flags' };

/** A skin tone: 0 is the default yellow, 1 to 5 light to dark. */
export type SkinTone = 0 | 1 | 2 | 3 | 4 | 5;

export type Emoji = {
	/** The emoji, without a skin tone. */
	emoji: string;
	/** Its name in the data's language, such as "Daumen hoch". */
	name: string;
	/** Its English name, such as "thumbs up". */
	en: string;
	category: EmojiCategory;
	/** The Emoji version that added it. */
	version: number;
	/** Shortcodes without colons, such as "thumbsup" and "+1". */
	shortcodes: string[];
	/** The five skin tone variants, light to dark, if it has them. */
	skins?: string[];
	/** The Emoji version of the skin tone variants. */
	skinVersion?: number;
	/** Emoticons that stand for it, such as ":D". */
	emoticons?: string[];
	/** Its place in the Unicode order. */
	order: number;
	/** The words search matches, lowercased, without accents. */
	words: string[];
	/** name and en, lowercased, without accents. */
	names: string[];
};

export type EmojiData = {
	/** The language of the names: "de" or "en". */
	locale: string;
	emoji: Emoji[];
	/** Each emoji by its character, with and without skin tones. */
	byChar: Map<string, Emoji>;
	/** The first emoji of each Emoji version, to check which ones the system draws. */
	probes: Record<string, string>;
};

/** What a pick gives besides the emoji: its entry, and the skin tone used. */
export type EmojiPick = { emoji: string; name: string; tone: SkinTone; entry: Emoji | undefined };

/** The language EmojiPicker names and searches emoji in: "de" for German locales, else "en". */
export function emojiLocale(locale: string | undefined): 'de' | 'en' {
	return (locale ?? '').toLowerCase().split(/[-_]/)[0] === 'de' ? 'de' : 'en';
}

/** Lowercases and drops accents, so "Gesicht" matches "gesicht" and "fröhlich" "frohlich". */
export function fold(s: string): string {
	return s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/ß/g, 'ss');
}

const split = (s: string) => fold(s).split(/[\s_:,.()’'!-]+/).filter(Boolean);

type Row = [string, number, number, string, string, string, string?, number?, string?];

/** Builds the data from the generated JSON; exported for tests. */
export function parseEmojiData(enJson: string, deJson?: string): EmojiData {
	const en = JSON.parse(enJson) as { probes: Record<string, string>; e: Row[] };
	const de = deJson ? (JSON.parse(deJson) as { e: [string, string][] }) : null;
	const emoji: Emoji[] = [];
	const byChar = new Map<string, Emoji>();
	en.e.forEach(([char, group, version, label, tags, codes, skins, skinVersion, emoticons], i) => {
		const local = de?.e[i];
		const name = local?.[0] ?? label;
		const shortcodes = codes ? codes.split(' ') : [];
		const set = new Set([...split(label), ...split(tags), ...shortcodes.flatMap(split)]);
		if (local) for (const w of [...split(local[0]), ...split(local[1])]) set.add(w);
		const e: Emoji = {
			emoji: char,
			name,
			en: label,
			category: groups[group] ?? 'symbols',
			version,
			shortcodes,
			order: i,
			words: [...set],
			names: local ? [fold(name), fold(label)] : [fold(label)]
		};
		if (skins) {
			e.skins = skins.split(' ');
			e.skinVersion = skinVersion;
		}
		if (emoticons) e.emoticons = emoticons.split(' ');
		emoji.push(e);
		byChar.set(char, e);
		// The same emoji without its variation selector, as apps store it.
		const bare = char.replace(/\uFE0F/g, '');
		if (bare !== char && !byChar.has(bare)) byChar.set(bare, e);
		for (const s of e.skins ?? []) byChar.set(s, e);
	});
	return { locale: de ? 'de' : 'en', emoji, byChar, probes: en.probes };
}

const cache = new Map<string, Promise<EmojiData>>();

/**
 * Loads the emoji data for a locale: English always, German names and tags
 * as well on German pages. The data is split into chunks of its own, so it
 * downloads only when a picker first opens.
 */
export function loadEmojiData(locale: string | undefined): Promise<EmojiData> {
	const lang = emojiLocale(locale);
	let p = cache.get(lang);
	if (!p) {
		p = Promise.all([import('./emojibase/emoji-en.js'), lang === 'de' ? import('./emojibase/emoji-de.js') : null]).then(([en, de]) =>
			parseEmojiData(en.default, de?.default)
		);
		p.catch(() => cache.delete(lang));
		cache.set(lang, p);
	}
	return p;
}

/**
 * Finds emoji by name, tag, shortcode or emoticon: each word of the query
 * must start a word of the emoji's, in the data's language or in English.
 * The best matches come first: a name that is the query, then names that
 * start with it, then the rest in Unicode order.
 */
export function searchEmoji(data: EmojiData | Emoji[], query: string, limit = Infinity): Emoji[] {
	const list = Array.isArray(data) ? data : data.emoji;
	const raw = query.trim();
	if (!raw) return [];
	const q = fold(raw.replace(/^:+|:+$/g, ''));
	const tokens = split(raw);
	const scored: { e: Emoji; score: number }[] = [];
	for (const e of list) {
		let score = -1;
		if (e.emoji === raw || e.emoticons?.includes(raw)) score = 0;
		else if (tokens.length && tokens.every((t) => e.words.some((w) => w.startsWith(t)))) {
			if (e.names.includes(q) || e.shortcodes.includes(q)) score = 1;
			else if (e.names.some((n) => n.startsWith(q))) score = 2;
			else if (e.names.some((n) => split(n).some((w) => w.startsWith(tokens[0]!)))) score = 3;
			else score = 4;
		}
		if (score >= 0) scored.push({ e, score });
	}
	scored.sort((a, b) => a.score - b.score || a.e.order - b.e.order);
	return scored.slice(0, limit).map((s) => s.e);
}

/** The emoji in a skin tone: its variant when it has one, else itself. */
export function withSkinTone(e: Emoji, tone: SkinTone | number, maxVersion = Infinity): string {
	if (!tone || !e.skins || (e.skinVersion ?? 0) > maxVersion) return e.emoji;
	return e.skins[tone - 1] ?? e.emoji;
}

/** The emoji without a skin tone modifier, as recents store it. */
export function baseEmoji(emoji: string, data?: EmojiData): string {
	const hit = data?.byChar.get(emoji);
	if (hit) return hit.emoji;
	return emoji.replace(/[\u{1F3FB}-\u{1F3FF}]/gu, '');
}

/** Puts an emoji first in a list of recently used ones, without repeats, keeping at most limit. */
export function pushRecent(list: readonly string[], emoji: string, limit = 24): string[] {
	return [emoji, ...list.filter((e) => e !== emoji)].slice(0, Math.max(0, limit));
}

/** The localStorage keys of the recents and the skin tone. */
export const emojiStorageKeys = { recent: 'tern.emoji.recent', tone: 'tern.emoji.tone' } as const;

type Store = Pick<Storage, 'getItem' | 'setItem'>;
const storage = (): Store | null => {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
};

/** Reads stored recents; [] if there are none or they don't parse. */
export function readRecent(key: string = emojiStorageKeys.recent, store: Store | null = storage()): string[] {
	try {
		const v = JSON.parse(store?.getItem(key) ?? '[]');
		return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
	} catch {
		return [];
	}
}

export function writeRecent(list: readonly string[], key: string = emojiStorageKeys.recent, store: Store | null = storage()) {
	try {
		store?.setItem(key, JSON.stringify(list));
	} catch {
		// Private mode or full: recents last for the page.
	}
}

/** Reads the stored skin tone; 0 if there is none. */
export function readTone(key: string = emojiStorageKeys.tone, store: Store | null = storage()): SkinTone {
	try {
		const n = Number(store?.getItem(key) ?? 0);
		return (Number.isInteger(n) && n >= 0 && n <= 5 ? n : 0) as SkinTone;
	} catch {
		return 0;
	}
}

export function writeTone(tone: SkinTone, key: string = emojiStorageKeys.tone, store: Store | null = storage()) {
	try {
		store?.setItem(key, String(tone));
	} catch {
		// As writeRecent.
	}
}

let supported: number | undefined;

/**
 * The newest Emoji version the system's font draws, found by drawing the
 * first emoji of each version on a canvas: a missing glyph is a gray box,
 * or two emoji side by side for a sequence. Infinity where it can't tell.
 */
export function supportedEmojiVersion(probes: Record<string, string>): number {
	if (supported !== undefined) return supported;
	supported = Infinity;
	if (typeof document === 'undefined') return supported;
	try {
		const canvas = document.createElement('canvas');
		canvas.width = canvas.height = 40;
		const ctx = canvas.getContext('2d', { willReadFrequently: true });
		if (!ctx || typeof ctx.getImageData !== 'function') return supported;
		ctx.font = '24px "Apple Color Emoji","Segoe UI Emoji","Noto Color Emoji","Twemoji Mozilla",sans-serif';
		ctx.textBaseline = 'top';
		const one = ctx.measureText('😀').width;
		const draws = (e: string) => {
			if (one > 0 && ctx.measureText(e).width > one * 1.5) return false;
			ctx.clearRect(0, 0, 40, 40);
			ctx.fillText(e, 4, 4);
			const px = ctx.getImageData(0, 0, 40, 40).data;
			for (let i = 0; i < px.length; i += 4) {
				const [r, g, b, a] = [px[i]!, px[i + 1]!, px[i + 2]!, px[i + 3]!];
				if (a > 0 && (Math.abs(r - g) > 24 || Math.abs(g - b) > 24 || Math.abs(r - b) > 24)) return true;
			}
			return false;
		};
		if (!draws('😀')) return supported; // no color emoji to tell by
		const versions = Object.keys(probes)
			.map(Number)
			.sort((a, b) => b - a);
		for (const v of versions) {
			if (draws(probes[String(v)]!)) return (supported = v);
		}
		supported = 1;
	} catch {
		// Leave it at Infinity.
	}
	return supported;
}

/** A code point no font draws as an emoji, for the width of a missing glyph. */
export const missingGlyph = '\u{1FAFF}';

/**
 * The newest Emoji version the system draws, from the widths text gets
 * where there is no canvas to draw on, as in Tern Native, whose layout
 * measures text with the system's fonts. width is the width of a text at
 * one size. A probe is drawn when it is as wide as 😀: a sequence the
 * system doesn't know is several emoji side by side, a single emoji it
 * doesn't know the missing glyph's box, which counts only when that is
 * another width. Infinity where it can't tell.
 */
export function emojiVersionByWidth(probes: Record<string, string>, width: (text: string) => number): number {
	const one = width('😀');
	if (!(one > 0)) return Infinity;
	// The system's emoji are all one width; a missing glyph's box is close
	// to it on iOS (35.2 against 36 at 32px), so the match is a near one.
	const alike = (w: number) => Math.abs(w - one) <= Math.max(0.25, one * 0.01);
	const tofu = width(missingGlyph);
	const telling = tofu > 0 && !alike(tofu);
	const versions = Object.keys(probes)
		.map(Number)
		.sort((a, b) => b - a);
	for (const v of versions) {
		const e = probes[String(v)]!;
		const single = [...e.replace(/\uFE0F/g, '')].length === 1;
		if (alike(width(e)) && (telling || !single)) return v;
	}
	return 1;
}

/** Remembers the version found by emojiVersionByWidth, for the pickers opened later. */
export function setSupportedEmojiVersion(v: number) {
	supported = v;
}

/** The props of EmojiPicker that Composer and ChatThread pass through. */
export type EmojiPickerOptions = {
	onpick?: (emoji: string, pick: EmojiPick) => void;
	recent?: string[];
	onrecent?: (recent: string[]) => void;
	recentLimit?: number;
	skinTones?: boolean;
	skinTone?: SkinTone;
	onskintone?: (tone: SkinTone) => void;
	storage?: boolean;
	locale?: string;
	columns?: number;
	label?: string;
	sheet?: boolean | 'auto';
	class?: string;
};
type PickerComponent = Component<EmojiPickerOptions & { anchor?: Element | { x: number; y: number }; open?: boolean; side?: 'top' | 'bottom' | 'left' | 'right'; align?: 'start' | 'center' | 'end'; onclose?: () => void }, {}, 'open' | 'recent' | 'skinTone'>;

/**
 * Composer's and ChatThread's emoji prop: the EmojiPicker component, or it
 * with its props as { picker: EmojiPicker, skinTones: true }.
 */
export type ComposerEmoji = PickerComponent | ({ picker: PickerComponent } & EmojiPickerOptions);

/** The component and props of a ComposerEmoji. */
export function pickerOf(e: ComposerEmoji | undefined): { component: PickerComponent; props: EmojiPickerOptions } | null {
	if (!e) return null;
	if (typeof e === 'function') return { component: e, props: {} };
	const { picker, ...props } = e;
	return { component: picker, props };
}
