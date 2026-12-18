package dev

import (
	"testing"
	"time"
)

func TestPosixTZ(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ zone, want string }{
		{"Europe/Berlin", "<CET>-1<CEST>,M3.5.0/2,M10.5.0/3"},
		{"America/New_York", "<EST>5<EDT>,M3.2.0/2,M11.1.0/2"},
		{"Australia/Sydney", "<AEST>-10<AEDT>,M10.1.0/2,M4.1.0/3"},
		{"Asia/Kolkata", "<IST>-5:30"},
		{"Asia/Tokyo", "<JST>-9"},
		{"America/Sao_Paulo", "<-03>3"},
		{"UTC", "<UTC>0"},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := posixTZ(loc, now); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.zone, got, tc.want)
		}
	}
}

// TestEngineTimeZone: QuickJS's local time is the zone the host set
// (mobile.SetTimeZone), on Android's C library as on Darwin's.
func TestEngineTimeZone(t *testing.T) {
	old := time.Local
	defer func() { time.Local = old; syncTimeZone() }()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	time.Local = loc
	js := "globalThis.__tern_app = { mount() { return [new Date(Date.UTC(2026, 6, 1)).getTimezoneOffset(), new Date(Date.UTC(2026, 0, 1)).getTimezoneOffset(), new Date(Date.UTC(2026, 6, 1, 12)).getHours()].join() } };\n"
	e, err := NewEngine(js, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	out, err := e.Call("mount")
	if err != nil {
		t.Fatal(err)
	}
	if out != "-120,-60,14" {
		t.Fatalf("offsets, hours: %s", out)
	}
}
