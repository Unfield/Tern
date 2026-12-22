import { describe, expect, it } from 'vitest';
import de from './emojibase/emoji-de.js';
import en from './emojibase/emoji-en.js';
import {
	baseEmoji,
	emojiLocale,
	emojiVersionByWidth,
	fold,
	loadEmojiData,
	missingGlyph,
	pickerOf,
	parseEmojiData,
	pushRecent,
	quickReactions,
	readRecent,
	readTone,
	searchEmoji,
	withSkinTone,
	writeRecent,
	writeTone
} from './emoji.js';

const english = parseEmojiData(en);
const german = parseEmojiData(en, de);
const first = (data: typeof english, q: string) => searchEmoji(data, q)[0]?.emoji;
const found = (data: typeof english, q: string) => searchEmoji(data, q).map((e) => e.emoji);

function memory() {
	const m = new Map<string, string>();
	return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), m };
}

describe('the data', () => {
	it('has every category but the components, in Unicode order', () => {
		expect(english.emoji.length).toBeGreaterThan(1800);
		expect(english.emoji[0]!.emoji).toBe('😀');
		expect(new Set(english.emoji.map((e) => e.category))).toEqual(new Set(['smileys', 'people', 'animals', 'food', 'travel', 'activities', 'objects', 'symbols', 'flags']));
		expect(english.emoji.some((e) => e.emoji === '🏽')).toBe(false);
	});
	it('names emoji in German with the German data, and keeps the English name', () => {
		const thumbs = german.byChar.get('👍')!;
		expect(thumbs.name).toBe('Daumen hoch');
		expect(thumbs.en).toBe('thumbs up');
		expect(english.byChar.get('👍')!.name).toBe('thumbs up');
		expect(german.locale).toBe('de');
		expect(english.locale).toBe('en');
	});
	it('finds an emoji by any of its skin tones, and without its variation selector', () => {
		expect(english.byChar.get('👍🏽')?.emoji).toBe('👍');
		expect(english.byChar.get('\u2764')?.emoji).toBe('❤️');
	});
	it('loads German names for German locales only', async () => {
		expect((await loadEmojiData('de-AT')).locale).toBe('de');
		expect((await loadEmojiData('en-GB')).locale).toBe('en');
		expect((await loadEmojiData('fr')).locale).toBe('en');
		expect(await loadEmojiData('de')).toBe(await loadEmojiData('de-CH'));
	});
});

describe('searchEmoji in English', () => {
	it('matches names, tags, shortcodes and emoticons', () => {
		expect(first(english, 'thumbs up')).toBe('👍');
		expect(first(english, 'thumbsup')).toBe('👍');
		expect(first(english, ':+1:')).toBe('👍');
		expect(found(english, 'joy')).toContain('😂');
		expect(first(english, ':D')).toBe('😄');
		expect(first(english, '🎉')).toBe('🎉');
	});
	it('puts a name that is the query first, then names starting with it', () => {
		expect(first(english, 'red heart')).toBe('❤️');
		expect(first(english, 'heart')).toBe('❤️'); // its shortcode is the query
		expect(found(english, 'heart')).toContain('🫀');
		expect(first(english, 'pizza')).toBe('🍕');
	});
	it('needs every word to match, ignores case and finds nothing for nonsense', () => {
		expect(found(english, 'Grinning SQUINTING')).toEqual(['😆']);
		expect(found(english, 'xyzzy')).toEqual([]);
		expect(found(english, '   ')).toEqual([]);
	});
	it('limits the results', () => {
		expect(searchEmoji(english, 'face', 5)).toHaveLength(5);
	});
});

describe('searchEmoji in German', () => {
	it('matches German names and tags', () => {
		expect(first(german, 'Daumen hoch')).toBe('👍');
		expect(found(german, 'herz')).toContain('❤️');
		expect(first(german, 'Pizza')).toBe('🍕');
	});
	it('ignores umlauts and ß', () => {
		expect(found(german, 'fröhlich')).toEqual(found(german, 'frohlich'));
		expect(found(german, 'fröhlich').length).toBeGreaterThan(0);
		expect(found(german, 'Fuß')).toEqual(found(german, 'fuss'));
		expect(found(german, 'Fuß')).toContain('🦶');
	});
	it('still finds English words, names and shortcodes', () => {
		expect(first(german, 'thumbs up')).toBe('👍');
		expect(found(german, 'red heart')).toContain('❤️');
		expect(found(german, 'joy')).toContain('😂');
		expect(first(german, ':+1:')).toBe('👍');
	});
});

