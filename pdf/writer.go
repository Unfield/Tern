package pdf

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Unfield/Tern/internal/layout"
)

// pdfWriter assembles a PDF file from numbered objects.
type pdfWriter struct {
	objs [][]byte // by object number - 1
}

// alloc reserves an object number.
func (w *pdfWriter) alloc() int {
	w.objs = append(w.objs, nil)
	return len(w.objs)
}

func (w *pdfWriter) set(n int, body string) {
	w.objs[n-1] = []byte(body)
}

// stream sets object n to a stream, compressed unless raw.
func (w *pdfWriter) stream(n int, dict string, data []byte, raw bool) {
	if !raw {
		data = deflate(data)
		dict += " /Filter /FlateDecode"
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "<<%s /Length %d >>\nstream\n", dict, len(data))
	b.Write(data)
	b.WriteString("\nendstream")
	w.objs[n-1] = b.Bytes()
}

func deflate(data []byte) []byte {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	_, _ = z.Write(data)
	_ = z.Close()
	return b.Bytes()
}

// bytes returns the file, with the catalog root and info objects.
func (w *pdfWriter) bytes(root, info int) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(w.objs))
	for i, o := range w.objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n", i+1)
		b.Write(o)
		b.WriteString("\nendobj\n")
	}
	id := md5.Sum(b.Bytes())
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f\r\n", len(w.objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n\r\n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R /ID [<%x> <%x>] >>\nstartxref\n%d\n%%%%EOF\n",
		len(w.objs)+1, root, info, id, id, xref)
	return b.Bytes()
}

// fontUse is a face a document uses, with the glyphs it shows.
type fontUse struct {
	name  string
	face  *layout.Face
	runes map[uint16][]rune
}

type resources struct {
	fonts   map[*layout.Face]*fontUse
	order   []*fontUse
	images  map[*layout.Bitmap]string
	imgList []*layout.Bitmap
	alphas  map[float64]string
}

func (r *resources) font(f *layout.Face) *fontUse {
	if u, ok := r.fonts[f]; ok {
		return u
	}
	u := &fontUse{name: "F" + strconv.Itoa(len(r.order)+1), face: f, runes: map[uint16][]rune{}}
	r.fonts[f] = u
	r.order = append(r.order, u)
	return u
}

func (r *resources) image(img *layout.Bitmap) string {
	if n, ok := r.images[img]; ok {
		return n
	}
	n := "Im" + strconv.Itoa(len(r.imgList)+1)
	r.images[img] = n
	r.imgList = append(r.imgList, img)
	return n
}

func (r *resources) alpha(a float64) string {
	a = math.Round(a*1000) / 1000
	if n, ok := r.alphas[a]; ok {
		return n
	}
	n := "GS" + strconv.Itoa(len(r.alphas)+1)
	r.alphas[a] = n
	return n
}

