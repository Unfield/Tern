package dev

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// SourceMap maps positions in a bundle to its sources (source map v3).
type SourceMap struct {
	sources []string
	lines   [][]segment // by generated line
}

type segment struct {
	col, src, line, srcCol int // 0-based; src -1: no source
}

// ParseSourceMap reads a source map (version 3, without sections).
func ParseSourceMap(b []byte) (*SourceMap, error) {
	var raw struct {
		Version    int      `json:"version"`
		Sources    []string `json:"sources"`
		SourceRoot string   `json:"sourceRoot"`
		Mappings   string   `json:"mappings"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	if raw.Version != 3 {
		return nil, errors.New("dev: not a version 3 source map")
	}
	m := &SourceMap{}
	for _, s := range raw.Sources {
		m.sources = append(m.sources, cleanSource(raw.SourceRoot+s))
	}
	var src, line, srcCol int
	for _, l := range strings.Split(raw.Mappings, ";") {
		var segs []segment
		col := 0
		for _, s := range strings.Split(l, ",") {
			if s == "" {
				continue
			}
			v, ok := vlq(s)
			if !ok || len(v) == 0 {
				return nil, errors.New("dev: bad mappings in the source map")
			}
			col += v[0]
			seg := segment{col: col, src: -1}
			if len(v) >= 4 {
				src += v[1]
				line += v[2]
				srcCol += v[3]
				seg.src, seg.line, seg.srcCol = src, line, srcCol
			}
			segs = append(segs, seg)
		}
		m.lines = append(m.lines, segs)
	}
	return m, nil
}

// cleanSource shortens a source's path to the app's: Vite writes them
// relative to the bundle, as ../../src/App.svelte.
func cleanSource(s string) string {
	for strings.HasPrefix(s, "../") {
		s = s[3:]
	}
	if i := strings.LastIndex(s, "node_modules/"); i >= 0 {
		s = s[i:]
	}
	return s
}

// Lookup returns the source position of line and col (both from 1) in
// the bundle, also from 1.
func (m *SourceMap) Lookup(line, col int) (file string, srcLine, srcCol int, ok bool) {
	if m == nil || line < 1 || line > len(m.lines) {
		return "", 0, 0, false
	}
	segs := m.lines[line-1]
	i := sort.Search(len(segs), func(i int) bool { return segs[i].col > col-1 }) - 1
	if i < 0 || segs[i].src < 0 || segs[i].src >= len(m.sources) {
		return "", 0, 0, false
	}
	s := segs[i]
	return m.sources[s.src], s.line + 1, s.srcCol + 1, true
}

const b64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// vlq decodes a segment's base64 VLQ numbers.
func vlq(s string) ([]int, bool) {
	var out []int
	shift, val := 0, 0
	for i := 0; i < len(s); i++ {
		d := strings.IndexByte(b64, s[i])
		if d < 0 {
			return nil, false
		}
		val += (d & 31) << shift
		if d&32 != 0 {
			shift += 5
			continue
		}
		n := val >> 1
		if val&1 != 0 {
			n = -n
		}
		out = append(out, n)
		shift, val = 0, 0
	}
	return out, shift == 0
}
