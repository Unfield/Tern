//go:build !linux

package dev

// syncTimeZone: elsewhere modernc.org/libc's local time is Go's
// time.Local, which the host sets.
func syncTimeZone() {}