// write produces the PDF file.
func (d *document) write(pages []layout.Page) []byte {
	w := &pdfWriter{}
	catalog, pagesObj, info, resObj := w.alloc(), w.alloc(), w.alloc(), w.alloc()
	res := &resources{fonts: map[*layout.Face]*fontUse{}, images: map[*layout.Bitmap]string{}, alphas: map[float64]string{}}

	pageObjs := make([]int, len(pages))
	for i := range pages {
		pageObjs[i] = w.alloc()
	}
	// Link targets, from ids.
	type dest struct {
		page int
		y    float64
	}
	dests := map[string]dest{}
	for i, p := range pages {
		for _, it := range p.Body {
			if it.Kind == layout.IAnchor {
				if _, ok := dests[it.Href]; !ok {
					dests[it.Href] = dest{i, it.Y}
				}
			}
		}
	}

	H := d.Size.Height
	for i, p := range pages {
		c := &contentWriter{res: res, fonts: d.Fonts, h: H}
		if d.PageBG.Visible() {
			c.fillRect(0, 0, d.Size.Width, H, d.PageBG)
		}
		for _, it := range p.Running {
			c.item(it)
		}
		c.printf("q 0 %s %s %s re W n\n", num(H-p.ClipBottom), num(d.Size.Width), num(p.ClipBottom-p.ClipTop))
		for _, it := range p.Body {
			c.item(it)
		}
		c.printf("Q\n")

		var annots []string
		for _, it := range append(slices.Clone(p.Running), p.Body...) {
			if it.Kind != layout.ILink || it.Href == "" || it.W <= 0 || it.H <= 0 {
				continue
			}
			rect := fmt.Sprintf("/Rect [%s %s %s %s]", num(it.X), num(H-it.Y-it.H), num(it.X+it.W), num(H-it.Y))
			var action string
			if id, ok := strings.CutPrefix(it.Href, "#"); ok {
				dst, ok := dests[id]
				if !ok {
					continue
				}
				action = fmt.Sprintf("/Dest [%d 0 R /XYZ 0 %s null]", pageObjs[dst.page], num(H-dst.y))
			} else {
				action = "/A << /S /URI /URI " + pdfString(uriASCII(it.Href)) + " >>"
			}
			n := w.alloc()
			w.set(n, "<< /Type /Annot /Subtype /Link "+rect+" /Border [0 0 0] "+action+" >>")
			annots = append(annots, fmt.Sprintf("%d 0 R", n))
		}
		content := w.alloc()
		w.stream(content, "", c.b.Bytes(), false)
		dict := fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources %d 0 R /Contents %d 0 R",
			pagesObj, num(d.Size.Width), num(H), resObj, content)
		if len(annots) > 0 {
			dict += " /Annots [" + strings.Join(annots, " ") + "]"
		}
		w.set(pageObjs[i], dict+" >>")
	}

	kids := make([]string, len(pageObjs))
	for i, n := range pageObjs {
		kids[i] = fmt.Sprintf("%d 0 R", n)
	}
	w.set(pagesObj, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))

	// Resources shared by every page.
	var rb strings.Builder
	rb.WriteString("<< /ProcSet [/PDF /Text /ImageB /ImageC]")
	if len(res.order) > 0 {
		rb.WriteString(" /Font <<")
		for _, u := range res.order {
			fmt.Fprintf(&rb, " /%s %d 0 R", u.name, d.writeFont(w, u))
		}
		rb.WriteString(" >>")
	}
	if len(res.imgList) > 0 {
		rb.WriteString(" /XObject <<")
		for _, img := range res.imgList {
			fmt.Fprintf(&rb, " /%s %d 0 R", res.images[img], writeImage(w, img))
		}
		rb.WriteString(" >>")
	}
	if len(res.alphas) > 0 {
		rb.WriteString(" /ExtGState <<")
		as := make([]float64, 0, len(res.alphas))
		for a := range res.alphas {
			as = append(as, a)
		}
		slices.SortFunc(as, func(a, b float64) int { return strings.Compare(res.alphas[a], res.alphas[b]) })
		for _, a := range as {
			fmt.Fprintf(&rb, " /%s << /ca %s /CA %s >>", res.alphas[a], num(a), num(a))
		}
		rb.WriteString(" >>")
	}
	rb.WriteString(" >>")
	w.set(resObj, rb.String())

	cat := fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R /ViewerPreferences << /DisplayDocTitle true >>", pagesObj)
	if d.Lang != "" {
		cat += " /Lang " + pdfString(d.Lang)
	}
	w.set(catalog, cat+" >>")

	t := d.opts.Time
	if t.IsZero() {
		t = time.Now()
	}
	title := d.opts.Title
	if title == "" {
		title = d.Title
	}
	var ib strings.Builder
	ib.WriteString("<<")
	for _, kv := range [][2]string{{"Title", title}, {"Author", d.opts.Author}, {"Subject", d.opts.Subject}, {"Keywords", d.opts.Keywords}, {"Creator", d.opts.Creator}} {
		if kv[1] != "" {
			fmt.Fprintf(&ib, " /%s %s", kv[0], textString(kv[1]))
		}
	}
	date := pdfDate(t)
	fmt.Fprintf(&ib, " /Producer (Tern) /CreationDate %s /ModDate %s >>", date, date)
	w.set(info, ib.String())
	return w.bytes(catalog, info)
}

func pdfDate(t time.Time) string {
	t = t.UTC()
	return "(D:" + t.Format("20060102150405") + "Z)"
}

