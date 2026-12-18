package dev

import (
	"fmt"
	"strings"
	"time"
)

// QuickJS's Date takes local time from the C library's localtime_r. On
// iOS (Darwin) modernc.org/libc answers from Go's time.Local, which the
// host sets from the phone's zone (mobile.SetTimeZone). On Android it is
// musl's, which reads the TZ variable and zoneinfo files Android doesn't
// have, so local time was UTC in tern native dev while a release build
// had the phone's zone. syncTimeZone (timezone_linux.go) gives musl the
// zone as a POSIX TZ rule made from time.Local.

// posixTZ is loc as a POSIX TZ string, such as CET-1CEST,M3.5.0,M10.5.0/3:
// its standard and daylight saving offsets and the rules of the year of
// now's transitions, as the last part of a TZif file says them.
func posixTZ(loc *time.Location, now time.Time) string {
	now = now.In(loc)
	y := now.Year()
	jan := time.Date(y, time.January, 1, 12, 0, 0, 0, loc)
	jul := time.Date(y, time.July, 1, 12, 0, 0, 0, loc)
	janName, janOff := jan.Zone()
	julName, julOff := jul.Zone()
	if janOff == julOff {
		return tzName(janName, janOff) + tzOffset(-janOff)
	}
	// The daylight saving period of this year: in the northern half the
	// one July is in, in the southern the one January is in.
	dst, stdName, stdOff, dstName, dstOff := jul, janName, janOff, julName, julOff
	if janOff > julOff {
		dst, stdName, stdOff, dstName, dstOff = jan, julName, julOff, janName, janOff
	}
	start, end := dst.ZoneBounds()
	// With zone data whose rules after its last transition come from the
	// TZif footer (Go's own zoneinfo.zip, as on Windows), a period that
	// spans New Year, as the southern half's does, is cut at it: follow
	// it back and forward while the offset stays the same.
	for i := 0; i < 4 && !start.IsZero(); i++ {
		prev := start.Add(-time.Second)
		if _, off := prev.Zone(); off != dstOff {
			break
		}
		s, _ := prev.ZoneBounds()
		if s.IsZero() || !s.Before(start) {
			break
		}
		start = s
	}
	for i := 0; i < 4 && !end.IsZero(); i++ {
		if _, off := end.Zone(); off != dstOff {
			break
		}
		_, e := end.ZoneBounds()
		if e.IsZero() || !e.After(end) {
			break
		}
		end = e
	}
	if start.IsZero() || end.IsZero() {
		return tzName(stdName, stdOff) + tzOffset(-stdOff)
	}
	var b strings.Builder
	b.WriteString(tzName(stdName, stdOff))
	b.WriteString(tzOffset(-stdOff))
	b.WriteString(tzName(dstName, dstOff))
	if dstOff-stdOff != 3600 {
		b.WriteString(tzOffset(-dstOff))
	}
	// Each change at the wall time of the zone it ends.
	b.WriteString(tzRule(start.Add(time.Duration(stdOff) * time.Second).UTC()))
	b.WriteString(tzRule(end.Add(time.Duration(dstOff) * time.Second).UTC()))
	return b.String()
}

// tzChar reports whether a TZ string's <name> may hold r.
func tzChar(r rune) bool {
	return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '-'
}

// tzName is a zone's abbreviation for a TZ string: <name>, or the offset
// when the name has characters TZ doesn't take.
func tzName(name string, off int) string {
	ok := len(name) >= 3
	for _, r := range name {
		if !tzChar(r) {
			ok = false
		}
	}
	if !ok {
		sign := '+'
		if off < 0 {
			sign, off = '-', -off
		}
		name = fmt.Sprintf("%c%02d%02d", sign, off/3600, off/60%60)
	}
	return "<" + name + ">"
}

// tzOffset is an offset for a TZ string, in seconds west of UTC.
func tzOffset(s int) string {
	sign := ""
	if s < 0 {
		sign, s = "-", -s
	}
	out := fmt.Sprintf("%s%d", sign, s/3600)
	if s%3600 != 0 {
		out += fmt.Sprintf(":%02d", s/60%60)
		if s%60 != 0 {
			out += fmt.Sprintf(":%02d", s%60)
		}
	}
	return out
}

// tzRule is ",Mm.w.d/time" for a change at wall time t (in UTC's fields):
// the w-th (5: the last) weekday d of month m.
func tzRule(t time.Time) string {
	days := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	w := (t.Day()-1)/7 + 1
	if t.Day()+7 > days {
		w = 5
	}
	return fmt.Sprintf(",M%d.%d.%d/%s", int(t.Month()), w, int(t.Weekday()), tzOffset(t.Hour()*3600+t.Minute()*60+t.Second()))
}
