package pdf

import (
	"strings"
	"testing"
	"time"
)

// TestDeepNesting checks that nested flex items, table cells and inline
// blocks, which are measured before they are laid out, aren't measured
// again at every level.
func TestDeepNesting(t *testing.T) {
	for _, open := range []string{`<div style="display:flex">`, `<table><tr><td style="vertical-align:middle">`, `<span style="display:inline-block">`} {
		start := time.Now()
		if _, err := Render(strings.Repeat(open, 60)+"x", Options{}); err != nil {
			t.Fatal(err)
		}
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("%s nested 60 deep took %v", open, d)
		}
	}
}
