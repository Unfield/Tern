package core

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// clock is a time in a step's patches: it differs between the runs.
var clock = regexp.MustCompile(`\\"at\\":[0-9]+`)

// TestNotifications runs the device tab's Mitteilungen card in both
// engines against a fake host: the permission prompt, a notification and
// a tap on it that opens the tab its data names, one scheduled for later,
// a push subscription (an APNs endpoint) and a push that arrives while
// the app runs. The engines must make the same patches.
func TestNotifications(t *testing.T) {
	props := `{"todos":[],"rows":10,"tab":"device"}`
	logs := map[string][]string{}
	for _, eng := range []string{"go", "quickjs"} {
		t.Run(eng, func(t *testing.T) {
			o := Options()
			if eng == "quickjs" {
				o = quickJS(t)
			}
			// localStorage of its own: the other engine's run leaves a note.
			o.DataDir = t.TempDir()
			a, ps := newApp(t, o, props)
			defer a.Close()
			h := &fakeHost{t: t, a: a}
			h.take("mount", ps, nil)
			// The device tab asks whether scheduled notifications are exact.
			h.answer(h.request("notify.exact"), `{"value":true}`)
			if s := atBottom(a); !strings.Contains(s, "Berechtigung: nicht gefragt") {
				t.Fatalf("at first: %s", s)
			}

			// The prompt: the host asks, then tells Go the answer.
			h.tap("Erlauben")
			p := h.request("notify.request")
			a.SetNotificationPermission("granted")
			h.answer(p, `{"value":"granted"}`)
			if s := atBottom(a); !strings.Contains(s, "Berechtigung: erlaubt") {
				t.Fatalf("after the prompt: %s", s)
			}

			// A notification, then a tap on it: the todos tab opens.
			h.tap("Jetzt")
			p = h.request("notify.show")
			var show struct {
				ID                     int
				Title, Body, Tag, Data string
			}
			if err := json.Unmarshal([]byte(p.Arg), &show); err != nil {
				t.Fatal(err)
			}
			if show.Title != "Todos" || show.Body != "0 offen" || show.Tag != "todos" || show.Data != `{"tab":"todos"}` || show.ID == 0 {
				t.Fatalf("notify.show %s", p.Arg)
			}
			h.answer(p, `{"value":null}`)
			if s := atBottom(a); !strings.Contains(s, "Gezeigt") {
				t.Fatalf("shown: %s", s)
			}
			tapped, _ := json.Marshal(map[string]any{"title": "Todos", "body": "0 offen",
				"userInfo": map[string]any{"tern": map[string]any{"id": show.ID, "tag": "todos", "dataJSON": show.Data}}})
			if err := a.Notify("click", string(tapped)); err != nil {
				t.Fatal(err)
			}
			h.take("tap the notification", nil, nil)
			if s := screen(a); !strings.Contains(s, "Nichts zu tun.") || strings.Contains(s, "Mitteilungen") {
				t.Fatalf("after the tap, not the todos tab: %s", s)
			}
			h.tap("Gerät")
			h.answer(h.request("notify.exact"), `{"value":true}`)
			if s := atBottom(a); !strings.Contains(s, "Getippt: Todos") {
				t.Fatalf("the tap's note: %s", s)
			}

			// Scheduled: a time, five seconds on.
			h.tap("In 5 s")
			h.log[len(h.log)-1] = clock.ReplaceAllString(h.log[len(h.log)-1], `\"at\":T`)
			p = h.request("notify.show")
			var later struct {
				At  float64
				Tag string
			}
			_ = json.Unmarshal([]byte(p.Arg), &later)
			if later.At == 0 || later.Tag != "later-5" {
				t.Fatalf("scheduled %s", p.Arg)
			}
			h.answer(p, `{"value":null}`)

			// Push: the subscription's endpoint is APNs', with the token.
			h.tap("Push abonnieren")
			p = h.request("push.subscribe")
			if p.Arg != `{"applicationServerKey":"","userVisibleOnly":true}` {
				t.Fatalf("push.subscribe %s", p.Arg)
			}
			h.answer(p, `{"value":{"endpoint":"https://api.sandbox.push.apple.com/3/device/`+strings.Repeat("ab12", 16)+`","expirationTime":null,"keys":{}}}`)
			if s := atBottom(a); !strings.Contains(s, "Abonniert") || !strings.Contains(s, "ab12ab12ab12ab12 ab12ab12ab12ab12") {
				t.Fatalf("subscribed: %s", s)
			}
			// A push while the app runs, as APNs delivers it.
			if err := a.Notify("push", `{"shown":true,"userInfo":{"aps":{"alert":{"title":"Neu","body":"Ein Todo"}},"tern":{"url":"/todos"}}}`); err != nil {
				t.Fatal(err)
			}
			h.take("push", nil, nil)
			if s := atBottom(a); !strings.Contains(s, "Push: Neu") {
				t.Fatalf("push: %s", s)
			}
			logs[eng] = h.log
		})
	}
	// Which step a patch lands in depends on timing (a slow machine
	// settles a promise a step later): compare every patch in order.
	g, q := allPatches(t, logs["go"]), allPatches(t, logs["quickjs"])
	for i := 0; i < len(g) && i < len(q); i++ {
		if g[i] != q[i] {
			t.Fatalf("the engines' patches differ at patch %d:\ncompiled %.800s\nQuickJS  %.800s", i, g[i], q[i])
		}
	}
	if len(g) != len(q) {
		t.Fatalf("%d patches in Go, %d in QuickJS", len(g), len(q))
	}
}
