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
});