describe('skin tones', () => {
	const thumbs = english.byChar.get('👍')!;
	it('uses the variant of the tone, or the emoji itself', () => {
		expect(withSkinTone(thumbs, 0)).toBe('👍');
		expect(withSkinTone(thumbs, 1)).toBe('👍🏻');
		expect(withSkinTone(thumbs, 3)).toBe('👍🏽');
		expect(withSkinTone(thumbs, 5)).toBe('👍🏿');
		expect(withSkinTone(english.byChar.get('🍕')!, 3)).toBe('🍕');
	});
	it('gives people in one emoji the same tone', () => {
		expect(withSkinTone(english.byChar.get('🤝')!, 3)).toBe('🤝🏽');
	});
	it('keeps the default when the system lacks the variant', () => {
		const shake = english.byChar.get('🤝')!;
		expect(shake.skinVersion).toBeGreaterThan(shake.version);
		expect(withSkinTone(shake, 3, shake.version)).toBe('🤝');
	});
	it('strips tones for recents', () => {
		expect(baseEmoji('👍🏽', english)).toBe('👍');
		expect(baseEmoji('👍🏽')).toBe('👍');
		expect(baseEmoji('🤝🏽', english)).toBe('🤝');
		expect(baseEmoji('🍕', english)).toBe('🍕');
	});
	it('stores the tone, and reads garbage as the default', () => {
		const s = memory();
		expect(readTone('t', s)).toBe(0);
		writeTone(4, 't', s);
		expect(readTone('t', s)).toBe(4);
		s.m.set('t', '9');
		expect(readTone('t', s)).toBe(0);
		s.m.set('t', 'dark');
		expect(readTone('t', s)).toBe(0);
		expect(readTone('t', null)).toBe(0);
	});
});

describe('recents', () => {
	it('puts the newest first without repeats, and keeps the limit', () => {
		expect(pushRecent([], '👍')).toEqual(['👍']);
		expect(pushRecent(['😂', '👍', '🎉'], '👍')).toEqual(['👍', '😂', '🎉']);
		expect(pushRecent(['1', '2', '3'], '4', 3)).toEqual(['4', '1', '2']);
		expect(pushRecent(['1'], '2', 0)).toEqual([]);
	});
	it('stores them, and reads missing or broken ones as none', () => {
		const s = memory();
		expect(readRecent('r', s)).toEqual([]);
		writeRecent(['👍', '🎉'], 'r', s);
		expect(readRecent('r', s)).toEqual(['👍', '🎉']);
		s.m.set('r', '{not json');
		expect(readRecent('r', s)).toEqual([]);
		s.m.set('r', '{"a":1}');
		expect(readRecent('r', s)).toEqual([]);
		s.m.set('r', '["👍",3,null,"🎉"]');
		expect(readRecent('r', s)).toEqual(['👍', '🎉']);
		expect(readRecent('r', null)).toEqual([]);
	});
	it('survives a storage that throws', () => {
		const broken = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('full');
			}
		};
		expect(readRecent('r', broken)).toEqual([]);
		expect(() => writeRecent(['👍'], 'r', broken)).not.toThrow();
		expect(() => writeTone(2, 't', broken)).not.toThrow();
	});
});

describe('helpers', () => {
	it('picks German for de locales only', () => {
		expect(emojiLocale('de')).toBe('de');
		expect(emojiLocale('de-AT')).toBe('de');
		expect(emojiLocale('de_CH')).toBe('de');
		expect(emojiLocale('en')).toBe('en');
		expect(emojiLocale('fr')).toBe('en');
		expect(emojiLocale('')).toBe('en');
		expect(emojiLocale(undefined)).toBe('en');
	});
	it('folds case and accents', () => {
		expect(fold('Fröhliches Gesicht')).toBe('frohliches gesicht');
		expect(fold('Straße')).toBe('strasse');
	});
	it('reads the picker Composer and ChatThread are given', () => {
		const Picker = (() => ({})) as unknown as Parameters<typeof pickerOf>[0] & Function;
		expect(pickerOf(undefined)).toBeNull();
		expect(pickerOf(Picker as never)).toEqual({ component: Picker, props: {} });
		expect(pickerOf({ picker: Picker as never, skinTones: true })).toEqual({ component: Picker, props: { skinTones: true } });
	});
	it('exports the quick reactions', () => {
		expect(quickReactions).toEqual(['👍', '❤️', '😂', '🎉', '😮', '🙏']);
	});
});

describe('emojiVersionByWidth', () => {
	const probes = { '1': '😀', '13.1': '😶‍🌫️', '17': '🫪', '18': '🫫' };
	it('takes the newest probe as wide as 😀, as iOS 27 measures them', () => {
		const w: Record<string, number> = { '😀': 36, [missingGlyph]: 35.2, '😶‍🌫️': 36, '🫪': 36, '🫫': 35.2 };
		expect(emojiVersionByWidth(probes, (t) => w[t] ?? 0)).toBe(17);
	});
	it('counts a sequence drawn as several emoji as missing', () => {
		const w: Record<string, number> = { '😀': 36, [missingGlyph]: 30, '😶‍🌫️': 72, '🫪': 30, '🫫': 30 };
		expect(emojiVersionByWidth(probes, (t) => w[t] ?? 0)).toBe(1);
	});
	it('trusts only sequences when a missing glyph is as wide as an emoji', () => {
		const w: Record<string, number> = { '😀': 36, [missingGlyph]: 36, '😶‍🌫️': 36, '🫪': 36, '🫫': 36 };
		expect(emojiVersionByWidth(probes, (t) => w[t] ?? 0)).toBe(13.1);
	});
	it('can’t tell without widths', () => {
		expect(emojiVersionByWidth(probes, () => 0)).toBe(Infinity);
	});
});
