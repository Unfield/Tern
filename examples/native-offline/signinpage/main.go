// Command signinpage is a stand-in sign-in page for trying
// openAuthSession: /authorize shows a form, and signing in redirects to
// the redirect_uri (the app's callback scheme) with a code and the state,
// as an OAuth server does. It is for a simulator or emulator on this
// machine, not a real sign-in.
//
//	go run ./signinpage            # http://localhost:8765/authorize
//	adb reverse tcp:8765 tcp:8765  # the emulator's localhost:8765 is this one
package main

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
)

var page = template.Must(template.New("").Parse(`<!doctype html>
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Test sign-in</title>
<style>body{font:18px system-ui;margin:2rem}button{font:inherit;padding:.6rem 1.2rem;margin:.3rem 0}</style>
<h1>Test sign-in</h1>
<p>Offline Notes asks to sign you in.</p>
<form method="post" action="/approve">
<input type="hidden" name="redirect_uri" value="{{.Redirect}}">
<input type="hidden" name="state" value="{{.State}}">
<button name="answer" value="yes">Sign in</button>
<button name="answer" value="no">Deny</button>
</form>`))

func main() {
	http.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		_ = page.Execute(w, map[string]string{"Redirect": q.Get("redirect_uri"), "State": q.Get("state")})
	})
	http.HandleFunc("POST /approve", func(w http.ResponseWriter, r *http.Request) {
		to, err := url.Parse(r.FormValue("redirect_uri"))
		if err != nil || to.Scheme == "" || strings.HasPrefix(to.Scheme, "http") {
			http.Error(w, "redirect_uri: give the app's callback, such as offlinenotes-auth://done", http.StatusBadRequest)
			return
		}
		q := to.Query()
		if r.FormValue("answer") == "yes" {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			q.Set("code", hex.EncodeToString(b))
		} else {
			q.Set("error", "access_denied")
		}
		q.Set("state", r.FormValue("state"))
		to.RawQuery = q.Encode()
		http.Redirect(w, r, to.String(), http.StatusFound)
	})
	log.Println("sign-in page on http://localhost:8765/authorize")
	log.Fatal(http.ListenAndServe("localhost:8765", nil))
}
