package dev

import (
	"time"

	"modernc.org/libc"
)

// syncTimeZone sets musl's TZ to time.Local's rules (see posixTZ).
func syncTimeZone() {
	if time.Local.String() == "Local" || time.Local.String() == "" {
		return // no host set a zone
	}
	name, err := libc.CString("TZ")
	if err != nil {
		return
	}
	value, err := libc.CString(posixTZ(time.Local, time.Now()))
	if err != nil {
		return
	}
	tls := libc.NewTLS()
	defer tls.Close()
	libc.Xsetenv(tls, name, value, 1)
	libc.Xtzset(tls)
	// musl keeps the strings it was given (setenv copies; these are freed).
	libc.Xfree(tls, name)
	libc.Xfree(tls, value)
}
