import { readFileSync } from 'node:fs';
import { afterEach, describe, expect, it } from 'vitest';
import { configureI18n, lowerLabel, tb, useLocale, useLocaleSync } from './i18n.svelte.js';

const de = JSON.parse(readFileSync(new URL('../../../../internal/i18n/builtin.de.json', import.meta.url), 'utf8')) as Record<string, string>;

afterEach(() => configureI18n(null));

describe("Tern's own texts in German", () => {
	it('loads them with the locale, and the app’s messages win', async () => {
		let builtinLoads = 0;
		configureI18n({
			defaultLocale: 'en',
			locales: ['de', 'en'],
			load: {
				de: async () => ({ default: { tern: { ui: { password: { show: 'Kennwort zeigen' } } } } }),
				en: async () => ({ default: {} })
			},
			builtin: {
				de: async () => {
					builtinLoads++;
					return { default: de };
				}
			}
		});
		await useLocale('en');
		expect(builtinLoads).toBe(0);
		expect(tb('tern.ui.pagination.nextLabel')).toBe('Next page');
		await useLocale('de');
		expect(builtinLoads).toBe(1);
		expect(tb('tern.ui.pagination.nextLabel')).toBe('Nächste Seite');
		expect(tb('tern.ui.password.show')).toBe('Kennwort zeigen');
		expect(tb('tern.ui.chat.newMessages', { n: 2 })).toBe('2 neue Nachrichten');
		expect(lowerLabel('E-Mail')).toBe('E-Mail');
		await useLocale('en');
		expect(lowerLabel('Email')).toBe('email');
	});

	it('takes them eagerly on the server', () => {
		configureI18n({ defaultLocale: 'en', messages: { de: { tern: { ui: { spinner: { label: 'Lädt' } } } }, en: {} }, builtinMessages: { de } });
		useLocaleSync('de');
		expect(tb('tern.ui.dialog.close')).toBe('Schließen');
		expect(tb('tern.ui.spinner.label')).toBe('Lädt');
	});

	it('follows the current locale, not the default, for English', async () => {
		// An app whose default is German shows English pages in English,
		// Tern's texts included: they used to come from the German default.
		configureI18n({
			defaultLocale: 'de',
			locales: ['de', 'en', 'en-GB', 'fr'],
			load: {
				de: async () => ({ default: { tern: { ui: { spinner: { label: 'Lädt gerade' } } } } }),
				en: async () => ({ default: {} }),
				'en-GB': async () => ({ default: {} }),
				fr: async () => ({ default: {} })
			},
			builtin: { de: async () => ({ default: de }) }
		});
		await useLocale('en');
		expect(tb('tern.ui.toaster.label')).toBe('Notifications');
		expect(tb('tern.ui.relativeTime.now')).toBe('just now');
		expect(tb('tern.ui.spinner.label')).toBe('Loading'); // the default locale's override is German
		await useLocale('en-GB');
		expect(tb('tern.ui.toaster.label')).toBe('Notifications');
		await useLocale('de');
		expect(tb('tern.ui.toaster.label')).toBe('Benachrichtigungen');
		expect(tb('tern.ui.spinner.label')).toBe('Lädt gerade');
		// A language Tern doesn't speak gets the default locale's, as on the server.
		await useLocale('fr');
		expect(tb('tern.ui.toaster.label')).toBe('Benachrichtigungen');
	});

	it('follows the current locale on the server too', () => {
		configureI18n({ defaultLocale: 'de', messages: { de: {}, en: {} }, builtinMessages: { de } });
		useLocaleSync('en');
		expect(tb('tern.ui.dialog.close')).toBe('Close');
		useLocaleSync('de');
		expect(tb('tern.ui.dialog.close')).toBe('Schließen');
	});
});
