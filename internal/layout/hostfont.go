package layout

import (
	"fmt"
	"slices"
	"strings"
)

// Host fonts are faces whose files layout doesn't have: the platform's
// own fonts, such as the system font on iOS (SF Pro), which a native host
// measures with its text engine (CoreText) so that layout and drawing
// agree. They cover every character; the host falls back as it draws.

// HostFace describes a host font: its family, weight and style, and its
// vertical metrics in ems.
type HostFace struct {
	Family                       string
	Weight                       int
	Italic                       bool
	Ascent, Descent, LineGap     float64
	CapHeight                    float64
	UnderlinePos, UnderlineThick float64
}

// HostMeasure returns the width of text in a host face, in CSS pixels, at
// a font size in CSS pixels. key is the face's Key.
type HostMeasure func(key string, size float64, text string) float64

// Key names a face for a host: family/weight/style, as "system-ui/600/italic".
func (f *Face) Key() string {
	if f.key != "" {
		return f.key
	}
	return faceKey(f)
}

// faceKey makes a face's Key, which its constructors keep: every frame of
// a live layout names its font.
func faceKey(f *Face) string {
	style := "normal"
	if f.Italic {
		style = "italic"
	}
	return fmt.Sprintf("%s/%d/%s", f.Family, f.Weight, style)
}

// Host reports whether the face is a host font.
func (f *Face) Host() bool { return f.host }

// AddHost adds host faces under each of their family's names (one face
// per weight and style); names are compared without regard to case, and
// aliases lists more names for every family, such as -apple-system for
// system-ui. measure measures their text.
func (fs *FontSet) AddHost(faces []HostFace, aliases map[string][]string, measure HostMeasure) {
	fs.measureHost = measure
	if fs.hostWidths == nil {
		fs.hostWidths = map[hostText]float64{}
	}
	for _, h := range faces {
		w := h.Weight
		if w == 0 {
			w = 400
		}
		f := &Face{Family: h.Family, Weight: w, Italic: h.Italic, host: true,
			Ascent: h.Ascent, Descent: h.Descent, lineGap: h.LineGap, CapHeight: h.CapHeight,
			underlinePosition: h.UnderlinePos, underlineThickness: h.UnderlineThick}
		f.key = faceKey(f)
		if f.CapHeight <= 0 {
			f.CapHeight = f.Ascent * 0.7
		}
		if f.underlineThickness <= 0 {
			f.underlinePosition, f.underlineThickness = 0.1, 0.05
		}
		names := append([]string{h.Family}, aliases[h.Family]...)
		for _, n := range names {
			key := strings.ToLower(n)
			fs.families[key] = append(fs.families[key], f)
		}
	}
}

type hostText struct {
	f    *Face
	size float64
	text string
}

// width returns the width of text in f at size, both in points.
func (fs *FontSet) width(f *Face, size float64, text string) float64 {
	if !f.host {
		return fs.measure(f, text) * size
	}
	k := hostText{f, size, text}
	if w, ok := fs.hostWidths[k]; ok {
		return w
	}
	if len(fs.hostWidths) > 1<<16 {
		clear(fs.hostWidths)
	}
	w := fs.measureHost(f.Key(), size/pxToPt, text) * pxToPt
	fs.hostWidths[k] = w
	return w
}

// Files returns the faces that have font files: the built-in Go fonts
// and those added, for a host to register so that it draws what layout
// measured.
func (fs *FontSet) Files() []*Face {
	var out []*Face
	seen := map[*Face]bool{}
	for _, faces := range fs.families {
		for _, f := range faces {
			if !f.host && !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	slices.SortFunc(out, func(a, b *Face) int { return strings.Compare(a.Key(), b.Key()) })
	return out
}
