import { afterEach, describe, expect, it } from 'vitest';
import { IntlShim, installIntl, setIntlDefaults } from './intl.js';

const shim = IntlShim as unknown as typeof Intl;
// The data is CLDR 47 (Node 24's ICU 77). Comparing with the running
// Node's own Intl only means something when it has the same CLDR; an older
// Node (CI runs 22) formats some cases differently, and WANT below, written
// from Node 24, still checks the shim everywhere.
const SAME_CLDR = (process.versions as Record<string, string | undefined>).cldr?.split('.')[0] === '47';

const LOCALES = ['en-US', 'en-GB', 'de-DE', 'de-AT', 'de-CH', 'fr-FR', 'es-ES', 'it-IT', 'nl-NL', 'pt-BR', 'ja-JP'];

/**
 * Runs f with the shim installed as Intl and the locale methods it
 * patches (toLocaleString, localeCompare, …), then puts Node's back.
 */
function withShim<T>(f: () => T): T {
	const saved: [object, string, PropertyDescriptor][] = [];
	for (const [proto, names] of [
		[Number.prototype, ['toLocaleString']],
		[BigInt.prototype, ['toLocaleString']],
		[Date.prototype, ['toLocaleString', 'toLocaleDateString', 'toLocaleTimeString']],
		[Array.prototype, ['toLocaleString']],
		[String.prototype, ['localeCompare']]
	] as const) {
		for (const n of names) saved.push([proto, n, Object.getOwnPropertyDescriptor(proto, n)!]);
	}
	const intl = globalThis.Intl;
	installIntl(globalThis as unknown as Record<string, unknown>);
	try {
		return f();
	} finally {
		for (const [proto, n, d] of saved) Object.defineProperty(proto, n, d);
		globalThis.Intl = intl;
	}
}

// The cases an app formats with, as the engines without Intl run them:
// through Number's and Date's locale methods and the Intl constructors.
const t = Date.UTC(2026, 0, 31, 14, 5, 9);
const U = { timeZone: 'UTC' };
const CASES: Record<string, (l: string) => string> = {
	currency: (l) => (2762.09).toLocaleString(l, { style: 'currency', currency: 'EUR' }),
	'currency negative': (l) => (-2762.09).toLocaleString(l, { style: 'currency', currency: 'EUR' }),
	'currency no cents': (l) => (1234.5).toLocaleString(l, { style: 'currency', currency: 'EUR', minimumFractionDigits: 0, maximumFractionDigits: 0 }),
	'currency USD': (l) => (12).toLocaleString(l, { style: 'currency', currency: 'USD' }),
	'sign always': (l) => (0.5).toLocaleString(l, { maximumFractionDigits: 1, signDisplay: 'always' }),
	'sign always negative': (l) => (-3.25).toLocaleString(l, { maximumFractionDigits: 1, signDisplay: 'always' }),
	grouping: (l) => (1234567.891).toLocaleString(l),
	'four digits': (l) => (1234).toLocaleString(l),
	percent: (l) => (0.256).toLocaleString(l, { style: 'percent' }),
	compact: (l) => (1234567).toLocaleString(l, { notation: 'compact' }),
	'date long': (l) => new Date(t).toLocaleDateString(l, { ...U, day: 'numeric', month: 'long', year: 'numeric' }),
	'date short': (l) => new Date(t).toLocaleDateString(l, { ...U, day: 'numeric', month: 'short', year: 'numeric' }),
	month: (l) => new Date(t).toLocaleDateString(l, { ...U, month: 'long' }),
	'date and time': (l) => new Date(t).toLocaleString(l, { ...U, day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }),
	'weekday and time': (l) => new Date(t).toLocaleString(l, { ...U, weekday: 'short', hour: 'numeric', minute: '2-digit' }),
	toLocaleString: (l: string) => new Date(t).toLocaleString(l, U),
	toLocaleDateString: (l) => new Date(t).toLocaleDateString(l, U),
	toLocaleTimeString: (l) => new Date(t).toLocaleTimeString(l, U),
	'time hh:mm': (l) => new Date(t).toLocaleTimeString(l, { ...U, hour: '2-digit', minute: '2-digit' }),
	'dateStyle full': (l) => new Intl.DateTimeFormat(l, { ...U, dateStyle: 'full', timeStyle: 'short' }).format(t),
	yesterday: (l) => new Intl.RelativeTimeFormat(l, { numeric: 'auto' }).format(-1, 'day'),
	'in 3 hours': (l) => new Intl.RelativeTimeFormat(l).format(3, 'hours'),
	'2 weeks ago': (l) => new Intl.RelativeTimeFormat(l, { style: 'short' }).format(-2, 'week'),
	plural: (l) => [0, 1, 2, 1.5, 1e6].map((n) => new Intl.PluralRules(l).select(n)).join(' '),
	list: (l) => new Intl.ListFormat(l).format(['A', 'B', 'C']),
	sort: (l) => ['Zebra', 'Äpfel', 'apfel', 'Ofen', 'Öl', 'item 10', 'item 9'].sort(new Intl.Collator(l, { numeric: true }).compare).join('|'),
	localeCompare: (l) => String(['a', 'ä', 'B', 'b'].map((x) => 'ä'.localeCompare(x, l)))
};

