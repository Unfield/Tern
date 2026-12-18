// Package authsession is Tern Native's browser sign-in, a native module
// that every app has: @ternkit/tern/device's openAuthSession. It opens a
// sign-in page (an OAuth or OpenID Connect authorization URL) in the
// system's browser and returns the URL the page redirected to with the
// app's callback scheme: ASWebAuthenticationSession on iOS
// (ios/AuthSession.swift), a Custom Tab or the default browser on Android
// (android/AuthSessionModule.java), whose callback comes back as a link to
// the app's activity.
//
// The Go side checks the URL and the scheme, so both platforms take the
// same ones; the glue opens the browser.
package authsession

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/Unfield/Tern/mobile/module"
)

// Options are openAuthSession's options.
type Options struct {
	// Ephemeral asks for a browser session that shares no cookies with
	// the browser and keeps none: the user signs in afresh. iOS always
	// honors it; on Android it needs a browser whose Custom Tabs support
	// ephemeral browsing, others ignore it.
	Ephemeral bool `json:"ephemeral,omitempty"`
}

// Errors are the names of the errors open rejects with, besides
// TypeError for a bad argument.
var Errors = []string{"InvalidStateError", "NotSupportedError", "OperationError"}

// Module is the module; every app has it.
var Module = &module.Module{
	Name:    "authsession",
	IOS:     module.IOS{Class: "AuthSessionModule"},
	Android: module.Android{Class: "land.tern.modules.AuthSessionModule"},
	Setup: func(s *module.Setup) {
		s.Func("open", open)
	},
}

// schemeRe is a callback scheme: a URL scheme in lower case.
var schemeRe = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)

// MaxURL bounds the sign-in URL.
const MaxURL = 8192

// Check validates open's arguments and returns the scheme in lower case.
func Check(raw, scheme string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(raw) > MaxURL {
		return "", &module.Error{Name: "TypeError", Message: "openAuthSession: give the sign-in page's http or https URL"}
	}
	scheme = strings.ToLower(strings.TrimSuffix(scheme, "://"))
	scheme = strings.TrimSuffix(scheme, ":")
	if !schemeRe.MatchString(scheme) || scheme == "http" || scheme == "https" {
		return "", &module.Error{Name: "TypeError", Message: "openAuthSession: give the callback's URL scheme, such as \"shelf\", one of tern.json's mobile.scheme and mobile.schemes"}
	}
	return scheme, nil
}

// open opens url and returns the callback URL, or nil when the user
// closed the browser without one.
func open(c *module.Ctx, raw, scheme string, o *Options) (*string, error) {
	scheme, err := Check(raw, scheme)
	if err != nil {
		return nil, err
	}
	if o == nil {
		o = &Options{}
	}
	var out *string
	if err := c.NativeInto(&out, "open", raw, scheme, o); err != nil {
		var e *module.Error
		if errors.As(err, &e) && e.Name != "TypeError" && !slices.Contains(Errors, e.Name) {
			e.Name = "OperationError"
		}
		return nil, err
	}
	if out != nil && !strings.HasPrefix(strings.ToLower(*out), scheme+":") {
		return nil, &module.Error{Name: "OperationError", Message: "openAuthSession: the callback has another scheme"}
	}
	return out, nil
}
