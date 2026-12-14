package htmltext

import (
	"os"
	"testing"
)

func TestConvert(t *testing.T) {
	in := `<!doctype html><html><head><title>Hi</title><style>p{color:red}</style></head><body>
<h1>Welcome,   Ada!</h1>
<p>Thanks for signing up. <a href="https://example.com/confirm?t=1">Confirm your email</a> to start.</p>
<ul><li>One</li><li>Two &amp; three</li></ul>
<p>Line<br>break</p><a href="https://example.com">https://example.com</a>
<pre>  code
  block</pre>
</body></html>`
	want := "Welcome, Ada!\n\nThanks for signing up. Confirm your email (https://example.com/confirm?t=1) to start.\n\n- One\n- Two & three\n\nLine\nbreak\n\nhttps://example.com\n\n  code\n  block"
	if got := Convert(in); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestConvertHidden(t *testing.T) {
	in := `<div style="color:red; DISPLAY: none">preview <div>nested</div> text</div><p>Shown&nbsp;text&#8203;</p>` +
		`<span hidden>gone</span><table role="presentation"><tr><td style="height:16px">&nbsp;</td></tr></table><p>After<img src="x.png" alt="">`
	if got, want := Convert(in), "Shown text\n\nAfter"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// testdata/components.html is an email made of the @ternkit/tern/email
// components, as packages/tern/src/email/Fixture.test.svelte renders it.
func TestConvertComponents(t *testing.T) {
	in, err := os.ReadFile("testdata/components.html")
	if err != nil {
		t.Fatal(err)
	}
	want := `Acme

Welcome, Ada!

Read the docs (https://example.com/docs) or run acme init.

Confirm your email (https://example.com/confirm?t=1)

acme init
  --name demo

Left

Right

Wide

Narrow

Alert

On a colored background

You get this because you signed up.`
	if got := Convert(string(in)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
