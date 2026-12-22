import type { Messages } from '../index.js';
import { builtin } from './builtin.js';
import { format } from './format.js';

/** A message key from src/locales, or any string when the app has none. */
export type MessageKey = [keyof Messages] extends [never] ? string : keyof Messages & string;

type Flat = Record<string, string>;
type Nested = { [key: string]: string | Nested };

export interface I18nConfig {
	defaultLocale: string;
	locales?: string[];
	/** Client: lazy loaders. */
	load?: Record<string, () => Promise<{ default: Nested }>>;
	/** Server: every locale's messages, eagerly imported. */
	messages?: Record<string, Nested>;
	/**
	 * Client: lazy loaders of Tern's own texts in a locale's language, for
	 * locales Tern translates (English is built in). The app's messages win.
	 */
	builtin?: Record<string, () => Promise<{ default: Flat }>>;
	/** Server: the same texts, eagerly imported. */
	builtinMessages?: Record<string, Flat>;
}

class I18nState {
	locale = $state('');
	messages = $state<Flat>({});
	fallback: Flat = {};
}

const state = new I18nState();
let config: I18nConfig | null = null;
const loaded = new Map<string, Flat>();
const warned = new Set<string>();

function flatten(tree: Nested, prefix = '', out: Flat = {}): Flat {
	for (const [k, v] of Object.entries(tree)) {
		const key = prefix ? `${prefix}.${k}` : k;
		if (typeof v === 'string') out[key] = v;
		else flatten(v, key, out);
	}
	return out;
}

export function configureI18n(c: I18nConfig | null) {
	config = c;
	loaded.clear(); // another app's, or another test's
	if (c?.messages) {
		for (const [l, m] of Object.entries(c.messages)) loaded.set(l, { ...c.builtinMessages?.[l], ...flatten(m) });
	}
}

async function messagesFor(locale: string): Promise<Flat> {
	const hit = loaded.get(locale);
	if (hit) return hit;
	const loader = config?.load?.[locale];
	if (!loader) return {};
	const builtin = config?.builtin?.[locale];
	const [own, tern] = await Promise.all([loader(), builtin?.()]);
	const flat = { ...tern?.default, ...flatten(own.default) };
	loaded.set(locale, flat);
	return flat;
}

/** Loads a locale's messages (and the default's, for fallbacks) and makes it current. */
export async function useLocale(locale: string | undefined): Promise<void> {
	if (!config || !locale) return;
	const [messages, fallback] = await Promise.all([messagesFor(locale), messagesFor(config.defaultLocale)]);
	state.fallback = fallback;
	state.messages = messages;
	state.locale = locale;
	if (typeof document !== 'undefined') document.documentElement.lang = locale;
}

/**
 * Tern Native, for a page rendered on the device without its server: the
 * locale shown, else the first of the phone's languages the app has (by
 * tag, then by language), else the default. Undefined without src/locales.
 */
export function deviceLocale(languages: readonly string[]): string | undefined {
	if (!config) return undefined;
	if (state.locale) return state.locale;
	return pickLocale(languages);
}

/** The first of languages the app has (by tag, then by language), else the default. */
function pickLocale(languages: readonly string[]): string | undefined {
	if (!config) return undefined;
	const have = config.locales?.length ? config.locales : [config.defaultLocale];
	for (const l of languages) {
		const exact = have.find((h) => h.toLowerCase() === l.toLowerCase());
		if (exact) return exact;
		const lang = l.split('-')[0]!.toLowerCase();
		const near = have.find((h) => h.split('-')[0]!.toLowerCase() === lang);
		if (near) return near;
	}
	return config.defaultLocale;
}

/** Synchronous version for the server renderer, where every locale is loaded. */
export function useLocaleSync(locale: string | undefined) {
	if (!config || !locale) return;
	state.fallback = loaded.get(config.defaultLocale) ?? {};
	state.messages = loaded.get(locale) ?? {};
	state.locale = locale;
}

