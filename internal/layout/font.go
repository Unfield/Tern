package layout

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Font is a TrueType font for documents to use by its family name in
// font-family.
type Font struct {
	// Family is the name CSS uses, such as "Inter". Names match without
	// regard to case.
	Family string
	// Weight is the CSS weight: 400 is regular, 700 bold. Zero means 400.
	Weight int
	// Italic marks an italic or oblique face.
	Italic bool
	// Data is the font file: TrueType outlines (.ttf, or .otf with glyf
	// tables). Fonts with CFF outlines are not supported.
	Data []byte
}

// The families of the built-in Go fonts. DefaultFamily is used for text
// whose font-family names no registered family.
const (
	DefaultFamily = "Go"
	MonoFamily    = "Go Mono"
)

// Face is a parsed font. Faces are shared between renders, so the caches
// are guarded by mu; what a render uses is tracked by the render.
type Face struct {
	Family string
	Weight int
	Italic bool
	Mono   bool

	Data   []byte
	f      *sfnt.Font
	Tables map[string][]byte
	Upem   float64

	// In ems.
	Ascent, Descent, lineGap, CapHeight float64
	ItalicAngle                         float64
	underlinePosition                   float64 // below the baseline
	underlineThickness                  float64
	Bbox                                [4]float64 // in 1000ths of an em
	NumGlyphs                           int

	// host marks a host font (hostfont.go): no file, measured by the host.
	host bool
	key  string // Key

	mu   sync.Mutex
	buf  sfnt.Buffer
	gids map[rune]uint16
	advs map[uint16]float64 // in ems
}

func parseFace(family string, weight int, italic bool, data []byte) (*Face, error) {
	f, err := sfnt.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("pdf: font %q: %w", family, err)
	}
	tables, err := readTables(data)
	if err != nil {
		return nil, fmt.Errorf("pdf: font %q: %w", family, err)
	}
	for _, t := range []string{"head", "hhea", "hmtx", "maxp", "loca", "glyf"} {
		if len(tables[t]) == 0 {
			if t == "glyf" || t == "loca" {
				return nil, fmt.Errorf("pdf: font %q has no TrueType outlines (glyf table); CFF fonts are not supported", family)
			}
			return nil, fmt.Errorf("pdf: font %q has no %s table", family, t)
		}
	}
	if len(tables["head"]) < 54 || len(tables["hhea"]) < 36 || len(tables["maxp"]) < 6 {
		return nil, fmt.Errorf("pdf: font %q has truncated tables", family)
	}
	if weight == 0 {
		weight = 400
	}
	fc := &Face{Family: family, Weight: weight, Italic: italic, Data: data, f: f, Tables: tables,
		Upem: float64(f.UnitsPerEm()), gids: map[rune]uint16{}, advs: map[uint16]float64{}, NumGlyphs: f.NumGlyphs()}
	if fc.Upem <= 0 {
		return nil, fmt.Errorf("pdf: font %q has no units per em", family)
	}
	fc.key = faceKey(fc)
	ppem := fixed.Int26_6(f.UnitsPerEm()) << 6
	m, err := f.Metrics(&fc.buf, ppem, font.HintingNone)
	if err != nil {
		return nil, fmt.Errorf("pdf: font %q: %w", family, err)
	}
	em := func(v fixed.Int26_6) float64 { return float64(v) / 64 / fc.Upem }
	fc.Ascent, fc.Descent = em(m.Ascent), em(m.Descent)
	fc.lineGap = em(m.Height) - fc.Ascent - fc.Descent
	if fc.lineGap < 0 {
		fc.lineGap = 0
	}
	fc.CapHeight = em(m.CapHeight)
	if fc.CapHeight <= 0 {
		fc.CapHeight = fc.Ascent * 0.7
	}
	fc.underlinePosition, fc.underlineThickness = 0.1, 0.05
	if p := f.PostTable(); p != nil {
		fc.ItalicAngle = p.ItalicAngle
		fc.Mono = p.IsFixedPitch
		if p.UnderlineThickness > 0 {
			fc.underlinePosition = -float64(p.UnderlinePosition) / fc.Upem
			fc.underlineThickness = float64(p.UnderlineThickness) / fc.Upem
		}
	}
	head := tables["head"]
	for i := range 4 {
		fc.Bbox[i] = float64(int16(binary.BigEndian.Uint16(head[36+2*i:]))) * 1000 / fc.Upem
	}
	return fc, nil
}