// num formats a number for content streams: two decimals, no trailing
// zeros.
func num(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// pdfString is a literal string of bytes.
func pdfString(s string) string {
	var b strings.Builder
	b.WriteByte('(')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(', ')', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if c < 0x20 || c >= 0x7f {
				fmt.Fprintf(&b, "\\%03o", c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte(')')
	return b.String()
}

// textString is a text string: ASCII as it is, anything else as
// UTF-16BE.
func textString(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return pdfString(s)
	}
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteByte('>')
	return b.String()
}

// uriASCII percent-encodes the bytes of a URI that aren't ASCII.
func uriASCII(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 0x80 || c < 0x20 || c == ' ' {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// writeFont writes a subset of a face as a Type 0 font and returns the
// font's object number.
func (d *document) writeFont(w *pdfWriter, u *fontUse) int {
	f := u.face
	used := make(map[uint16]bool, len(u.runes))
	gids := make([]uint16, 0, len(u.runes))
	for g := range u.runes {
		used[g] = true
		gids = append(gids, g)
	}
	slices.Sort(gids)
	sub := subset(f, used)

	// The subset's tag comes from the glyphs, so output is reproducible.
	sum := md5.New()
	sum.Write([]byte(f.Family))
	for _, g := range gids {
		sum.Write([]byte{byte(g >> 8), byte(g)})
	}
	var tag [6]byte
	for i, c := range sum.Sum(nil)[:6] {
		tag[i] = 'A' + c%26
	}
	name := string(tag[:]) + "+" + psName(f)

	font, cid, desc, file, cmap := w.alloc(), w.alloc(), w.alloc(), w.alloc(), w.alloc()
	w.stream(file, fmt.Sprintf(" /Length1 %d", len(sub)), sub, false)
	flags := 32
	if f.Mono {
		flags |= 1
	}
	if f.Italic {
		flags |= 64
	}
	stemV := 80
	if f.Weight >= 600 {
		stemV = 140
	}
	w.set(desc, fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags %d /FontBBox [%s %s %s %s] /ItalicAngle %s /Ascent %s /Descent %s /CapHeight %s /StemV %d /FontFile2 %d 0 R >>",
		name, flags, num(f.Bbox[0]), num(f.Bbox[1]), num(f.Bbox[2]), num(f.Bbox[3]), num(f.ItalicAngle),
		num(f.Ascent*1000), num(-f.Descent*1000), num(f.CapHeight*1000), stemV, file))

	var widths strings.Builder
	for i := 0; i < len(gids); {
		j := i
		fmt.Fprintf(&widths, "%d [", gids[i])
		for j < len(gids) && (j == i || gids[j] == gids[j-1]+1) {
			if j > i {
				widths.WriteByte(' ')
			}
			widths.WriteString(num(f.Advance(gids[j]) * 1000))
			j++
		}
		widths.WriteString("] ")
		i = j
	}
	w.set(cid, fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /W [%s] /CIDToGIDMap /Identity >>",
		name, desc, strings.TrimSpace(widths.String())))
	w.stream(cmap, "", toUnicode(gids, u.runes), false)
	w.set(font, fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>",
		name, cid, cmap))
	return font
}

// psName is a PostScript name for a face: letters and digits only.
func psName(f *layout.Face) string {
	var b strings.Builder
	for _, r := range f.Family {
		if r < 0x80 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		b.WriteString("Font")
	}
	switch {
	case f.Weight >= 600 && f.Italic:
		b.WriteString("-BoldItalic")
	case f.Weight >= 600:
		b.WriteString("-Bold")
	case f.Italic:
		b.WriteString("-Italic")
	case f.Weight != 400:
		b.WriteString("-W" + strconv.Itoa(f.Weight))
	}
	return b.String()
}

// toUnicode is a CMap from glyphs to the text they show, so text can be
// copied and searched.
func toUnicode(gids []uint16, runes map[uint16][]rune) []byte {
	var b bytes.Buffer
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	var mapped []uint16
	for _, g := range gids {
		if len(runes[g]) > 0 {
			mapped = append(mapped, g)
		}
	}
	for i := 0; i < len(mapped); i += 100 {
		chunk := mapped[i:min(i+100, len(mapped))]
		fmt.Fprintf(&b, "%d beginbfchar\n", len(chunk))
		for _, g := range chunk {
			fmt.Fprintf(&b, "<%04X> <", g)
			for _, u := range utf16.Encode(runes[g]) {
				fmt.Fprintf(&b, "%04X", u)
			}
			b.WriteString(">\n")
		}
		b.WriteString("endbfchar\n")
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.Bytes()
}

func writeImage(w *pdfWriter, img *layout.Bitmap) int {
	n := w.alloc()
	dict := fmt.Sprintf(" /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8", img.W, img.H, img.ColorSpace)
	if img.Dct != nil {
		if img.Invert {
			dict += " /Decode [1 0 1 0 1 0 1 0]"
		}
		w.stream(n, dict+" /Filter /DCTDecode", img.Dct, true)
		return n
	}
	if img.Alpha != nil {
		mask := w.alloc()
		w.stream(mask, fmt.Sprintf(" /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8", img.W, img.H), img.Alpha, false)
		dict += fmt.Sprintf(" /SMask %d 0 R", mask)
	}
	w.stream(n, dict, img.Samples, false)
	return n
}

// document is a laid-out document and the options it is written with.
type document struct {
	*layout.Document
	opts *Options
}