/**
 * Translates a message from src/locales into the current locale:
 *
 * ```svelte
 * <h1>{t('welcome', { name: data.user })}</h1>
 * <p>{t('todos.left', { count: data.left })}</p>
 * ```
 *
 * Messages use ICU syntax for placeholders, plurals and selects. A message
 * missing from the current locale falls back to the default locale, and
 * then to the key.
 */
export function t(key: MessageKey, params?: Record<string, unknown>): string {
	const message = state.messages[key] ?? state.fallback[key];
	if (message === undefined) {
		if (import.meta.env?.DEV && !warned.has(key)) {
			warned.add(key);
			console.warn(`[tern] missing message "${key}"`);
		}
		return key;
	}
	return format(state.locale || config?.defaultLocale || 'en', message, params);
}

/**
 * Translates one of Tern's own texts, such as Tern UI's labels and the
 * validation messages, into the current locale, as the server's TB does:
 * the app's message for key in src/locales, else Tern's own text in the
 * locale's language (English is always there, German loads with the
 * locale), else the app's message in the default locale, else Tern's text
 * in that, else Tern's English. Their keys start with "tern.".
 */
export function tb(key: string, params?: Record<string, unknown>): string {
	// Tern's English is in the runtime rather than in the locale's messages,
	// so an English locale has to look there before the default locale's.
	const english = (state.locale || 'en').toLowerCase().split(/[-_]/)[0] === 'en';
	const message = state.messages[key] ?? (english ? builtin[key] : undefined) ?? state.fallback[key] ?? builtin[key] ?? key;
	return format(state.locale || config?.defaultLocale || 'en', message, params);
}

/**
 * Lowercases a label for use inside a sentence, as in {fieldLower} of the
 * validation messages, except in German, which capitalizes nouns. Matches
 * i18n.Lower in Go.
 */
export function lowerLabel(s: string): string {
	const lang = (state.locale || config?.defaultLocale || '').toLowerCase().split(/[-_]/)[0];
	return lang === 'de' || lang === 'lb' ? s : s.toLowerCase();
}

/** The current locale and the ones the app supports. */
export const i18n = {
	/** The current locale, such as "de", or "" if the app has no src/locales. */
	get locale(): string {
		return state.locale;
	},
	/** Every locale in src/locales. */
	get locales(): string[] {
		return config?.locales ?? Object.keys(config?.messages ?? {});
	},
	/** The locale used for missing messages. */
	get defaultLocale(): string {
		return config?.defaultLocale ?? '';
	}
};

/**
 * Tern Native's side of setLocale (@ternkit/tern/native registers it): makes
 * locale the app's language in Go and the host, and returns the languages
 * navigator.languages now has.
 */
type NativeLocale = (locale: string) => Promise<readonly string[]>;
let nativeLocale: NativeLocale | null = null;

/** @internal */
export function setNativeLocale(fn: NativeLocale | null): void {
	nativeLocale = fn;
}

/**
 * Switches the user to another locale, such as the language of their
 * account, and reloads the page's data; "" goes back to the browser's or the
 * phone's language.
 *
 * In a browser it stores the locale in the locale cookie, which the server
 * prefers over Accept-Language. For locales in the URL (a lang route
 * parameter), link to the other URL instead.
 *
 * In a Tern Native app it is the app's language from then on, also after a
 * restart, and works without src/locales too: it comes first in
 * navigator.languages and in what the app asks its server for
 * (Accept-Language), Intl formats in it by default, Tern's own texts and
 * src/locales' messages switch at once, and the system's own sheets (the
 * photo library, the camera, the file picker) follow it, on iOS from the
 * next launch. See docs/native/device-apis.md.
 */
export async function setLocale(locale: string, base = ''): Promise<void> {
	if (nativeLocale) {
		const languages = await nativeLocale(locale);
		// Pages rendered on the device keep the locale shown: show the new one.
		const l = pickLocale(languages);
		if (l) await useLocale(l);
	} else if (locale) {
		document.cookie = `locale=${encodeURIComponent(locale)}; path=${base || '/'}; max-age=31536000; samesite=lax`;
	} else {
		document.cookie = `locale=; path=${base || '/'}; max-age=0; samesite=lax`;
	}
	const { invalidateAll } = await import('./router.svelte.js');
	await invalidateAll();
}
