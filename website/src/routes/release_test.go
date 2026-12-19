package routes

import "testing"

func TestRelease(t *testing.T) {
	cl := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- x\n\n## [1.46.0] - 2026-12-18\n\n## [1.45.0] - 2026-12-18\n"
	if got := release([]byte(cl)); got != "1.46" {
		t.Fatalf("release = %q, want 1.46", got)
	}
}
