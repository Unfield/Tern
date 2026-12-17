package mobile

import "time"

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
