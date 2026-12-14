package kit

import (
	"context"

	"github.com/Unfield/Tern/internal/htmltext"
	"github.com/Unfield/Tern/internal/ssr"
)

// Email is a rendered email template; see App.RenderEmail.
type Email struct {
	Subject string
	HTML    string
	// Text is the plain-text version, made from the HTML.
	Text string
}

// ErrNoEmails is returned by RenderEmail when the app has no src/emails.
var ErrNoEmails = ssr.ErrNoEmails

// RenderEmail renders the email template src/emails/<name>.svelte with
// props, which are passed to the component as JSON. The template's
// <svelte:head><title> is the subject:
//
//	<script lang="ts">
//		let { name, link }: { name: string; link: string } = $props();
//	</script>
//
//	<svelte:head><title>Welcome, {name}</title></svelte:head>
//	<h1>Welcome, {name}!</h1>
//	<p><a href={link}>Confirm your email</a></p>
//
// Templates render with the same engine as pages; under tern dev they
// update as you edit them, and /__tern/emails previews them. Send the
// result with the mail package.
func (a *App) RenderEmail(ctx context.Context, name string, props any) (Email, error) {
	res, err := a.renderTemplate(ctx, ssr.Emails, name, props)
	if err != nil {
		return Email{}, err
	}
	return Email{Subject: res.Title, HTML: res.HTML, Text: htmltext.Convert(res.HTML)}, nil
}
