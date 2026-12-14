package pdf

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

// face is a parsed font. Faces are shared between renders, so the caches
// are guarded by mu; what a render uses is tracked by the render.
type face struct {
	family string
	weight int
	italic bool
	mono   bool

	data   []byte
	f      *sfnt.Font
	tables map[string][]byte
	upem   float64

	// In ems.
	ascent, descent, lineGap, capHeight float64
	italicAngle                         float64
	underlinePosition                   float64 // below the baseline
	underlineThickness                  float64
	bbox                                [4]float64 // in 1000ths of an em
	numGlyphs                           int

	mu   sync.Mutex
	buf  sfnt.Buffer
	gids map[rune]uint16
	advs map[uint16]float64 // in ems
}

func parseFace(family string, weight int, italic bool, data []byte) (*face, error) {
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
	fc := &face{family: family, weight: weight, italic: italic, data: data, f: f, tables: tables,
		upem: float64(f.UnitsPerEm()), gids: map[rune]uint16{}, advs: map[uint16]float64{}, numGlyphs: f.NumGlyphs()}
	if fc.upem <= 0 {
		return nil, fmt.Errorf("pdf: font %q has no units per em", family)
	}
	ppem := fixed.Int26_6(f.UnitsPerEm()) << 6
	m, err := f.Metrics(&fc.buf, ppem, font.HintingNone)
	if err != nil {
		return nil, fmt.Errorf("pdf: font %q: %w", family, err)
	}
	em := func(v fixed.Int26_6) float64 { return float64(v) / 64 / fc.upem }
	fc.ascent, fc.descent = em(m.Ascent), em(m.Descent)
	fc.lineGap = em(m.Height) - fc.ascent - fc.descent
	if fc.lineGap < 0 {
		fc.lineGap = 0
	}
	fc.capHeight = em(m.CapHeight)
	if fc.capHeight <= 0 {
		fc.capHeight = fc.ascent * 0.7
	}
	fc.underlinePosition, fc.underlineThickness = 0.1, 0.05
	if p := f.PostTable(); p != nil {
		fc.italicAngle = p.ItalicAngle
		fc.mono = p.IsFixedPitch
		if p.UnderlineThickness > 0 {
			fc.underlinePosition = -float64(p.UnderlinePosition) / fc.upem
			fc.underlineThickness = float64(p.UnderlineThickness) / fc.upem
		}
	}
	head := tables["head"]
	for i := range 4 {
		fc.bbox[i] = float64(int16(binary.BigEndian.Uint16(head[36+2*i:]))) * 1000 / fc.upem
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

// glyph returns the glyph for r, or 0 when the font has none.
func (f *face) glyph(r rune) uint16 {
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

// advance returns a glyph's advance width in ems.
func (f *face) advance(g uint16) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a, ok := f.advs[g]; ok {
		return a
	}
	adv, err := f.f.GlyphAdvance(&f.buf, sfnt.GlyphIndex(g), fixed.Int26_6(f.f.UnitsPerEm())<<6, font.HintingNone)
	a := 0.0
	if err == nil {
		a = float64(adv) / 64 / f.upem
	}
	f.advs[g] = a
	return a
}

// fontSet is the faces a render may use.
type fontSet struct {
	families map[string][]*face // by lower-case family
}

var (
	builtinOnce  sync.Once
	builtinFaces []*face
	builtinErr   error
)

func builtins() ([]*face, error) {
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

func newFontSet(fonts []Font) (*fontSet, error) {
	faces, err := builtins()
	if err != nil {
		return nil, err
	}
	fs := &fontSet{families: map[string][]*face{}}
	for _, f := range faces {
		key := strings.ToLower(f.family)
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

// pick returns the face for a font-family list, weight and style.
func (fs *fontSet) pick(families []string, weight int, italic bool) *face {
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
func bestFace(faces []*face, weight int, italic bool) *face {
	var best *face
	score := func(f *face) int {
		s := 0
		if f.italic != italic {
			s += 10000
		}
		d := f.weight - weight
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
func (fs *fontSet) fallback(f *face, r rune) (*face, uint16) {
	if g := f.glyph(r); g != 0 {
		return f, g
	}
	if r < 0x20 {
		return f, 0
	}
	var cands []*face
	for _, faces := range fs.families {
		if b := bestFace(faces, f.weight, f.italic); b != f && b.glyph(r) != 0 {
			cands = append(cands, b)
		}
	}
	if len(cands) == 0 {
		return f, 0
	}
	// Deterministic: the built-in family first, then by name.
	best := cands[0]
	for _, c := range cands[1:] {
		if c.family == DefaultFamily || (best.family != DefaultFamily && c.family < best.family) {
			best = c
		}
	}
	return best, best.glyph(r)
}

// shaped is a run of glyphs in one face.
type shaped struct {
	face  *face
	gids  []uint16
	runes [][]rune // the text each glyph stands for
	width float64  // in ems
}

// shape maps text to glyph runs, switching faces where f lacks a glyph.
func (fs *fontSet) shape(f *face, text string) []shaped {
	var out []shaped
	for _, r := range text {
		fc, g := fs.fallback(f, r)
		if len(out) == 0 || out[len(out)-1].face != fc {
			out = append(out, shaped{face: fc})
		}
		s := &out[len(out)-1]
		s.gids = append(s.gids, g)
		s.runes = append(s.runes, []rune{r})
		s.width += fc.advance(g)
	}
	return out
}

// measure returns the width of text in ems.
func (fs *fontSet) measure(f *face, text string) float64 {
	w := 0.0
	for _, r := range text {
		fc, g := fs.fallback(f, r)
		w += fc.advance(g)
	}
	return w
}