// readTables returns a TrueType file's tables by tag.
func readTables(data []byte) (map[string][]byte, error) {
	if len(data) < 12 {
		return nil, errors.New("not a font file")
	}
	n := int(binary.BigEndian.Uint16(data[4:]))
	if len(data) < 12+16*n {
		return nil, errors.New("truncated table directory")
	}
	out := make(map[string][]byte, n)
	for i := range n {
		rec := data[12+16*i:]
		tag := string(rec[:4])
		off, size := int(binary.BigEndian.Uint32(rec[8:])), int(binary.BigEndian.Uint32(rec[12:]))
		if off < 0 || size < 0 || off > len(data) || size > len(data)-off {
			return nil, fmt.Errorf("table %q is out of bounds", tag)
		}
		out[tag] = data[off : off+size]
	}
	return out, nil
}

// Glyph returns the Glyph for r, or 0 when the font has none.
func (f *Face) Glyph(r rune) uint16 {
	if f.host {
		return 1
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if g, ok := f.gids[r]; ok {
		return g
	}
	x, err := f.f.GlyphIndex(&f.buf, r)
	g := uint16(x)
	if err != nil {
		g = 0
	}
	f.gids[r] = g
	return g
}

// Advance returns a glyph's Advance width in ems.
func (f *Face) Advance(g uint16) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a, ok := f.advs[g]; ok {
		return a
	}
	adv, err := f.f.GlyphAdvance(&f.buf, sfnt.GlyphIndex(g), fixed.Int26_6(f.f.UnitsPerEm())<<6, font.HintingNone)
	a := 0.0
	if err == nil {
		a = float64(adv) / 64 / f.Upem
	}
	f.advs[g] = a
	return a
}

// FontSet is the faces a render may use.
type FontSet struct {
	families map[string][]*Face // by lower-case family
	// Host fonts (hostfont.go).
	measureHost HostMeasure
	hostWidths  map[hostText]float64
}

var (
	builtinOnce  sync.Once
	builtinFaces []*Face
	builtinErr   error
)

func builtins() ([]*Face, error) {
	builtinOnce.Do(func() {
		for _, b := range []struct {
			family string
			weight int
			italic bool
			data   []byte
		}{
			{DefaultFamily, 400, false, goregular.TTF},
			{DefaultFamily, 700, false, gobold.TTF},
			{DefaultFamily, 400, true, goitalic.TTF},
			{DefaultFamily, 700, true, gobolditalic.TTF},
			{DefaultFamily, 500, false, gomedium.TTF},
			{DefaultFamily, 500, true, gomediumitalic.TTF},
			{MonoFamily, 400, false, gomono.TTF},
			{MonoFamily, 700, false, gomonobold.TTF},
			{MonoFamily, 400, true, gomonoitalic.TTF},
			{MonoFamily, 700, true, gomonobolditalic.TTF},
		} {
			f, err := parseFace(b.family, b.weight, b.italic, b.data)
			if err != nil {
				builtinErr = err
				return
			}
			builtinFaces = append(builtinFaces, f)
		}
	})
	return builtinFaces, builtinErr
}

// NewFontSet returns the built-in Go fonts plus fonts.
func NewFontSet(fonts []Font) (*FontSet, error) {
	faces, err := builtins()
	if err != nil {
		return nil, err
	}
	fs := &FontSet{families: map[string][]*Face{}}
	for _, f := range faces {
		key := strings.ToLower(f.Family)
		fs.families[key] = append(fs.families[key], f)
	}
	for _, f := range fonts {
		if strings.TrimSpace(f.Family) == "" {
			return nil, errors.New("pdf: a font has no family name")
		}
		fc, err := parseFace(f.Family, f.Weight, f.Italic, f.Data)
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(strings.TrimSpace(f.Family))
		fs.families[key] = append(fs.families[key], fc)
	}
	return fs, nil
}

