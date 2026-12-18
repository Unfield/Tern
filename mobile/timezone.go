package mobile

import (
	"strings"
	"time"
)

// SetTimeZone sets the time zone the app's dates are in (Date's local
// time, toLocaleString), from the phone's: name is its IANA name, such
// as Europe/Berlin, and offset its offset from UTC now, in seconds. Go on
// iOS and Android can't read the phone's zone itself, so without this
// call local time is UTC. A zone Go has no data for is used with the
// offset only, which is right until the next daylight saving change.
// The hosts call it at start.
func SetTimeZone(name string, offset int) {
	if loc, err := time.LoadLocation(name); err == nil && name != "" {
		time.Local = loc
		return
	}
	time.Local = time.FixedZone(name, offset)
}

// timeZoneName is the IANA name of the zone SetTimeZone set, for Intl's
// resolvedOptions().timeZone; "" when no host set one.
func timeZoneName() string {
	if n := time.Local.String(); n != "Local" && n != "" {
		return n
	}
	return ""
}

// localeTag makes a platform's locale identifier a BCP 47 tag: de_DE is
// de-DE, en_US@calendar=gregorian and en_US_POSIX are en-US.
func localeTag(id string) string {
	if i := strings.IndexByte(id, '@'); i >= 0 {
		id = id[:i]
	}
	id = strings.TrimSuffix(strings.ReplaceAll(strings.TrimSpace(id), "_", "-"), "-POSIX")
	return id
}
