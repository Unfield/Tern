// Package securestorage is Tern Native's secure storage, a native module
// that every app has: @ternkit/tern/device's secureStorage. It keeps small
// secrets, such as tokens, in the iOS Keychain (ios/SecureStorage.swift)
// and, on Android, in the app's preferences encrypted with AES-GCM under a
// key in the Android Keystore (android/SecureStorage.java).
//
// The Go side checks keys and values, so both platforms take the same
// ones, and tells the app's listeners about changes (the change event);
// the glue only stores. It is written as any app's module is, and is the
// reference for writing one (docs/native.md, "Native modules").
package securestorage

import (
	"unicode"
	"unicode/utf8"

	"github.com/Unfield/Tern/mobile/module"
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

func get(c *module.Ctx, key string) (*string, error) {
	if err := CheckKey(key); err != nil {
		return nil, err
	}
	var v *string
	err := c.NativeInto(&v, "get", key)
	return v, err
}

func set(c *module.Ctx, key, value string) error {
	if err := CheckKey(key); err != nil {
		return err
	}
	if len(value) > MaxValue {
		return module.Errorf("QuotaExceededError", "secureStorage: a value is at most %d KB", MaxValue>>10)
	}
	if !utf8.ValidString(value) {
		return module.Errorf("TypeError", "secureStorage: a value must be UTF-8 text")
	}
	if _, err := c.Native("set", key, value); err != nil {
		return err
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
