package landscape

import (
	"bytes"
	"image/jpeg"
	"testing"
)

// TestPhoto checks that the photo is a landscape JPEG of about 2 MB.
func TestPhoto(t *testing.T) {
	b := photo()
	if len(b) < 1<<20 || len(b) > 4<<20 {
		t.Errorf("the photo is %d bytes", len(b))
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width != Width || c.Height != Height {
		t.Fatalf("%+v, %v", c, err)
	}
	t.Logf("%d bytes", len(b))
}
