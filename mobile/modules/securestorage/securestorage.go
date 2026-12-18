// Package securestorage is Tern Native's secure storage, a native module
// that every app has: @ternkit/tern/device's secureStorage. It keeps small
// secrets, such as tokens, in the iOS Keychain (ios/SecureStorage.swift)
// and, on Android, in the app's preferences encrypted with AES-GCM under a
// key in the Android Keystore (android/SecureStorage.java).
//
// An item set with { biometrics: true } can only be read after Face ID,
// Touch ID or a fingerprint (or the device passcode, with passcode: true):
// on iOS a Keychain item with an access control, on Android a value
// whose key is wrapped with a Keystore key that needs the user's
// authentication, which BiometricPrompt unlocks (package biometrics).
//
// The Go side checks keys and values, so both platforms take the same
// ones, and tells the app's listeners about changes (the change event);
// the glue only stores. It is written as any app's module is, and is the
// reference for writing one (docs/native/modules.md).
package securestorage

import (
	"unicode"
	"unicode/utf8"

	"github.com/Unfield/Tern/mobile/module"
	"github.com/Unfield/Tern/mobile/modules/biometrics"
)

// Limits: a Keychain item and an encrypted preference hold more, but
// secure storage is for secrets, not data.
const (
	MaxKey   = 256
	MaxValue = 64 << 10
)

// Change is the change event's value.
type Change struct {
	// Key is the key that changed ("" for clear).
	Key string `json:"key"`
	// Op is set, remove or clear.
	Op string `json:"op"`
}

// SetOptions are set's options.
type SetOptions struct {
	// Biometrics makes reading the item ask for Face ID, Touch ID or a
	// fingerprint. A face or finger enrolled later makes the item
	// unreadable (get returns null), unless Passcode is set.
	Biometrics bool `json:"biometrics,omitempty"`
	// Passcode lets the device passcode stand in for biometrics.
	Passcode bool `json:"passcode,omitempty"`
}

// GetOptions are get's options: the prompt's texts, for an item that
// needs biometrics (biometrics.Options' Reason, Title and Cancel).
type GetOptions = biometrics.Options

// Module is the module tern native compiles into every app.
var Module = &module.Module{
	Name:    "secureStorage",
	IOS:     module.IOS{Class: "SecureStorageModule"},
	Android: module.Android{Class: "land.tern.modules.SecureStorageModule"},
	Setup: func(s *module.Setup) {
		s.Func("get", get)
		s.Func("set", set)
		s.Func("remove", remove)
		s.Func("keys", keys)
		s.Func("clear", clearAll)
		s.Event("change", Change{})
	},
}

// CheckKey reports whether key is one secure storage takes.
func CheckKey(key string) error {
	switch {
	case key == "":
		return module.Errorf("TypeError", "secureStorage: a key can't be empty")
	case !utf8.ValidString(key) || utf8.RuneCountInString(key) > MaxKey:
		return module.Errorf("TypeError", "secureStorage: a key is at most %d characters of UTF-8", MaxKey)
	}
	for _, r := range key {
		if unicode.IsControl(r) {
			return module.Errorf("TypeError", "secureStorage: a key can't have control characters")
		}
	}
	return nil
}

func get(c *module.Ctx, key string, o *GetOptions) (*string, error) {
	if err := CheckKey(key); err != nil {
		return nil, err
	}
	if o == nil {
		o = &GetOptions{}
	}
	if err := o.Check("secureStorage.get", false); err != nil {
		return nil, err
	}
	o.Passcode = false // the item says whether the passcode may stand in
	var v *string
	err := c.NativeInto(&v, "get", key, o)
	return v, biometrics.NameError(err)
}

func set(c *module.Ctx, key, value string, o *SetOptions) error {
	if err := CheckKey(key); err != nil {
		return err
	}
	if len(value) > MaxValue {
		return module.Errorf("QuotaExceededError", "secureStorage: a value is at most %d KB", MaxValue>>10)
	}
	if !utf8.ValidString(value) {
		return module.Errorf("TypeError", "secureStorage: a value must be UTF-8 text")
	}
	if o == nil {
		o = &SetOptions{}
	}
	if o.Passcode && !o.Biometrics {
		return module.Errorf("TypeError", "secureStorage: passcode is a fallback for biometrics: set biometrics too")
	}
	if _, err := c.Native("set", key, value, o); err != nil {
		return biometrics.NameError(err)
	}
	c.Emit("change", Change{Key: key, Op: "set"})
	return nil
}

func remove(c *module.Ctx, key string) error {
	if err := CheckKey(key); err != nil {
		return err
	}
	if _, err := c.Native("remove", key); err != nil {
		return err
	}
	c.Emit("change", Change{Key: key, Op: "remove"})
	return nil
}

func keys(c *module.Ctx) ([]string, error) {
	out := []string{}
	err := c.NativeInto(&out, "keys")
	if out == nil {
		out = []string{}
	}
	return out, err
}

func clearAll(c *module.Ctx) error {
	if _, err := c.Native("clear"); err != nil {
		return err
	}
	c.Emit("change", Change{Op: "clear"})
	return nil
}
