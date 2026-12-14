package pdf

import (
	"encoding/binary"
	"slices"

	"github.com/Unfield/Tern/internal/layout"
)

// subset returns a TrueType file with only the outlines of the glyphs
// used (and the glyphs they are composed of). Glyph IDs are kept, so the
// PDF can use them as CIDs; unused glyphs are empty, and the glyphs after
// the last used one are dropped.
func subset(f *layout.Face, used map[uint16]bool) []byte {
	head, loca, glyf := f.Tables["head"], f.Tables["loca"], f.Tables["glyf"]
	long := binary.BigEndian.Uint16(head[50:]) != 0
	n := f.NumGlyphs
	offset := func(g int) (int, int) {
		var a, b int
		if long {
			if 4*g+8 > len(loca) {
				return 0, 0
			}
			a, b = int(binary.BigEndian.Uint32(loca[4*g:])), int(binary.BigEndian.Uint32(loca[4*g+4:]))
		} else {
			if 2*g+4 > len(loca) {
				return 0, 0
			}
			a, b = 2*int(binary.BigEndian.Uint16(loca[2*g:])), 2*int(binary.BigEndian.Uint16(loca[2*g+2:]))
		}
		if a < 0 || b < a || b > len(glyf) {
			return 0, 0
		}
		return a, b
	}

	// The glyphs to keep: those used, .notdef, and composite parts.
	keep := map[int]bool{0: true}
	var queue []int
	for g := range used {
		if int(g) < n && !keep[int(g)] {
			keep[int(g)] = true
			queue = append(queue, int(g))
		}
	}
	for len(queue) > 0 {
		g := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		a, b := offset(g)
		for _, c := range components(glyf[a:b]) {
			if c < n && !keep[c] {
				keep[c] = true
				queue = append(queue, c)
			}
		}
	}
	last := 0
	for g := range keep {
		last = max(last, g)
	}
	count := last + 1

	var newGlyf []byte
	newLoca := make([]byte, 4*(count+1))
	for g := range count {
		binary.BigEndian.PutUint32(newLoca[4*g:], uint32(len(newGlyf)))
		if keep[g] {
			a, b := offset(g)
			newGlyf = append(newGlyf, glyf[a:b]...)
			for len(newGlyf)%4 != 0 {
				newGlyf = append(newGlyf, 0)
			}
		}
	}
	binary.BigEndian.PutUint32(newLoca[4*count:], uint32(len(newGlyf)))

	newHead := slices.Clone(head)
	binary.BigEndian.PutUint32(newHead[8:], 0) // checkSumAdjustment, set below
	binary.BigEndian.PutUint16(newHead[50:], 1)

	maxp := slices.Clone(f.Tables["maxp"])
	binary.BigEndian.PutUint16(maxp[4:], uint16(count))

	hhea := slices.Clone(f.Tables["hhea"])
	hmtx := f.Tables["hmtx"]
	numH := int(binary.BigEndian.Uint16(hhea[34:]))
	numH = min(numH, len(hmtx)/4)
	newNumH := min(numH, count)
	newHmtx := slices.Clone(hmtx[:4*newNumH])
	for g := newNumH; g < count; g++ {
		// Glyphs past the long metrics have only a left side bearing.
		if i := 4*numH + 2*(g-numH); i+2 <= len(hmtx) {
			newHmtx = append(newHmtx, hmtx[i:i+2]...)
		} else {
			newHmtx = append(newHmtx, 0, 0)
		}
	}
	binary.BigEndian.PutUint16(hhea[34:], uint16(newNumH))

	tables := map[string][]byte{"head": newHead, "hhea": hhea, "maxp": maxp, "hmtx": newHmtx, "loca": newLoca, "glyf": newGlyf, "cmap": emptyCmap}
	if post := f.Tables["post"]; len(post) >= 32 {
		// Version 3: the metrics without glyph names.
		p := slices.Clone(post[:32])
		binary.BigEndian.PutUint32(p, 0x00030000)
		tables["post"] = p
	}
	for _, t := range []string{"cvt ", "fpgm", "prep"} {
		if b := f.Tables[t]; len(b) > 0 {
			tables[t] = b
		}
	}
	return writeFont(tables)
}

// emptyCmap maps no characters: the PDF selects glyphs by ID, but a font
// file needs a cmap table to be valid on its own.
var emptyCmap = []byte{
	0, 0, 0, 1, // version, one subtable
	0, 3, 0, 1, 0, 0, 0, 12, // Windows Unicode BMP, at offset 12
	0, 4, 0, 24, 0, 0, // format 4, length, language
	0, 2, 0, 2, 0, 0, 0, 0, // one segment
	0xff, 0xff, 0, 0, // end code, padding
	0xff, 0xff, // start code
	0, 1, 0, 0, // delta, range offset
}

// components returns the glyphs a composite glyph is made of.
func components(g []byte) []int {
	if len(g) < 10 || int16(binary.BigEndian.Uint16(g)) >= 0 {
		return nil
	}
	const (
		argsAreWords  = 0x0001
		haveScale     = 0x0008
		moreComps     = 0x0020
		haveXYScale   = 0x0040
		haveTwoByTwo  = 0x0080
		componentSize = 4
	)
	var out []int
	p := 10
	for p+componentSize <= len(g) {
		flags := binary.BigEndian.Uint16(g[p:])
		out = append(out, int(binary.BigEndian.Uint16(g[p+2:])))
		p += 4
		if flags&argsAreWords != 0 {
			p += 4
		} else {
			p += 2
		}
		switch {
		case flags&haveScale != 0:
			p += 2
		case flags&haveXYScale != 0:
			p += 4
		case flags&haveTwoByTwo != 0:
			p += 8
		}
		if flags&moreComps == 0 {
			break
		}
	}
	return out
}

// writeFont assembles a TrueType file from tables.
func writeFont(tables map[string][]byte) []byte {
	tags := make([]string, 0, len(tables))
	for t := range tables {
		tags = append(tags, t)
	}
	slices.Sort(tags)
	n := len(tags)
	entrySelector := 0
	for 1<<(entrySelector+1) <= n {
		entrySelector++
	}
	searchRange := (1 << entrySelector) * 16

	out := make([]byte, 12+16*n)
	binary.BigEndian.PutUint32(out, 0x00010000)
	binary.BigEndian.PutUint16(out[4:], uint16(n))
	binary.BigEndian.PutUint16(out[6:], uint16(searchRange))
	binary.BigEndian.PutUint16(out[8:], uint16(entrySelector))
	binary.BigEndian.PutUint16(out[10:], uint16(n*16-searchRange))
	headAt := 0
	for i, t := range tags {
		data := tables[t]
		rec := out[12+16*i:]
		copy(rec, t)
		binary.BigEndian.PutUint32(rec[4:], checksum(data))
		binary.BigEndian.PutUint32(rec[8:], uint32(len(out)))
		binary.BigEndian.PutUint32(rec[12:], uint32(len(data)))
		if t == "head" {
			headAt = len(out)
		}
		out = append(out, data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	binary.BigEndian.PutUint32(out[headAt+8:], 0xB1B0AFBA-checksum(out))
	return out
}

func checksum(b []byte) uint32 {
	var sum uint32
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		sum += binary.BigEndian.Uint32(w[:])
	}
	return sum
}
