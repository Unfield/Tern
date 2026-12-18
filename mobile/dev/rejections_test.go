package dev_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Unfield/Tern/mobile"
	"github.com/Unfield/Tern/mobile/dev"
)

// rejecting is a bundle whose calls reject promises: one nobody
// handles, one handled in the same call, one handled in a later
// microtask, and a microtask that throws. Each call returns its result.
const rejecting = `globalThis.__tern_app = {
	unhandled() { Promise.reject(new TypeError('nobody')); return 'a' },
	handled() { Promise.reject(new Error('caught')).catch(() => {}); return 'b' },
	late() {
		const p = Promise.reject(new Error('late'));
		Promise.resolve().then(() => Promise.resolve()).then(() => p.catch(() => {}));
		return 'c';
	},
	thrown() { queueMicrotask(() => { throw new RangeError('in a microtask') }); queueMicrotask(() => { globalThis.ran = 1 }); return 'd' },
	ran() { return String(globalThis.ran) },
	value() { Promise.reject('just a string'); return 'e' },
};
`

// reports calls name and returns its result and the messages of the
// errors reported meanwhile.
func reports(t *testing.T, e *dev.Engine, name string) (string, []string) {
	t.Helper()
	out, err := e.Call(name)
	var rep mobile.Reported
	if err != nil && !errors.As(err, &rep) {
		t.Fatalf("%s: %v", name, err)
	}
	var msgs []string
	for _, r := range rep {
		var se *mobile.ScriptError
		if !errors.As(r, &se) {
			t.Fatalf("%s: %T", name, r)
		}
		msgs = append(msgs, se.Message)
	}
	return out, msgs
}

// TestRejections: QuickJS reports the rejections nothing handled after
// the microtasks, as the compiled bundle does (TestRealmLog,
// examples/native-offline), and the exceptions of microtasks; the call's
// result counts.
func TestRejections(t *testing.T) {
	e, err := dev.NewEngine(rejecting, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	want := map[string][]string{
		"unhandled": {"Uncaught (in promise) TypeError: nobody"},
		"handled":   nil,
		"late":      nil,
		"thrown":    {"RangeError: in a microtask"},
		"ran":       nil,
		"value":     {"Uncaught (in promise) just a string"},
	}
	for _, name := range []string{"unhandled", "handled", "late", "thrown", "ran", "value"} {
		out, msgs := reports(t, e, name)
		if out == "" || out == "undefined" {
			t.Errorf("%s: result %q", name, out)
		}
		if strings.Join(msgs, "|") != strings.Join(want[name], "|") {
			t.Errorf("%s: reported %q, want %q", name, msgs, want[name])
		}
	}
}
