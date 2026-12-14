package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// parsed is a PDF read back for tests: its objects, its pages' text, and
// its xref checked against the object offsets.
type parsed struct {
	objs  map[int]string // dictionaries, streams decoded
	raw   map[int][]byte // stream data, decoded
	pages []string       // text per page
}

var objRe = regexp.MustCompile(`(?s)(\d+) 0 obj\n(.*?)\nendobj\n`)

func readPDF(t testing.TB, data []byte) *parsed {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("%PDF-1.7\n")) {
		t.Fatalf("not a PDF 1.7 file: %q", data[:min(20, len(data))])
	}
	p := &parsed{objs: map[int]string{}, raw: map[int][]byte{}}
	locs := objRe.FindAllSubmatchIndex(data, -1)
	offsets := map[int]int{}
	for _, m := range locs {
		n, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		offsets[n] = m[0]
		body := data[m[4]:m[5]]
		if i := bytes.Index(body, []byte("\nstream\n")); i >= 0 {
			dict := string(body[:i])
			stream := body[i+8 : bytes.LastIndex(body, []byte("\nendstream"))]
			if strings.Contains(dict, "/FlateDecode") {
				r, err := zlib.NewReader(bytes.NewReader(stream))
				if err != nil {
					t.Fatalf("object %d: %v", n, err)
				}
				dec, err := io.ReadAll(r)
				if err != nil {
					t.Fatalf("object %d: %v", n, err)
				}
				stream = dec
			}
			p.objs[n] = dict
			p.raw[n] = stream
			continue
		}
		p.objs[n] = string(body)
	}
	// The xref must point at each object.
	x := bytes.LastIndex(data, []byte("startxref\n"))
	xref, _ := strconv.Atoi(strings.Fields(string(data[x+10:]))[0])
	if !bytes.HasPrefix(data[xref:], []byte("xref\n")) {
		t.Fatalf("startxref doesn't point at the xref table")
	}
	lines := strings.Split(string(data[xref:]), "\n")
	for i := 1; i <= len(offsets); i++ {
		entry := lines[2+i]
		off, _ := strconv.Atoi(entry[:10])
		if off != offsets[i] {
			t.Fatalf("xref entry %d is %d, object is at %d", i, off, offsets[i])
		}
	}

	// Text: each font's ToUnicode map, then the pages' content streams.
	ref := func(dict, key string) int {
		m := regexp.MustCompile(`/` + key + ` (\d+) 0 R`).FindStringSubmatch(dict)
		if m == nil {
			return 0
		}
		n, _ := strconv.Atoi(m[1])
		return n
	}
	cmaps := map[string]map[string]string{}
	var resources string
	for _, d := range p.objs {
		if strings.HasPrefix(d, "<< /ProcSet") {
			resources = d
		}
	}
	for _, m := range regexp.MustCompile(`/(F\d+) (\d+) 0 R`).FindAllStringSubmatch(resources, -1) {
		n, _ := strconv.Atoi(m[2])
		cm := map[string]string{}
		for _, e := range regexp.MustCompile(`<([0-9A-F]{4})> <([0-9A-F]+)>`).FindAllStringSubmatch(string(p.raw[ref(p.objs[n], "ToUnicode")]), -1) {
			b, _ := hex.DecodeString(e[2])
			var u []uint16
			for i := 0; i+1 < len(b); i += 2 {
				u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
			}
			cm[e[1]] = string(utf16.Decode(u))
		}
		cmaps[m[1]] = cm
	}
	kids := regexp.MustCompile(`/Kids \[([^\]]*)\]`).FindStringSubmatch(p.pagesDict())
	if kids == nil {
		t.Fatal("no page tree")
	}
	textRe := regexp.MustCompile(`/(F\d+) [\d.]+ Tf 1 0 0 1 ([-\d.]+) ([-\d.]+) Tm <([0-9A-F]*)> Tj`)
	for _, k := range regexp.MustCompile(`(\d+) 0 R`).FindAllStringSubmatch(kids[1], -1) {
		n, _ := strconv.Atoi(k[1])
		content := string(p.raw[ref(p.objs[n], "Contents")])
		var b strings.Builder
		lastY := ""
		for _, m := range textRe.FindAllStringSubmatch(content, -1) {
			if lastY != "" && m[3] != lastY {
				b.WriteByte('\n')
			}
			lastY = m[3]
			for i := 0; i+4 <= len(m[4]); i += 4 {
				b.WriteString(cmaps[m[1]][m[4][i:i+4]])
			}
		}
		p.pages = append(p.pages, b.String())
	}
	return p
}

func (p *parsed) pagesDict() string {
	for _, d := range p.objs {
		if strings.HasPrefix(d, "<< /Type /Pages") {
			return d
		}
	}
	return ""
}

func (p *parsed) text() string { return strings.Join(p.pages, "\n") }

// words returns the page's text with runs of white space as one space.
func words(s string) string { return strings.Join(strings.Fields(s), " ") }
