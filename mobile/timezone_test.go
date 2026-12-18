package mobile

import (
	"testing"
	"time"
)

func TestSetTimeZone(t *testing.T) {
	old := time.Local
	defer func() { time.Local = old }()
	SetTimeZone("No/Such_Zone", 5400)
	if _, off := time.Now().Zone(); off != 5400 {
		t.Fatalf("offset %d", off)
	}
	SetTimeZone("UTC", 3600)
	if _, off := time.Now().Zone(); off != 0 {
		t.Fatalf("UTC has offset %d", off)
	}
}

func TestLocaleTag(t *testing.T) {
	for in, want := range map[string]string{"de_DE": "de-DE", "en_US@calendar=gregorian": "en-US", "en_US_POSIX": "en-US", "de-AT": "de-AT", "ja_JP\n": "ja-JP", "": ""} {
		if got := localeTag(in); got != want {
			t.Errorf("localeTag(%q) = %q, want %q", in, got, want)
		}
	}
}

// The env Intl reads its defaults from: the region format and the zone.
func TestEnvLocale(t *testing.T) {
	old := time.Local
	defer func() { time.Local = old }()
	time.Local = time.UTC
	if got := (&env{languages: []string{"en-US"}}).json(); got != `{"languages":["en-US"],"online":true,"passkeys":false,"timeZone":"UTC"}` {
		t.Errorf("env %s", got)
	}
	SetTimeZone("Europe/Berlin", 3600)
	if got := (&env{languages: []string{"en-US"}, locale: "de-DE"}).json(); got != `{"languages":["en-US"],"locale":"de-DE","online":true,"passkeys":false,"timeZone":"Europe/Berlin"}` {
		t.Errorf("env %s", got)
	}
}
