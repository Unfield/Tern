package kit

import (
	"encoding/json"
	"testing"
)

// A load answering a client navigation sees the page's URL, not its
// /__data.json, so a redirect built from it lands on the page.
func TestDataRequestURLIsThePage(t *testing.T) {
	m := &Manifest{
		AppHTML: testHTML,
		Routes: []RouteDef{
			{ID: "/d/id.param", Page: &PageDef{Load: LoadOf(func(c *Ctx) (map[string]string, error) {
				return map[string]string{"path": c.URL().Path, "query": c.URL().RawQuery, "req": c.Request.URL.Path}, nil
			})}},
			{ID: "/", Page: &PageDef{Load: LoadOf(func(c *Ctx) (map[string]string, error) {
				return map[string]string{"path": c.URL().Path}, nil
			})}},
		},
	}
	a, _ := newTestApp(t, m)
	for _, tc := range []struct{ target, path, query string }{
		{"/d/42/__data.json?tab=files", "/d/42", "tab=files"},
		{"/d/42/__data.json?tab=files&" + reuseParam + "=%5B%5D", "/d/42", "tab=files"},
		{"/__data.json", "/", ""},
	} {
		p := jsonPayload(t, do(t, a, "GET", tc.target, nil))
		var got map[string]string
		if err := json.Unmarshal(p.Nodes[len(p.Nodes)-1], &got); err != nil {
			t.Fatalf("%s: %v (%s)", tc.target, err, p.Nodes[len(p.Nodes)-1])
		}
		if got["path"] != tc.path || got["query"] != tc.query {
			t.Errorf("%s: URL() = %q ? %q, want %q ? %q", tc.target, got["path"], got["query"], tc.path, tc.query)
		}
		if r, ok := got["req"]; ok && r != tc.path {
			t.Errorf("%s: Request.URL.Path = %q", tc.target, r)
		}
	}
}
