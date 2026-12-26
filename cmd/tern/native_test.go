package main

import (
	"slices"
	"testing"
)

func TestGoflagsTags(t *testing.T) {
	for flags, want := range map[string][]string{
		"":                              nil,
		"-mod=mod":                      nil,
		"-tags=a,b":                     {"a", "b"},
		"-mod=mod --tags=one -tags=two": {"two"},
	} {
		t.Setenv("GOFLAGS", flags)
		if got := goflagsTags(); !slices.Equal(got, want) {
			t.Errorf("GOFLAGS=%q: %q, want %q", flags, got, want)
		}
	}
}

func TestInNative(t *testing.T) {
	for out, want := range map[string]bool{
		"# app/.tern/native/go/p1a2b3c4d\n.tern/native/go/p1a2b3c4d/native.go:3:1: undefined: x": true,
		"./tern_native.gen.go:9:2: undefined: ternManifest":                                      true,
		"src/routes/page.server.go:3:1: undefined: x":                                            false,
	} {
		if got := inNative(out); got != want {
			t.Errorf("%q: %t, want %t", out, got, want)
		}
	}
}
