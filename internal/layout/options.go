// Package layout lays out HTML and CSS: the cascade, the box tree, block
// and inline flow, flexbox and tables, with fonts measured in Go. It knows
// nothing of its output: package pdf paginates its items and writes them
// as PDF, and package mobile (Tern Native, experimental) turns them into
// native views. Lengths are in points (1/72 inch, CSS's 0.75 px) unless a
// name says otherwise.
//
// It is internal: its API changes with its two users.
package layout

// Units, in points.
const (
	Point      = 1.0
	Inch       = 72.0
	Millimeter = 72 / 25.4
)

// Size is a page size in points.
type Size struct {
	Width, Height float64
}

// Page sizes.
var (
	A3     = Size{297 * Millimeter, 420 * Millimeter}
	A4     = Size{210 * Millimeter, 297 * Millimeter}
	A5     = Size{148 * Millimeter, 210 * Millimeter}
	Letter = Size{8.5 * Inch, 11 * Inch}
	Legal  = Size{8.5 * Inch, 14 * Inch}
)

// Landscape returns the size turned on its side.
func (s Size) Landscape() Size {
	if s.Width < s.Height {
		return Size{s.Height, s.Width}
	}
	return s
}

// Margins are the space around a page's content, in points.
type Margins struct {
	Top, Right, Bottom, Left float64
}

// Options are what layout needs from pdf.Options.
type Options struct {
	PageSize Size
	Margins  *Margins
	Fonts    []Font
	Images   func(src string) ([]byte, error)
}