// What Node 24 (ICU 77.1, CLDR 47) prints for each case, written when the
// test was: \u00a0 is a no-break space.
const WANT: Record<string, Record<string, string>> = {
	"de-DE": {
		"currency": "2.762,09\u00a0€",
		"currency negative": "-2.762,09\u00a0€",
		"currency no cents": "1.235\u00a0€",
		"currency USD": "12,00\u00a0$",
		"sign always": "+0,5",
		"sign always negative": "-3,3",
		"grouping": "1.234.567,891",
		"four digits": "1.234",
		"percent": "26\u00a0%",
		"compact": "1,2\u00a0Mio.",
		"date long": "31. Januar 2026",
		"date short": "31. Jan. 2026",
		"month": "Januar",
		"date and time": "31.01.2026, 14:05",
		"weekday and time": "Sa., 14:05",
		"toLocaleString": "31.1.2026, 14:05:09",
		"toLocaleDateString": "31.1.2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "Samstag, 31. Januar 2026 um 14:05",
		"yesterday": "gestern",
		"in 3 hours": "in 3 Stunden",
		"2 weeks ago": "vor 2 Wochen",
		"plural": "other one other other other",
		"list": "A, B und C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"en-US": {
		"currency": "€2,762.09",
		"currency negative": "-€2,762.09",
		"currency no cents": "€1,235",
		"currency USD": "$12.00",
		"sign always": "+0.5",
		"sign always negative": "-3.3",
		"grouping": "1,234,567.891",
		"four digits": "1,234",
		"percent": "26%",
		"compact": "1.2M",
		"date long": "January 31, 2026",
		"date short": "Jan 31, 2026",
		"month": "January",
		"date and time": "01/31/2026, 02:05 PM",
		"weekday and time": "Sat 2:05 PM",
		"toLocaleString": "1/31/2026, 2:05:09 PM",
		"toLocaleDateString": "1/31/2026",
		"toLocaleTimeString": "2:05:09 PM",
		"time hh:mm": "02:05 PM",
		"dateStyle full": "Saturday, January 31, 2026 at 2:05 PM",
		"yesterday": "yesterday",
		"in 3 hours": "in 3 hours",
		"2 weeks ago": "2 wk. ago",
		"plural": "other one other other other",
		"list": "A, B, and C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"fr-FR": {
		"currency": "2\u202f762,09\u00a0€",
		"currency negative": "-2\u202f762,09\u00a0€",
		"currency no cents": "1\u202f235\u00a0€",
		"currency USD": "12,00\u00a0$US",
		"sign always": "+0,5",
		"sign always negative": "-3,3",
		"grouping": "1\u202f234\u202f567,891",
		"four digits": "1\u202f234",
		"percent": "26\u00a0%",
		"compact": "1,2\u00a0M",
		"date long": "31 janvier 2026",
		"date short": "31 janv. 2026",
		"month": "janvier",
		"date and time": "31/01/2026 14:05",
		"weekday and time": "sam. 14:05",
		"toLocaleString": "31/01/2026 14:05:09",
		"toLocaleDateString": "31/01/2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "samedi 31 janvier 2026 à 14:05",
		"yesterday": "hier",
		"in 3 hours": "dans 3 heures",
		"2 weeks ago": "il y a 2 sem.",
		"plural": "one one other one many",
		"list": "A, B et C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"en-GB": {
		"currency": "€2,762.09",
		"currency negative": "-€2,762.09",
		"currency no cents": "€1,235",
		"currency USD": "US$12.00",
		"sign always": "+0.5",
		"sign always negative": "-3.3",
		"grouping": "1,234,567.891",
		"four digits": "1,234",
		"percent": "26%",
		"compact": "1.2M",
		"date long": "31 January 2026",
		"date short": "31 Jan 2026",
		"month": "January",
		"date and time": "31/01/2026, 14:05",
		"weekday and time": "Sat 14:05",
		"toLocaleString": "31/01/2026, 14:05:09",
		"toLocaleDateString": "31/01/2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "Saturday, 31 January 2026 at 14:05",
		"yesterday": "yesterday",
		"in 3 hours": "in 3 hours",
		"2 weeks ago": "2 wk ago",
		"plural": "other one other other other",
		"list": "A, B and C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"es-ES": {
		"currency": "2762,09\u00a0€",
		"currency negative": "-2762,09\u00a0€",
		"currency no cents": "1235\u00a0€",
		"currency USD": "12,00\u00a0US$",
		"sign always": "+0,5",
		"sign always negative": "-3,3",
		"grouping": "1.234.567,891",
		"four digits": "1234",
		"percent": "26\u00a0%",
		"compact": "1,2\u00a0M",
		"date long": "31 de enero de 2026",
		"date short": "31 ene 2026",
		"month": "enero",
		"date and time": "31/01/2026, 14:05",
		"weekday and time": "sáb, 14:05",
		"toLocaleString": "31/1/2026, 14:05:09",
		"toLocaleDateString": "31/1/2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "sábado, 31 de enero de 2026, 14:05",
		"yesterday": "ayer",
		"in 3 hours": "dentro de 3 horas",
		"2 weeks ago": "hace 2 sem.",
		"plural": "other one other other many",
		"list": "A, B y C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"it-IT": {
		"currency": "2762,09\u00a0€",
		"currency negative": "-2762,09\u00a0€",
		"currency no cents": "1235\u00a0€",
		"currency USD": "12,00\u00a0USD",
		"sign always": "+0,5",
		"sign always negative": "-3,3",
		"grouping": "1.234.567,891",
		"four digits": "1234",
		"percent": "26%",
		"compact": "1,2\u00a0Mln",
		"date long": "31 gennaio 2026",
		"date short": "31 gen 2026",
		"month": "gennaio",
		"date and time": "31/01/2026, 14:05",
		"weekday and time": "sab 14:05",
		"toLocaleString": "31/01/2026, 14:05:09",
		"toLocaleDateString": "31/01/2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "sabato 31 gennaio 2026 alle ore 14:05",
		"yesterday": "ieri",
		"in 3 hours": "tra 3 ore",
		"2 weeks ago": "2 sett. fa",
		"plural": "other one other other many",
		"list": "A, B e C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"nl-NL": {
		"currency": "€\u00a02.762,09",
		"currency negative": "€\u00a0-2.762,09",
		"currency no cents": "€\u00a01.235",
		"currency USD": "US$\u00a012,00",
		"sign always": "+0,5",
		"sign always negative": "-3,3",
		"grouping": "1.234.567,891",
		"four digits": "1.234",
		"percent": "26%",
		"compact": "1,2\u00a0mln.",
		"date long": "31 januari 2026",
		"date short": "31 jan 2026",
		"month": "januari",
		"date and time": "31-01-2026, 14:05",
		"weekday and time": "za 14:05",
		"toLocaleString": "31-1-2026, 14:05:09",
		"toLocaleDateString": "31-1-2026",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "zaterdag 31 januari 2026 om 14:05",
		"yesterday": "gisteren",
		"in 3 hours": "over 3 uur",
		"2 weeks ago": "2 weken geleden",
		"plural": "other one other other other",
		"list": "A, B en C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
	"ja-JP": {
		"currency": "€2,762.09",
		"currency negative": "-€2,762.09",
		"currency no cents": "€1,235",
		"currency USD": "$12.00",
		"sign always": "+0.5",
		"sign always negative": "-3.3",
		"grouping": "1,234,567.891",
		"four digits": "1,234",
		"percent": "26%",
		"compact": "123万",
		"date long": "2026年1月31日",
		"date short": "2026年1月31日",
		"month": "1月",
		"date and time": "2026/01/31 14:05",
		"weekday and time": "14:05 (土)",
		"toLocaleString": "2026/1/31 14:05:09",
		"toLocaleDateString": "2026/1/31",
		"toLocaleTimeString": "14:05:09",
		"time hh:mm": "14:05",
		"dateStyle full": "2026年1月31日土曜日 14:05",
		"yesterday": "昨日",
		"in 3 hours": "3 時間後",
		"2 weeks ago": "2 週間前",
		"plural": "other other other other other",
		"list": "A、B、C",
		"sort": "apfel|Äpfel|item 9|item 10|Ofen|Öl|Zebra",
		"localeCompare": "1,0,-1,-1",
	},
};

describe('the cases, as Node prints them', () => {
	for (const [l, cases] of Object.entries(WANT)) {
		it(l, () => {
			const got = withShim(() => Object.fromEntries(Object.keys(cases).map((k) => [k, CASES[k]!(l)])));
			expect(got).toEqual(cases);
		});
	}
	// Node's own output: if a new ICU changes it, WANT needs writing again.
	it.skipIf(!SAME_CLDR)('Node agrees', () => {
		for (const [l, cases] of Object.entries(WANT)) {
			for (const [k, want] of Object.entries(cases)) expect(CASES[k]!(l), `${l} ${k}`).toBe(want);
		}
	});
});

// The rest compares the shim with Node's Intl over many options.

const W = [undefined, 'long', 'short', 'narrow'] as const;
const N = [undefined, 'numeric', '2-digit'] as const;
const MO = [undefined, 'numeric', '2-digit', 'long', 'short', 'narrow'] as const;
const DATES = [Date.UTC(2026, 0, 5, 3, 4, 5), Date.UTC(2025, 10, 23, 15, 45, 59), Date.UTC(2024, 1, 29, 0, 0, 0), Date.UTC(2026, 4, 10, 12, 7, 9)];

function clean(o: Record<string, unknown>): Intl.DateTimeFormatOptions {
	for (const k of Object.keys(o)) if (o[k] === undefined) delete o[k];
	return o as Intl.DateTimeFormatOptions;
}

describe.skipIf(!SAME_CLDR)('DateTimeFormat', () => {
	for (const l of LOCALES) {
		it(`${l}: every combination of fields`, () => {
			const bad: string[] = [];
			for (const weekday of W) for (const year of N) for (const month of MO) for (const day of N) for (const hour of N) for (const minute of [undefined, '2-digit'] as const) for (const hour12 of [undefined, true, false]) {
				// A minute without an hour, next to a date, isn't covered.
				if (minute && !hour) continue;
				const o = clean({ timeZone: 'UTC', weekday, year, month, day, hour, minute, hour12 });
				const want = new Intl.DateTimeFormat(l, o);
				const got = new shim.DateTimeFormat(l, o);
				for (const d of DATES) {
					if (got.format(d) !== want.format(d)) bad.push(`${JSON.stringify(o)} ${new Date(d).toISOString()}: ${JSON.stringify(got.format(d))}, want ${JSON.stringify(want.format(d))}`);
				}
			}
			expect(bad.slice(0, 10)).toEqual([]);
		});
	}
	it('styles, zones, parts and resolved options', () => {
		for (const l of LOCALES) {
			const opts: Intl.DateTimeFormatOptions[] = [{}, { timeZoneName: 'short' }, { hour: 'numeric', minute: '2-digit', timeZoneName: 'short' }, { timeStyle: 'long' }, { timeStyle: 'full' }, { hour: 'numeric' }, { month: 'long', day: 'numeric' }];
			for (const dateStyle of [undefined, 'full', 'long', 'medium', 'short'] as const) {
				for (const timeStyle of [undefined, 'medium', 'short'] as const) if (dateStyle || timeStyle) opts.push(clean({ dateStyle, timeStyle }));
			}
			for (const o of opts) {
				const want = new Intl.DateTimeFormat(l, { timeZone: 'UTC', ...o });
				const got = new shim.DateTimeFormat(l, { timeZone: 'UTC', ...o });
				for (const d of DATES) {
					expect(got.format(d), `${l} ${JSON.stringify(o)}`).toBe(want.format(d));
					// Node's parts keep the U+202F its format makes a space.
					expect(got.formatToParts(d), `${l} ${JSON.stringify(o)}`).toEqual(want.formatToParts(d).map((p) => ({ ...p, value: p.value.replace(/\u202f/g, ' ') })));
				}
				expect(got.resolvedOptions(), `${l} ${JSON.stringify(o)}`).toEqual(want.resolvedOptions());
			}
		}
	});
	it('local time', () => {
		const o = { year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit' } as const;
		for (const d of DATES) expect(new shim.DateTimeFormat('de-DE', o).format(d)).toBe(new Intl.DateTimeFormat('de-DE', o).format(d));
	});
});

describe.skipIf(!SAME_CLDR)('NumberFormat', () => {
	const values = [0, -0, 1, -1, 0.5, 1.005, 1.5, 2762.09, -2762.09, 1234, 12345, 123456, 1234567.891, 999999, 1e6, 1.5e6, -2.34e6, 12e9, 3.4e12, 0.12345, 0.0004, -0.0004, 100, 1000, 2000, 1e15, 1e21, NaN, Infinity, -Infinity];
	const options: Intl.NumberFormatOptions[] = [
		{},
		{ style: 'currency', currency: 'EUR' },
		{ style: 'currency', currency: 'USD' },
		{ style: 'currency', currency: 'CHF' },
		{ style: 'currency', currency: 'JPY' },
		{ style: 'currency', currency: 'GBP', currencyDisplay: 'code' },
		{ style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol' },
		{ style: 'currency', currency: 'EUR', minimumFractionDigits: 0, maximumFractionDigits: 0 },
		{ style: 'currency', currency: 'EUR', signDisplay: 'always' },
		{ maximumFractionDigits: 1, signDisplay: 'always' },
		{ style: 'percent' },
		{ style: 'percent', maximumFractionDigits: 1, signDisplay: 'exceptZero' },
		{ notation: 'compact' },
		{ notation: 'compact', compactDisplay: 'long' },
		{ notation: 'compact', maximumFractionDigits: 2 },
		{ notation: 'scientific' },
		{ minimumFractionDigits: 2 },
		{ maximumSignificantDigits: 3 },
		{ minimumSignificantDigits: 4 },
		{ minimumIntegerDigits: 3 },
		{ useGrouping: false },
		{ signDisplay: 'never' },
		{ signDisplay: 'negative' } as unknown as Intl.NumberFormatOptions
	];
	for (const l of LOCALES) {
		it(l, () => {
			for (const o of options) {
				const want = new Intl.NumberFormat(l, o);
				const got = new shim.NumberFormat(l, o);
				for (const v of values) {
					// Past 10^15 a compact number keeps the largest unit, with ICU's quirks.
					if (o.notation === 'compact' && Math.abs(v) > 1e15 && Number.isFinite(v)) continue;
					expect(got.format(v), `${v} with ${JSON.stringify(o)}`).toBe(want.format(v));
				}
				for (const v of [-1234.5, 0.25, 1234567]) expect(got.formatToParts(v), `${v} with ${JSON.stringify(o)}`).toEqual(want.formatToParts(v));
				expect(got.resolvedOptions(), JSON.stringify(o)).toEqual(want.resolvedOptions());
			}
			expect(new shim.NumberFormat(l).format(12345678901234567890n)).toBe(new Intl.NumberFormat(l).format(12345678901234567890n));
		});
	}
	it('rejects digits out of range', () => {
		expect(() => new shim.NumberFormat('en', { minimumFractionDigits: 3, maximumFractionDigits: 1 })).toThrow(RangeError);
		expect(() => new shim.NumberFormat('en', { style: 'currency' })).toThrow(TypeError);
	});
});

describe.skipIf(!SAME_CLDR)('PluralRules, RelativeTimeFormat, ListFormat, Collator', () => {
	for (const l of LOCALES) {
		it(l, () => {
			for (const type of ['cardinal', 'ordinal'] as const) {
				const want = new Intl.PluralRules(l, { type });
				const got = new shim.PluralRules(l, { type });
				for (let v = 0; v <= 1000; v += v < 120 ? 1 : 37) for (const x of [v, v + 0.5]) expect(got.select(x), `${type} ${x}`).toBe(want.select(x));
				for (const x of [1e6, 2e6, 1.5e6, 1e7]) expect(got.select(x), `${type} ${x}`).toBe(want.select(x));
				expect(got.resolvedOptions()).toEqual(want.resolvedOptions());
			}
			for (const style of ['long', 'short', 'narrow'] as const) {
				for (const numeric of ['always', 'auto'] as const) {
					const want = new Intl.RelativeTimeFormat(l, { style, numeric });
					const got = new shim.RelativeTimeFormat(l, { style, numeric });
					for (const u of ['year', 'quarter', 'month', 'week', 'day', 'hour', 'minute', 'second'] as const) {
						for (const v of [-2, -1, 0, -0, 1, 2, 3, -5, 21, 1.5, -0.5, 1000, 1e6]) expect(got.format(v, u), `${style} ${numeric} ${v} ${u}`).toBe(want.format(v, u));
					}
				}
			}
			expect(new shim.RelativeTimeFormat(l).formatToParts(-1234.5, 'days')).toEqual(new Intl.RelativeTimeFormat(l).formatToParts(-1234.5, 'days'));
			for (const type of ['conjunction', 'disjunction', 'unit'] as const) {
				for (const style of ['long', 'short', 'narrow'] as const) {
					for (const k of [0, 1, 2, 3, 5]) {
						const list = ['Äpfel', 'Birnen', 'Kirschen', 'Datteln', 'Erdbeeren'].slice(0, k);
						expect(new shim.ListFormat(l, { type, style }).format(list)).toBe(new Intl.ListFormat(l, { type, style }).format(list));
					}
				}
			}
			const words = ['zebra', 'Äpfel', 'apfel', 'Apfel', 'äpfel', 'Zoo', '10', '9', 'a1', 'a10', 'a2', 'école', 'ecole', 'Ecole', 'étude', 'Ölkanne', 'Ostern', 'straße', 'strasse', 'Strasse', 'b', 'B', 'á', 'a', 'A', 'résumé', 'resume', 'co-op', 'coop', 'cote', 'côte', 'coté', 'côté', '', ' ', '_x', 'x y', 'xy', 'Øre', 'ore', 'über', 'uber', 'Uber'];
			for (const o of [{}, { numeric: true }, { sensitivity: 'base' }, { sensitivity: 'accent' }, { caseFirst: 'upper' }] as Intl.CollatorOptions[]) {
				expect([...words].sort(new shim.Collator(l, o).compare), JSON.stringify(o)).toEqual([...words].sort(new Intl.Collator(l, o).compare));
				// ICU resolves a collator's locale by its collation data (de-DE is de): not compared.
				expect({ ...new shim.Collator(l, o).resolvedOptions(), locale: '' }).toEqual({ ...new Intl.Collator(l, o).resolvedOptions(), locale: '' });
			}
		});
	}
});

describe('defaults', () => {
	afterEach(() => setIntlDefaults({ locale: () => 'en-US', timeZone: () => undefined }));

	it('are en-US until set', () => {
		expect(new shim.NumberFormat().format(1234.5)).toBe('1,234.5');
		expect(new shim.NumberFormat().resolvedOptions().locale).toBe('en-US');
	});
	it('are the phone’s once set', () => {
		setIntlDefaults({ locale: () => 'de-DE', timeZone: () => 'Europe/Berlin' });
		expect(new shim.NumberFormat().format(1234.5)).toBe('1.234,5');
		expect(new shim.DateTimeFormat().resolvedOptions()).toMatchObject({ locale: 'de-DE', timeZone: 'Europe/Berlin' });
		expect(withShim(() => (2762.09).toLocaleString(undefined, { style: 'currency', currency: 'EUR' }))).toBe('2.762,09\u00a0€');
		// A language without data: the default, as Node falls back to its.
		expect(new shim.NumberFormat('xx').resolvedOptions().locale).toBe('de-DE');
		expect(new shim.NumberFormat(['xx', 'fr-FR']).resolvedOptions().locale).toBe('fr-FR');
	});
	it('takes a locale of a language with data', () => {
		expect(new shim.NumberFormat('de-LU').format(1234.5)).toBe('1.234,5');
		expect(new shim.NumberFormat('en-IE').format(1234.5)).toBe('1,234.5');
		expect(new shim.DateTimeFormat('en-AU', { timeZone: 'UTC' }).format(DATES[0])).toBe('05/01/2026');
		expect(new shim.DateTimeFormat('de_de').resolvedOptions().locale).toBe('de-DE');
	});
});

describe('installIntl', () => {
	it('formats Date with the defaults the spec adds', () => {
		const d = new Date(DATES[1]!);
		for (const l of ['de-DE', 'en-US']) {
			const want = [d.toLocaleString(l), d.toLocaleDateString(l), d.toLocaleTimeString(l), d.toLocaleDateString(l, { hour: 'numeric' }), d.toLocaleTimeString(l, { month: 'long' })];
			expect(withShim(() => [d.toLocaleString(l), d.toLocaleDateString(l), d.toLocaleTimeString(l), d.toLocaleDateString(l, { hour: 'numeric' }), d.toLocaleTimeString(l, { month: 'long' })])).toEqual(want);
		}
		expect(withShim(() => new Date(NaN).toLocaleString('de-DE'))).toBe('Invalid Date');
		expect(withShim(() => [1234.5, new Date(DATES[0]!)].toLocaleString('de-DE', { timeZone: 'UTC' }))).toBe([1234.5, new Date(DATES[0]!)].toLocaleString('de-DE', { timeZone: 'UTC' }));
		expect(withShim(() => (12345678901234567890n).toLocaleString('de-DE'))).toBe((12345678901234567890n).toLocaleString('de-DE'));
	});
});

describe('constructors', () => {
	it('NumberFormat, DateTimeFormat and Collator work without new, as in browsers', () => {
		const call = (f: unknown, ...a: unknown[]) => (f as (...a: unknown[]) => unknown)(...a);
		const dtf = call(IntlShim.DateTimeFormat, 'en-US', { timeZone: 'UTC' }) as InstanceType<typeof IntlShim.DateTimeFormat>;
		expect(dtf).toBeInstanceOf(IntlShim.DateTimeFormat);
		expect(dtf.resolvedOptions().timeZone).toBe('UTC');
		expect((call(IntlShim.NumberFormat, 'en-US') as InstanceType<typeof IntlShim.NumberFormat>).format(1234.5)).toBe('1,234.5');
		expect((call(IntlShim.Collator, 'en') as InstanceType<typeof IntlShim.Collator>).compare('a', 'b')).toBe(-1);
		expect(IntlShim.DateTimeFormat.supportedLocalesOf('en-US')).toEqual(['en-US']);
		expect(IntlShim.DateTimeFormat.name).toBe('DateTimeFormat');
		expect(() => call(IntlShim.PluralRules, 'en')).toThrow(TypeError);
	});
});
