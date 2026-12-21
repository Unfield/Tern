package mobile

import (
	"encoding/json"
	"testing"
)

func TestLinkPath(t *testing.T) {
	for raw, want := range map[string]string{
		"shelf://books/3":                     "/books/3",
		"shelf:///books/3":                    "/books/3",
		"shelf:books/3":                       "/books/3",
		"shelf://":                            "/",
		"shelf://books?sort=new#top":          "/books?sort=new#top",
		"https://example.com/books/3?x=1":     "/books/3?x=1",
		"https://example.com":                 "/",
		"https://example.com//evil.com/x":     "/evil.com/x",
		"shelf://a%20b/c":                     "/a%20b/c",
		"HTTPS://Example.com/Books":           "/Books",
		"https://example.com/app/books#about": "/app/books#about",
		// Invite links keep their query as it came, encoding included.
		"https://chat.keel.run/?server=matrix.example.org":            "/?server=matrix.example.org",
		"https://chat.keel.run?server=matrix.example.org":             "/?server=matrix.example.org",
		"https://chat.keel.run/?server=https%3A%2F%2Fm.example.org&x": "/?server=https%3A%2F%2Fm.example.org&x",
		"https://chat.keel.run/join/3f6c1b0e?via=a+b&via=c":           "/join/3f6c1b0e?via=a+b&via=c",
		"keelchat://join/3f6c1b0e?server=m.example.org":               "/join/3f6c1b0e?server=m.example.org",
	} {
		got, err := linkPath(raw)
		if err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, bad := range []string{"", "books/3", "://x", " ", "https:///nohost"} {
		if p, err := linkPath(bad); err == nil {
			t.Errorf("%q: %q, no error", bad, p)
		}
	}
}

// TestBridgeLinks keeps a link that launched the app until it runs, and
// delivers one that comes while it runs at the next tick.
func TestBridgeLinks(t *testing.T) {
	closed := 0
	tr, body, _ := listTree(0, 2)
	b := NewBridge(Options{CSS: testCSS, Engine: func() (Engine, error) {
		return &fakeEngine{root: body, ops: tr.ops, closed: &closed}, nil
	}})
	if err := b.OpenURL("shelf://books/3"); err != nil {
		t.Fatal(err)
	}
	if err := b.OpenURL("books"); err == nil {
		t.Fatal("not a URL: no error")
	}
	if _, err := b.Start(390, 600, "{}"); err != nil {
		t.Fatal(err)
	}
	links := func() []link {
		var out []link
		for _, e := range b.App().rt.drain() {
			if e.Kind == openEvent {
				var l link
				if err := json.Unmarshal([]byte(e.Body), &l); err != nil {
					t.Fatal(err)
				}
				out = append(out, l)
			}
		}
		return out
	}
	if ls := links(); len(ls) != 1 || ls[0] != (link{URL: "shelf://books/3", Path: "/books/3"}) {
		t.Fatalf("after the start: %+v", ls)
	}
	if err := b.OpenURL("https://example.com/books/4"); err != nil {
		t.Fatal(err)
	}
	if ls := links(); len(ls) != 1 || ls[0].Path != "/books/4" {
		t.Fatalf("while running: %+v", ls)
	}
}
