package kit

import (
	"strings"
	"testing"
)

func TestEmailBanner(t *testing.T) {
	e := Email{Subject: "Hi <Ada>", HTML: `<html><body style="margin:0"><div style="display:flex"><img src="a.png"></div></body></html>`}
	got := withBanner(e.HTML, emailBanner("Welcome", e))
	if !strings.HasPrefix(got, `<html><body style="margin:0"><div style="font:13px`) {
		t.Errorf("the banner isn't at the start of the body: %s", got)
	}
	for _, want := range []string{"Subject: <b>Hi &lt;Ada&gt;</b>", "0.1 KB", `href="/__tern/emails/Welcome?text"`, "<li>display: flex and grid", "<li>Images without alt text", "<li>Images without a width"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}
