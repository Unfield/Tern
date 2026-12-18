// Package biometrics is Tern Native's biometric authentication, a native
// module that every app has: @ternkit/tern/device's biometrics. It asks
// for Face ID, Touch ID or Optic ID on iOS (LocalAuthentication,
// ios/Biometrics.swift) and for a fingerprint, face or iris on Android
// (the framework's BiometricPrompt, android/BiometricsModule.java), with
// the device passcode as an optional fallback. Secure storage's items that
// need biometrics (mobile/modules/securestorage) use the same prompt on
// Android (android/Biometrics.java).
//
// The Go side checks the options and names the outcomes, so both
// platforms report them alike; the glue asks the system.
package biometrics

import (
	"errors"
	"slices"
	"unicode/utf8"

	"github.com/Unfield/Tern/mobile/module"
)

// Permission is the permission's name in tern.json's mobile.permissions:
// its reason is iOS's NSFaceIDUsageDescription; false leaves Face ID's
// usage description and Android's USE_BIOMETRIC out.
const Permission = "biometrics"

// DefaultReason is the usage description when tern.json gives none.
const DefaultReason = "The app uses Face ID to confirm it's you."

// Kinds are the kinds of biometrics a device can have; "none" if it has
// none.
var Kinds = []string{"faceId", "touchId", "opticId", "fingerprint", "face", "iris", "none"}

// Reasons are why biometrics aren't available.
var Reasons = []string{"notSupported", "notEnrolled", "lockedOut", "notAllowed"}

// Availability is availability's result.
type Availability struct {
	// Kind is the kind of biometrics the device has (Kinds).
	Kind string `json:"kind"`
	// Available is whether authenticate can ask for them now.
	Available bool `json:"available"`
	// Reason is why not (Reasons), when Available is false.
	Reason string `json:"reason,omitempty"`
	// Passcode is whether the device has a passcode, which
	// authenticate({ passcode: true }) can fall back to.
	Passcode bool `json:"passcode"`
}

// Options are authenticate's options, which secure storage's prompt
// takes too.
type Options struct {
	// Reason says why the app asks; iOS shows it under Touch ID and
	// with the passcode, Android under the title.
	Reason string `json:"reason"`
	// Title is Android's prompt title. Default: the app's name.
	Title string `json:"title,omitempty"`
	// Cancel is the cancel button's label. Default: the system's.
	Cancel string `json:"cancel,omitempty"`
	// Passcode lets the device passcode (PIN, pattern, password) stand
	// in for biometrics.
	Passcode bool `json:"passcode,omitempty"`
}

// MaxText is the most characters of a prompt's text.
const MaxText = 200

// Check checks a prompt's options: what says where they come from, such
// as "biometrics.authenticate".
func (o *Options) Check(what string, needReason bool) error {
	if needReason && o.Reason == "" {
		return module.Errorf("TypeError", "%s: give a reason, which the prompt shows", what)
	}
	for _, s := range []string{o.Reason, o.Title, o.Cancel} {
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxText {
			return module.Errorf("TypeError", "%s: a prompt's texts are at most %d characters of UTF-8", what, MaxText)
		}
	}
	return nil
}

// Errors are the names of the errors authenticate rejects with, besides
// TypeError for bad options.
var Errors = []string{
	"AbortError",          // the user canceled, or the system did (the app left the screen)
	"NotEnrolledError",    // no face or fingerprint is set up (or no passcode, with passcode)
	"LockedOutError",      // too many failed tries: biometrics are locked until the passcode is entered
	"AuthenticationError", // the face or finger wasn't recognized, and the prompt gave up
	"NotAllowedError",     // the app may not use biometrics (mobile.permissions.biometrics, or the user's setting)
	"NotSupportedError",   // the device has no biometrics
	"OperationError",      // anything else
}

// Module is the module tern native compiles into every app.
var Module = &module.Module{
	Name: "biometrics",
	Permissions: []module.Permission{{
		Name: Permission, Reason: DefaultReason, IOS: "NSFaceIDUsageDescription",
		Android: []string{"android.permission.USE_BIOMETRIC"},
	}},
	IOS:     module.IOS{Class: "BiometricsModule"},
	Android: module.Android{Class: "land.tern.modules.BiometricsModule"},
	Setup: func(s *module.Setup) {
		s.Func("availability", availability)
		s.Func("authenticate", authenticate)
	},
}

func availability(c *module.Ctx) (Availability, error) {
	var a Availability
	if err := c.NativeInto(&a, "availability"); err != nil {
		return a, err
	}
	return Normalize(a), nil
}

// Normalize makes the glue's answer consistent: a known kind, a reason
// only when not available, and one when not.
func Normalize(a Availability) Availability {
	if !slices.Contains(Kinds, a.Kind) {
		a.Kind = "none"
	}
	if a.Available {
		a.Reason = ""
		return a
	}
	if !slices.Contains(Reasons, a.Reason) {
		a.Reason = "notSupported"
	}
	return a
}

func authenticate(c *module.Ctx, o Options) error {
	if err := o.Check("biometrics.authenticate", true); err != nil {
		return err
	}
	_, err := c.Native("authenticate", o)
	return NameError(err)
}

// NameError keeps the errors the glue reports to Errors: any other name
// becomes OperationError.
func NameError(err error) error {
	var e *module.Error
	if errors.As(err, &e) && !slices.Contains(Errors, e.Name) && e.Name != "TypeError" {
		return module.Errorf("OperationError", "%s", e.Error())
	}
	return err
}
