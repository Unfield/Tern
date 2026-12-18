package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Unfield/Tern/mobile"
)

// TestFormats shows the formats page in QuickJS, as tern native dev runs
// it, with the phone set to German and to American English: numbers and
// dates in the phone's locale and zone, and in eight locales, as Node
// prints them. TestFormatsCompiled repeats it with the compiled bundle.
func TestFormats(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the native bundle")
	}
	dir := nativeBundle(t)
	formatsWalk(t, func() mobile.Options { return quickJS(t, dir) })
}

// formatsWalk checks the formats page for a German and an American phone
// in Berlin.
func formatsWalk(t *testing.T, bundle func() mobile.Options) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	mobile.SetTimeZone("Europe/Berlin", 3600)

	for _, phone := range []struct {
		languages, locale string
		local             [][2]string
	}{
		// German region format with English as the language: the format wins.
		{"en-US,de-DE", "de_DE", [][2]string{
			{"Locale", "de-DE"}, {"Time zone", "Europe/Berlin"}, {"Number", "2.762,09"}, {"Amount", "2.762,09\u00a0€"},
			{"Date", "31. Januar 2026"}, {"Date and time", "31.1.2026, 15:05:09"}, {"Time", "15:05"},
		}},
		{"en-US", "en_US", [][2]string{
			{"Locale", "en-US"}, {"Time zone", "Europe/Berlin"}, {"Number", "2,762.09"}, {"Amount", "€2,762.09"},
			{"Date", "January 31, 2026"}, {"Date and time", "1/31/2026, 3:05:09 PM"}, {"Time", "03:05 PM"},
		}},
	} {
		t.Run(phone.locale, func(t *testing.T) {
			n := startPhone(t, bundle(), phone.languages, phone.locale)
			if err := n.bridge.OpenURL("offlinenotes://formats"); err != nil {
				t.Fatal(err)
			}
			n.tick()
			n.title("Formats")
			n.rows("This phone", phone.local)
			n.rows("de-DE", formatsIn["de-DE"])
			for _, l := range []string{"en-US", "fr-FR", "en-GB", "es-ES", "it-IT", "nl-NL", "ja-JP"} {
				n.click("In " + l)
				n.rows(l, formatsIn[l])
			}
		})
	}
}

