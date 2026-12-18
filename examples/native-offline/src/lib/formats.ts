// Numbers and dates as an app formats them, for the formats page: in
// the phone's locale and zone (no locale given), and in fixed locales,
// which TestFormats checks against what Node prints. Tern Native has no
// platform Intl: Tern's own formats them, from CLDR's data.

/** Saturday 31 January 2026, 14:05:09 UTC. */
export const SAMPLE = Date.UTC(2026, 0, 31, 14, 5, 9);

const UTC = { timeZone: 'UTC' } as const;

/** The phone's defaults: its locale, zone and their formats. */
export function local(): [string, string][] {
	const d = new Date(SAMPLE);
	const o = new Intl.DateTimeFormat().resolvedOptions();
	return [
		['Locale', o.locale],
		['Time zone', o.timeZone],
		['Number', (2762.09).toLocaleString()],
		['Amount', (2762.09).toLocaleString(undefined, { style: 'currency', currency: 'EUR' })],
		['Date', d.toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' })],
		['Date and time', d.toLocaleString()],
		['Time', d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })]
	];
}

/** The same in a locale, in UTC. */
export function inLocale(l: string): [string, string][] {
	const d = new Date(SAMPLE);
	return [
		['Amount', (2762.09).toLocaleString(l, { style: 'currency', currency: 'EUR' })],
		['Whole euros', (1234.5).toLocaleString(l, { style: 'currency', currency: 'EUR', minimumFractionDigits: 0, maximumFractionDigits: 0 })],
		['Change', (-3.25).toLocaleString(l, { maximumFractionDigits: 1, signDisplay: 'always' })],
		['Count', (1234567).toLocaleString(l)],
		['Share', (0.256).toLocaleString(l, { style: 'percent' })],
		['Date', d.toLocaleDateString(l, { ...UTC, day: 'numeric', month: 'long', year: 'numeric' })],
		['Short date', d.toLocaleDateString(l, { ...UTC, day: 'numeric', month: 'short', year: 'numeric' })],
		['Month', d.toLocaleDateString(l, { ...UTC, month: 'long' })],
		['Timestamp', d.toLocaleString(l, { ...UTC, day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })],
		['Time', d.toLocaleTimeString(l, UTC)],
		['Full', new Intl.DateTimeFormat(l, { ...UTC, dateStyle: 'full', timeStyle: 'short' }).format(d)],
		['Yesterday', new Intl.RelativeTimeFormat(l, { numeric: 'auto' }).format(-1, 'day')],
		['In 3 hours', new Intl.RelativeTimeFormat(l).format(3, 'hour')],
		['Plural of 1', new Intl.PluralRules(l).select(1)],
		['List', new Intl.ListFormat(l).format(['Milch', 'Brot', 'Äpfel'])],
		['Sorted', ['Zebra', 'Äpfel', 'apfel', 'Öl', 'Ofen'].sort(new Intl.Collator(l).compare).join(' ')]
	];
}

/** The locales the page shows besides the phone's. */
export const LOCALES = ['de-DE', 'en-US', 'fr-FR', 'en-GB', 'es-ES', 'it-IT', 'nl-NL', 'ja-JP'];
