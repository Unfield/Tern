// Package qrscanner is Tern Native's QR code scanner, a native module
// that every app has: @ternkit/tern/device's scanQR. It opens a
// full-screen camera view and returns the text of the first QR code it
// reads, or nil when the user closes it: AVFoundation's metadata output
// on iOS (ios/QRScanner.swift). Android has no QR reader in the platform,
// so its glue (android/QRScannerModule.java) answers NotSupportedError and
// Tern UI's QRScanner offers its paste field instead.
//
// The Go side checks the options and keeps the error names to one list,
// so both platforms report alike; the glue runs the camera.
package qrscanner

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Unfield/Tern/mobile/module"
)

// Options are scanQR's options.
type Options struct {
	// Prompt is the line under the viewfinder. Default: "Point the
	// camera at a QR code."
	Prompt string `json:"prompt,omitempty"`
	// Cancel is the close button's accessible name. Default: "Cancel".
	Cancel string `json:"cancel,omitempty"`
}

// MaxText is the most characters of Prompt and Cancel.
const MaxText = 200

// MaxResult bounds a scanned text: a QR code holds at most 7089 digits.
const MaxResult = 8192

// Errors are the names scan rejects with, besides TypeError:
// NotFoundError (no camera), NotAllowedError (the user or tern.json's
// mobile.permissions.camera said no), InvalidStateError (a scanner is
// open), NotSupportedError (no scanner on this platform) and
// OperationError (anything else).
var Errors = []string{"NotFoundError", "NotAllowedError", "InvalidStateError", "NotSupportedError", "OperationError"}

// Module is the module; every app has it.
var Module = &module.Module{
	Name:    "qrscanner",
	IOS:     module.IOS{Class: "QRScannerModule"},
	Android: module.Android{Class: "land.tern.modules.QRScannerModule"},
	Setup: func(s *module.Setup) {
		s.Func("scan", scan)
		s.Func("availability", availability)
	},
}

// Reasons are why scanning isn't available: the device has no camera,
// the app may not use it (the user said no, or tern.json's
// mobile.permissions.camera is false), or this platform has no scanner.
var Reasons = []string{"noCamera", "notAllowed", "notSupported"}

// Availability is availability's result.
type Availability struct {
	// Available is whether scan can open the scanner now; the first scan
	// may still ask for the camera.
	Available bool `json:"available"`
	// Reason is why not (Reasons), when Available is false.
	Reason string `json:"reason,omitempty"`
}

// availability says whether scan can open the scanner.
func availability(c *module.Ctx) (*Availability, error) {
	var a Availability
	if err := c.NativeInto(&a, "availability"); err != nil {
		var e *module.Error
		if errors.As(err, &e) && e.Name == "NotSupportedError" {
			return &Availability{Reason: "notSupported"}, nil
		}
		return nil, err
	}
	if a.Available {
		a.Reason = ""
	} else if !slices.Contains(Reasons, a.Reason) {
		a.Reason = "notSupported"
	}
	return &a, nil
}

// Check checks scan's options and fills in the defaults.
func (o *Options) Check() error {
	for _, s := range []string{o.Prompt, o.Cancel} {
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxText {
			return module.Errorf("TypeError", "scanQR: prompt and cancel are at most %d characters of UTF-8", MaxText)
		}
	}
	if strings.TrimSpace(o.Prompt) == "" {
		o.Prompt = "Point the camera at a QR code."
	}
	if strings.TrimSpace(o.Cancel) == "" {
		o.Cancel = "Cancel"
	}
	return nil
}

// scan opens the scanner and returns the code's text, or nil when the
// user closed it.
func scan(c *module.Ctx, o *Options) (*string, error) {
	if o == nil {
		o = &Options{}
	}
	if err := o.Check(); err != nil {
		return nil, err
	}
	var out *string
	if err := c.NativeInto(&out, "scan", o); err != nil {
		var e *module.Error
		if errors.As(err, &e) && !slices.Contains(Errors, e.Name) {
			e.Name = "OperationError"
		}
		return nil, err
	}
	if out != nil && (len(*out) > MaxResult || !utf8.ValidString(*out)) {
		return nil, &module.Error{Name: "OperationError", Message: "scanQR: the code's text isn't UTF-8 of at most 8192 bytes"}
	}
	return out, nil
}
