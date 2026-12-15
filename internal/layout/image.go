package layout

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	stdimage "image"
	"image/color"
	_ "image/gif"  // GIF images
	_ "image/jpeg" // JPEG images
	_ "image/png"  // PNG images
	"net/url"
	"strings"

	_ "golang.org/x/image/webp" // WebP images
)

// Bitmap is a decoded image, ready to embed.
type Bitmap struct {
	W, H int // pixels
	// Dct holds a JPEG file, embedded as it is.
	Dct        []byte
	ColorSpace string // DeviceRGB, DeviceGray or DeviceCMYK
	Samples    []byte // 8 bits per component, when not dct
	Alpha      []byte // 8-bit alpha, or nil when opaque
	Invert     bool   // Adobe CMYK JPEGs store inverted values
}

// maxImagePixels bounds the size of an image, so a small file can't
// demand gigabytes of memory.
const maxImagePixels = 50_000_000

func (d *Document) image(src string) (*Bitmap, error) {
	if img, ok := d.images[src]; ok {
		return img, nil
	}
	data, err := d.loadImage(src)
	if err != nil {
		return nil, err
	}
	img, err := decodeImage(data)
	if err != nil {
		return nil, fmt.Errorf("pdf: image %s: %w", shortSrc(src), err)
	}
	d.images[src] = img
	return img, nil
}

func (d *Document) loadImage(src string) ([]byte, error) {
	if src == "" {
		return nil, errors.New("pdf: an <img> has no src")
	}
	if rest, ok := strings.CutPrefix(src, "data:"); ok {
		meta, payload, ok := strings.Cut(rest, ",")
		if !ok {
			return nil, fmt.Errorf("pdf: image %s: malformed data URL", shortSrc(src))
		}
		if strings.HasSuffix(strings.ToLower(meta), ";base64") {
			b, err := base64.StdEncoding.DecodeString(strings.Map(dropSpace, payload))
			if err != nil {
				if b, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(strings.Map(dropSpace, payload), "=")); err != nil {
					return nil, fmt.Errorf("pdf: image %s: %w", shortSrc(src), err)
				}
			}
			return b, nil
		}
		s, err := url.PathUnescape(payload)
		if err != nil {
			return nil, fmt.Errorf("pdf: image %s: %w", shortSrc(src), err)
		}
		return []byte(s), nil
	}
	if d.Opts.Images == nil {
		return nil, fmt.Errorf("pdf: image %s: set Options.Images to load images that aren't data: URLs", shortSrc(src))
	}
	b, err := d.Opts.Images(src)
	if err != nil {
		return nil, fmt.Errorf("pdf: image %s: %w", shortSrc(src), err)
	}
	return b, nil
}

func dropSpace(r rune) rune {
	if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
		return -1
	}
	return r
}

func shortSrc(src string) string {
	if len(src) > 64 {
		return src[:61] + "..."
	}
	return src
}

func decodeImage(data []byte) (*Bitmap, error) {
	cfg, format, err := stdimage.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxImagePixels {
		return nil, fmt.Errorf("unsupported size %dx%d", cfg.Width, cfg.Height)
	}
	if format == "jpeg" {
		img := &Bitmap{W: cfg.Width, H: cfg.Height, Dct: data}
		switch cfg.ColorModel {
		case color.GrayModel:
			img.ColorSpace = "DeviceGray"
		case color.CMYKModel:
			img.ColorSpace, img.Invert = "DeviceCMYK", true
		default:
			img.ColorSpace = "DeviceRGB"
		}
		return img, nil
	}
	m, _, err := stdimage.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := m.Bounds()
	img := &Bitmap{W: b.Dx(), H: b.Dy()}
	gray := true
	opaque := true
	switch m.(type) {
	case *stdimage.Gray, *stdimage.Gray16:
	default:
		gray = false
	}
	n := img.W * img.H
	comps := 3
	if gray {
		comps = 1
		img.ColorSpace = "DeviceGray"
	} else {
		img.ColorSpace = "DeviceRGB"
	}
	img.Samples = make([]byte, 0, n*comps)
	alpha := make([]byte, 0, n)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			if gray {
				img.Samples = append(img.Samples, c.R)
			} else {
				img.Samples = append(img.Samples, c.R, c.G, c.B)
			}
			alpha = append(alpha, c.A)
			if c.A != 0xff {
				opaque = false
			}
		}
	}
	if !opaque {
		img.Alpha = alpha
	}
	return img, nil
}
