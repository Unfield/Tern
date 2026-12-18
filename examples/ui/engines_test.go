//go:build nativebundle

package main

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/native/js"

	"ui/internal/nativebundle"
)

// TestEnginesMatch walks the gallery as TestNative does, with the bundle
// compiled to Go (as a built app runs it) and in QuickJS (as tern native
// dev runs it): both must make the same patches. The compiled bundle is
// large, so the test needs it written first and a build tag:
//
//	go tool tern native bundle -o internal/nativebundle
//	go test -tags nativebundle -run TestEnginesMatch .
func TestEnginesMatch(t *testing.T) {
	compiled := mobile.Options{Bundle: func() *js.Realm { return nativebundle.New(mobile.SetupRealm) }, CSS: nativebundle.CSS}
	logs := map[string][]string{}
	for _, eng := range []string{"go", "quickjs"} {
		t.Run(eng, func(t *testing.T) {
			o := compiled
			if eng == "quickjs" {
				o = quickJS(t, "internal/nativebundle")
			}
			n := startNative(t, o)
			nativeFlow(t, n)
			logs[eng] = n.log
		})
	}
	g, q := enginePatches(t, logs["go"]), enginePatches(t, logs["quickjs"])
	if len(g) != len(q) {
		t.Errorf("%d patches compiled, %d in QuickJS", len(g), len(q))
	}
	for i := range min(len(g), len(q)) {
		if g[i] != q[i] {
			t.Fatalf("patch %d differs:\ncompiled %.600s\nQuickJS  %.600s", i, g[i], q[i])
		}
	}
}

var requestNumber = regexp.MustCompile(`"n":\d+`)

// clockTime is a time of day as the gallery formats one (a relative
// time's absolute date, read as its accessibility hint): the engines run
// a minute or more apart.
var clockTime = regexp.MustCompile(`\b\d{1,2}:\d{2}( ?[AP]M)?\b`)

// enginePatches lists the batches' patches: the view patches in order,
// then the requests to the host (op "device") sorted, without their
// numbers, which depend on the order effects and promises ran in.
func enginePatches(t *testing.T, log []string) []string {
	t.Helper()
	var views, device []string
	for _, s := range log {
		var ps []json.RawMessage
		if err := json.Unmarshal([]byte(s), &ps); err != nil {
			t.Fatalf("batch %.200s: %v", s, err)
		}
		for _, p := range ps {
			var op struct{ Op string }
			_ = json.Unmarshal(p, &op)
			if op.Op == "device" {
				device = append(device, requestNumber.ReplaceAllString(string(p), `"n":N`))
			} else {
				views = append(views, clockTime.ReplaceAllString(strings.TrimSpace(string(p)), "H:MM"))
			}
		}
	}
	sort.Strings(device)
	return append(views, device...)
}
