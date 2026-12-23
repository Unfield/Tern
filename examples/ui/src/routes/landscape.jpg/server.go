// Package landscape serves /landscape.jpg: a large landscape photo, made
// here rather than kept in the repository, for the chat's big photo
// (/chat/big). Its fine grain keeps it about 2 MB, as a phone's photo is.
package landscape

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"sync"

	"github.com/Unfield/Tern/kit"
)

// The photo's size in pixels: 4:3, as a phone's camera takes them.
const (
	Width  = 4032
	Height = 3024
)

var photo = sync.OnceValue(func() []byte {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	seed := uint32(7)
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			seed = seed*1103515245 + 12345
			grain := int(seed>>24)/6 - 21
			// Dark rocks with moss under a pale sky, as in a landscape:
			// the time's pill lies over the rocks, near black.
			var r, g, b int
			if sky := y < Height/3+(x*Height/Width)/6; sky {
				r, g, b = 200-y/20, 214-y/24, 230-y/30
			} else {
				cell := uint32(x/40)*2654435761 ^ uint32(y/40)*40503
				cell ^= cell >> 13
				if cell%6 == 0 {
					r, g, b = 150, 104, 34 // moss
				} else {
					v := 14 + int(cell%40)
					r, g, b = v+8, v+2, v-6
				}
			}
			img.Set(x, y, color.RGBA{clamp(r + grain), clamp(g + grain), clamp(b + grain), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 64})
	return buf.Bytes()
})

func clamp(v int) uint8 {
	return uint8(min(max(v, 0), 255))
}

// GET serves the photo as image/jpeg.
func GET(ctx *kit.Ctx) error {
	w := ctx.Writer()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, err := w.Write(photo())
	return err
}