// formatsIn is what Node 24 (ICU 77.1) prints for lib/formats.ts's
// inLocale, written when the test was.
var formatsIn = map[string][][2]string{
	"de-DE": {
		{"Amount", "2.762,09\u00a0€"},
		{"Whole euros", "1.235\u00a0€"},
		{"Change", "-3,3"},
		{"Count", "1.234.567"},
		{"Share", "26\u00a0%"},
		{"Date", "31. Januar 2026"},
		{"Short date", "31. Jan. 2026"},
		{"Month", "Januar"},
		{"Timestamp", "31.01.2026, 14:05"},
		{"Time", "14:05:09"},
		{"Full", "Samstag, 31. Januar 2026 um 14:05"},
		{"Yesterday", "gestern"},
		{"In 3 hours", "in 3 Stunden"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot und Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"en-US": {
		{"Amount", "€2,762.09"},
		{"Whole euros", "€1,235"},
		{"Change", "-3.3"},
		{"Count", "1,234,567"},
		{"Share", "26%"},
		{"Date", "January 31, 2026"},
		{"Short date", "Jan 31, 2026"},
		{"Month", "January"},
		{"Timestamp", "01/31/2026, 02:05 PM"},
		{"Time", "2:05:09 PM"},
		{"Full", "Saturday, January 31, 2026 at 2:05 PM"},
		{"Yesterday", "yesterday"},
		{"In 3 hours", "in 3 hours"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot, and Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"fr-FR": {
		{"Amount", "2\u202f762,09\u00a0€"},
		{"Whole euros", "1\u202f235\u00a0€"},
		{"Change", "-3,3"},
		{"Count", "1\u202f234\u202f567"},
		{"Share", "26\u00a0%"},
		{"Date", "31 janvier 2026"},
		{"Short date", "31 janv. 2026"},
		{"Month", "janvier"},
		{"Timestamp", "31/01/2026 14:05"},
		{"Time", "14:05:09"},
		{"Full", "samedi 31 janvier 2026 à 14:05"},
		{"Yesterday", "hier"},
		{"In 3 hours", "dans 3 heures"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot et Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"en-GB": {
		{"Amount", "€2,762.09"},
		{"Whole euros", "€1,235"},
		{"Change", "-3.3"},
		{"Count", "1,234,567"},
		{"Share", "26%"},
		{"Date", "31 January 2026"},
		{"Short date", "31 Jan 2026"},
		{"Month", "January"},
		{"Timestamp", "31/01/2026, 14:05"},
		{"Time", "14:05:09"},
		{"Full", "Saturday, 31 January 2026 at 14:05"},
		{"Yesterday", "yesterday"},
		{"In 3 hours", "in 3 hours"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot and Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"es-ES": {
		{"Amount", "2762,09\u00a0€"},
		{"Whole euros", "1235\u00a0€"},
		{"Change", "-3,3"},
		{"Count", "1.234.567"},
		{"Share", "26\u00a0%"},
		{"Date", "31 de enero de 2026"},
		{"Short date", "31 ene 2026"},
		{"Month", "enero"},
		{"Timestamp", "31/01/2026, 14:05"},
		{"Time", "14:05:09"},
		{"Full", "sábado, 31 de enero de 2026, 14:05"},
		{"Yesterday", "ayer"},
		{"In 3 hours", "dentro de 3 horas"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot y Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"it-IT": {
		{"Amount", "2762,09\u00a0€"},
		{"Whole euros", "1235\u00a0€"},
		{"Change", "-3,3"},
		{"Count", "1.234.567"},
		{"Share", "26%"},
		{"Date", "31 gennaio 2026"},
		{"Short date", "31 gen 2026"},
		{"Month", "gennaio"},
		{"Timestamp", "31/01/2026, 14:05"},
		{"Time", "14:05:09"},
		{"Full", "sabato 31 gennaio 2026 alle ore 14:05"},
		{"Yesterday", "ieri"},
		{"In 3 hours", "tra 3 ore"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot e Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"nl-NL": {
		{"Amount", "€\u00a02.762,09"},
		{"Whole euros", "€\u00a01.235"},
		{"Change", "-3,3"},
		{"Count", "1.234.567"},
		{"Share", "26%"},
		{"Date", "31 januari 2026"},
		{"Short date", "31 jan 2026"},
		{"Month", "januari"},
		{"Timestamp", "31-01-2026, 14:05"},
		{"Time", "14:05:09"},
		{"Full", "zaterdag 31 januari 2026 om 14:05"},
		{"Yesterday", "gisteren"},
		{"In 3 hours", "over 3 uur"},
		{"Plural of 1", "one"},
		{"List", "Milch, Brot en Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
	"ja-JP": {
		{"Amount", "€2,762.09"},
		{"Whole euros", "€1,235"},
		{"Change", "-3.3"},
		{"Count", "1,234,567"},
		{"Share", "26%"},
		{"Date", "2026年1月31日"},
		{"Short date", "2026年1月31日"},
		{"Month", "1月"},
		{"Timestamp", "2026/01/31 14:05"},
		{"Time", "14:05:09"},
		{"Full", "2026年1月31日土曜日 14:05"},
		{"Yesterday", "昨日"},
		{"In 3 hours", "3 時間後"},
		{"Plural of 1", "other"},
		{"List", "Milch、Brot、Äpfel"},
		{"Sorted", "apfel Äpfel Ofen Öl Zebra"},
	},
}

// startPhone is start for a phone with these languages and region format.
func startPhone(t *testing.T, o mobile.Options, languages, locale string) *nativeRun {
	t.Helper()
	n := &nativeRun{t: t, bridge: mobile.NewBridge(mobile.Options{}), wake: make(chan struct{}, 1)}
	if err := n.bridge.SetServer("", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	n.bridge.SetAppName("Offline Notes")
	n.bridge.SetLanguages(languages)
	n.bridge.SetLocale(locale)
	n.bridge.SetWake(func() {
		select {
		case n.wake <- struct{}{}:
		default:
		}
	})
	n.bridge.SetBundle(o)
	n.rec(n.bridge.Start(393, 700, ""))
	n.settle()
	return n
}

// rows checks the label and value pairs the page shows: each row is a
// group labelled "label: value" (where a no-break space is a space), and
// its value a text of its own, exactly.
func (n *nativeRun) rows(heading string, want [][2]string) {
	n.t.Helper()
	labels, texts := map[string]bool{}, map[string]bool{}
	for _, v := range n.views() {
		labels[v.Label] = true
		texts[v.Text] = true
	}
	for _, r := range want {
		if l := strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(r[0] + ": " + r[1]); !labels[l] {
			n.t.Errorf("%s: no row %q", heading, l)
		}
		if !texts[r[1]] {
			n.t.Errorf("%s: no text %q", heading, r[1])
		}
	}
}
