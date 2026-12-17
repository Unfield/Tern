package mobile

import (
	"testing"
	"time"
)

func TestSetTimeZone(t *testing.T) {
	old := time.Local
	defer func() { time.Local = old }()
	SetTimeZone("No/Such_Zone", 5400)
	if _, off := time.Now().Zone(); off != 5400 {
		t.Fatalf("offset %d", off)
	}
	SetTimeZone("UTC", 3600)
	if _, off := time.Now().Zone(); off != 0 {
		t.Fatalf("UTC has offset %d", off)
	}
}
