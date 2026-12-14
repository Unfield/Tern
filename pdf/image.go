package pdf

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

// bitmap is a decoded image, ready to embed.
type bitmap struct {
	w, h int // pixels
	// dct holds a JPEG file, embedded as it is.
	dct        []byte
	colorSpace string // DeviceRGB, DeviceGray or DeviceCMYK
	samples    []byte // 8 bits per component, when not dct
	alpha      []byte // 8-bit alpha, or nil when opaque
	invert     bool   // Adobe CMYK JPEGs store inverted values
}

// maxImagePixels bounds the size of an image, so a small file can't
// demand gigabytes of memory.
const maxImagePixels = 50_000_000

func (d *document) image(src string) (*bitmap, error) {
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

func (d *document) loadImage(src string) ([]byte, error) {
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
	if d.opts.Images == nil {
		return nil, fmt.Errorf("pdf: image %s: set Options.Images to load images that aren't data: URLs", shortSrc(src))
	}
	b, err := d.opts.Images(src)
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

func decodeImage(data []byte) (*bitmap, error) {
	cfg, format, err := stdimage.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxImagePixels {
		return nil, fmt.Errorf("unsupported size %dx%d", cfg.Width, cfg.Height)
	}
	if format == "jpeg" {
		img := &bitmap{w: cfg.Width, h: cfg.Height, dct: data}
		switch cfg.ColorModel {
		case color.GrayModel:
			img.colorSpace = "DeviceGray"
		case color.CMYKModel:
			img.colorSpace, img.invert = "DeviceCMYK", true
		default:
			img.colorSpace = "DeviceRGB"
		}
		return img, nil
	}
	m, _, err := stdimage.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := m.Bounds()
	img := &bitmap{w: b.Dx(), h: b.Dy()}
	gray := true
	opaque := true
	switch m.(type) {
	case *stdimage.Gray, *stdimage.Gray16:
	default:
		gray = false
	}
	n := img.w * img.h
	comps := 3
	if gray {
		comps = 1
		img.colorSpace = "DeviceGray"
	} else {
		img.colorSpace = "DeviceRGB"
	}
	img.samples = make([]byte, 0, n*comps)
	alpha := make([]byte, 0, n)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			if gray {
				img.samples = append(img.samples, c.R)
			} else {
				img.samples = append(img.samples, c.R, c.G, c.B)
			}
			alpha = append(alpha, c.A)
			if c.A != 0xff {
				opaque = false
			}
		}
	}
	if !opaque {
		img.alpha = alpha
	}
	return img, nil
}