// genericMono lists font-family names that mean a monospaced font.
var genericMono = map[string]bool{
	"monospace": true, "ui-monospace": true, "menlo": true, "monaco": true, "consolas": true,
	"courier": true, "courier new": true, "sfmono-regular": true, "sf mono": true,
	"liberation mono": true, "dejavu sans mono": true, "jetbrains mono": true, "fira code": true, "fira mono": true,
}

// Pick returns the face for a font-family list, weight and style.
func (fs *FontSet) Pick(families []string, weight int, italic bool) *Face {
	for _, name := range families {
		key := strings.ToLower(name)
		if faces, ok := fs.families[key]; ok {
			return bestFace(faces, weight, italic)
		}
		if genericMono[key] {
			return bestFace(fs.families[strings.ToLower(MonoFamily)], weight, italic)
		}
	}
	return bestFace(fs.families[strings.ToLower(DefaultFamily)], weight, italic)
}

// bestFace picks a face by style, then by weight as CSS does: for bold
// requests the nearest heavier face, for light ones the nearest lighter.
func bestFace(faces []*Face, weight int, italic bool) *Face {
	var best *Face
	score := func(f *Face) int {
		s := 0
		if f.Italic != italic {
			s += 10000
		}
		d := f.Weight - weight
		switch {
		case d == 0:
		case weight >= 500 && d > 0, weight < 500 && d < 0:
			s += abs(d)
		default:
			s += 1000 + abs(d)
		}
		return s
	}
	for _, f := range faces {
		if best == nil || score(f) < score(best) {
			best = f
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// fallback returns a face that has r: f itself, or another face of the
// set, preferring the same weight and style. It returns f when no face
// has the glyph.
func (fs *FontSet) fallback(f *Face, r rune) (*Face, uint16) {
	if g := f.Glyph(r); g != 0 {
		return f, g
	}
	if r < 0x20 {
		return f, 0
	}
	var cands []*Face
	for _, faces := range fs.families {
		if b := bestFace(faces, f.Weight, f.Italic); b != f && b.Glyph(r) != 0 {
			cands = append(cands, b)
		}
	}
	if len(cands) == 0 {
		return f, 0
	}
	// Deterministic: the built-in family first, then by name.
	best := cands[0]
	for _, c := range cands[1:] {
		if c.Family == DefaultFamily || (best.Family != DefaultFamily && c.Family < best.Family) {
			best = c
		}
	}
	return best, best.Glyph(r)
}

// Shaped is a run of glyphs in one face.
type Shaped struct {
	Face  *Face
	Gids  []uint16
	Runes [][]rune // the text each glyph stands for
	Width float64  // in ems
}

// Shape maps text to glyph runs, switching faces where f lacks a glyph.
func (fs *FontSet) Shape(f *Face, text string) []Shaped {
	var out []Shaped
	for _, r := range text {
		fc, g := fs.fallback(f, r)
		if len(out) == 0 || out[len(out)-1].Face != fc {
			out = append(out, Shaped{Face: fc})
		}
		s := &out[len(out)-1]
		s.Gids = append(s.Gids, g)
		s.Runes = append(s.Runes, []rune{r})
		s.Width += fs.advance(fc, g, r)
	}
	return out
}

// measure returns the width of text in ems.
func (fs *FontSet) measure(f *Face, text string) float64 {
	w := 0.0
	for _, r := range text {
		fc, g := fs.fallback(f, r)
		w += fs.advance(fc, g, r)
	}
	return w
}

// advance returns the advance of r, glyph g of fc, in ems. A host face
// (the system font), which fallback picks for a character the Go fonts
// lack, such as ⌘, is measured by the host.
func (fs *FontSet) advance(fc *Face, g uint16, r rune) float64 {
	if !fc.host {
		return fc.Advance(g)
	}
	if fs.measureHost == nil {
		return 0.5
	}
	return fs.measureHost(fc.Key(), 100, string(r)) / 100
}
