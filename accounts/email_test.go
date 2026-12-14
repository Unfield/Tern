package accounts

import (
	"strings"
	"testing"
)

func TestEmailHTML(t *testing.T) {
	link := "https://example.com/verify?token=a&b"
	got := emailHTML("de", "Confirm <it>", "Hello Ada,\n\nConfirm it here:\n"+link+"\n\nOr paste "+link+" anywhere.", link, "Confirm")
	for _, want := range []string{
		`<html lang="de">`,
		`<title>Confirm &lt;it&gt;</title>`,
		`<p style="margin:0 0 16px;font-size:16px;line-height:24px;color:#18181b">Hello Ada,</p>`,
		`>Confirm it here:</p>`,
		// The line with the link is a button, padded for Outlook too.
		`mso-padding-alt:12px 24px"><a href="https://example.com/verify?token=a&amp;b" style="display:inline-block;padding:12px 24px;`,
		// Elsewhere it's a link.
		`Or paste <a href="https://example.com/verify?token=a&amp;b" style="color:#18181b">Confirm</a> anywhere.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if n, tables := strings.Count(got, "<table "), strings.Count(got, `<table role="presentation"`); n != tables {
		t.Errorf("%d of %d tables are layout tables", tables, n)
	}
	if strings.Contains(emailHTML("en", "Changed", "Hello,\n\nIt changed.", "", ""), "<a ") {
		t.Error("an email without a link has one")
	}
}
