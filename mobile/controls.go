package mobile

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Form controls: what layout measures for them, and the native control
// each becomes.
//
//	<input>                text field (UITextField); checkbox and radio
//	                       draw as a box or circle; <input type=checkbox
//	                       switch> (Safari's switch) is a UISwitch
//	<input type=range>     a slider (UISlider)
//	<input type=date>      a date picker (UIDatePicker, compact); also
//	                       time and datetime-local
//	<textarea>             a text view (UITextView) that grows with its
//	                       lines
//	<select>               a button with a menu of the options (UIMenu);
//	                       with multiple, a menu that stays open and
//	                       toggles options (UIMenu, Android's multiple
//	                       choice dialog)
//	<input type=color>     a swatch; a tap opens the color picker
//	                       (UIColorPickerViewController, the host's own
//	                       dialog on Android)
//	<input type=file>      a button that shows the chosen file's name, or
//	                       "Choose File"; a tap is a click, which opens
//	                       the picker (@ternkit/tern/native's files)

// fieldText is the text a control's box is measured with: its value or
// placeholder, or for a select its longest option, so that it is as
// wide and tall as the native control's text.
func fieldText(in *html.Node) string {
	if in.Data == "select" {
		long := ""
		for _, o := range options(in) {
			if utf8.RuneCountInString(o[0]) > utf8.RuneCountInString(long) {
				long = o[0]
			}
		}
		if long == "" {
			return " "
		}
		return long
	}
	typ, _ := attr(in, "type")
	switch typ {
	case "checkbox", "radio", "range", "color":
		return " "
	case "file":
		return fileLabel(in)
	case "date":
		if v, _ := attr(in, "value"); v == "" {
			return "0000-00-00"
		}
	case "time":
		if v, _ := attr(in, "value"); v == "" {
			return "00:00"
		}
	case "datetime-local":
		if v, _ := attr(in, "value"); v == "" {
			return "0000-00-00 00:00"
		}
	}
	s, _ := attr(in, "value")
	if s == "" {
		s, _ = attr(in, "placeholder")
	}
	if in.Data == "textarea" {
		// The last line counts, even when it's empty.
		if s == "" || strings.HasSuffix(s, "\n") {
			// No plain space: at a line's end it takes no room.
			s += "\u00a0"
		}
		return s
	}
	if s == "" {
		// A no-break space: a plain one collapses, and the empty field
		// would be only its padding tall, too small to tap.
		return "\u00a0"
	}
	s = strings.ReplaceAll(s, "\n", " ")
	// A browser's field is as wide as its size attribute's characters (20)
	// whatever its value, and the value scrolls inside: a long value
	// counts that much, so it neither widens the field's row nor, on one
	// line (white-space: pre), makes it taller.
	if r := []rune(s); len(r) > fieldChars {
		s = string(r[:fieldChars])
	}
	return s
}

// fieldChars is how many characters of a text field's value its box is
// measured with at most: HTML's default size.
const fieldChars = 20

// options returns a select's options: label and value, in order.
func options(sel *html.Node) [][2]string {
	var out [][2]string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "option":
				label := strings.Join(strings.Fields(textOf(c)), " ")
				if l, ok := attr(c, "label"); ok && l != "" {
					label = l
				}
				v, ok := attr(c, "value")
				if !ok {
					v = label
				}
				out = append(out, [2]string{label, v})
			case "optgroup":
				walk(c)
			}
		}
	}
	walk(sel)
	return out
}

// selected returns the index of a select's selected option: the one
// whose value is the select's value attribute (bind:value sets it), else
// the last with selected, else the first; -1 if it has none.
func selected(sel *html.Node, opts [][2]string) int {
	if len(opts) == 0 {
		return -1
	}
	if v, ok := attr(sel, "value"); ok {
		for i, o := range opts {
			if o[1] == v {
				return i
			}
		}
	}
	i, found := 0, -1
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "option":
				if v, ok := attr(c, "selected"); ok && v != "false" {
					found = i
				}
				i++
			case "optgroup":
				walk(c)
			}
		}
	}
	walk(sel)
	if found < 0 {
		return 0
	}
	return found
}

// multiSelected returns the indexes of a <select multiple>'s selected
// options: the values its value attribute lists (a JSON array of
// strings, as the renderer sets it for bind:value and the host's change
// event), else the options with selected.
func multiSelected(sel *html.Node, opts [][2]string) []int {
	var out []int
	if v, ok := attr(sel, "value"); ok && strings.HasPrefix(strings.TrimSpace(v), "[") {
		var vals []string
		if json.Unmarshal([]byte(v), &vals) == nil {
			want := map[string]bool{}
			for _, x := range vals {
				want[x] = true
			}
			for i, o := range opts {
				if want[o[1]] {
					out = append(out, i)
				}
			}
			return out
		}
	}
	i := 0
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "option":
				if hasAttr(c, "selected") {
					out = append(out, i)
				}
				i++
			case "optgroup":
				walk(c)
			}
		}
	}
	walk(sel)
	return out
}

// colorValue is a color input's value as browsers keep it: #rrggbb in
// lower case, #000000 when it isn't one.
func colorValue(n *html.Node) string {
	v := strings.ToLower(strings.TrimSpace(attrOr(n, "value")))
	if len(v) != 7 || v[0] != '#' {
		return "#000000"
	}
	for _, c := range v[1:] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "#000000"
		}
	}
	return v
}

// controlView fills in v for a form control's element n, of type typ,
// and reports whether n is one.
func controlView(v *View, n *html.Node, typ string) bool {
	switch {
	case n.Data == "select":
		v.Kind = "select"
		opts := options(n)
		var b strings.Builder
		for i, o := range opts {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(strings.ReplaceAll(o[0], "\t", " "))
			b.WriteByte('\t')
			b.WriteString(strings.ReplaceAll(strings.ReplaceAll(o[1], "\t", " "), "\n", " "))
		}
		v.Opts = b.String()
		if hasAttr(n, "multiple") {
			// The labels of the selected options, and their indexes.
			var labels, idx []string
			for _, i := range multiSelected(n, opts) {
				labels = append(labels, opts[i][0])
				idx = append(idx, strconv.Itoa(i))
			}
			v.Text = strings.Join(labels, ", ")
			v.Range = strings.Join(idx, " ")
			return true
		}
		if i := selected(n, opts); i >= 0 {
			v.Text = opts[i][0]
			v.Range = strconv.Itoa(i)
		}
		return true
	case n.Data == "textarea":
		v.Kind = "textarea"
		return false // and as a text field
	case typ == "checkbox" && isSwitch(n):
		v.Kind = "switch"
		return true
	case typ == "range":
		v.Kind = "range"
		lo, hi, step := num(n, "min", 0), num(n, "max", 100), 1.0
		if s, ok := attr(n, "step"); ok {
			if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 {
				step = f
			} else if s == "any" {
				step = 0
			}
		}
		if hi < lo {
			hi = lo
		}
		val := lo + (hi-lo)/2
		if s, ok := attr(n, "value"); ok {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
				val = min(max(f, lo), hi)
			}
		}
		f := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
		v.Text = f(val)
		v.Range = f(lo) + " " + f(hi) + " " + f(step)
		return true
	case typ == "color":
		v.Kind = "color"
		v.Text = colorValue(n)
		v.Tap = true
		return true
	case typ == "file":
		v.Kind = "file"
		v.Text = fileLabel(n)
		v.Tap = true
		return true
	case typ == "date" || typ == "time" || typ == "datetime-local":
		v.Kind = "date"
		v.Text, _ = attr(n, "value")
		if lo, hi := attrOr(n, "min"), attrOr(n, "max"); lo != "" || hi != "" {
			v.Range = lo + " " + hi
		}
		return true
	}
	return false
}

// The file input's texts, in the app's locale or the phone's language,
// from Tern's tern.native.file.button and .count: @ternkit/tern/native
// sets Choose File on document.documentElement (every screen's <html>),
// and "{count} files" on an input where the user picked several.
const (
	fileChooseAttr = "tern-file-choose"
	fileCountAttr  = "tern-files"
)

// fileLabel is what a file input shows: the chosen file's name (its value
// is C:\fakepath\name, as in browsers), "{count} files" when the user
// picked several, or Choose File.
func fileLabel(n *html.Node) string {
	v, _ := attr(n, "value")
	if i := strings.LastIndexAny(v, `\/`); i >= 0 {
		v = v[i+1:]
	}
	if v == "" {
		return docText(n, fileChooseAttr, "Choose File")
	}
	if c, _ := attr(n, fileCountAttr); c != "" {
		return c
	}
	return v
}

// docText is attribute k of n's <html>, or def.
func docText(n *html.Node, k, def string) string {
	for n.Parent != nil {
		n = n.Parent
	}
	for c := n; c != nil; c = c.FirstChild {
		if c.Type == html.ElementNode && c.Data == "html" {
			if v, ok := attr(c, k); ok && v != "" {
				return v
			}
			break
		}
	}
	return def
}

// labelsFile reports whether a <label> holds a file input: a tap on it
// opens the picker, as a click on the label does in a browser.
func labelsFile(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if c.Data == "input" && attrOr(c, "type") == "file" || labelsFile(c) {
			return true
		}
	}
	return false
}

// isSwitch reports whether the checkbox n is a switch: Safari's switch
// attribute, or role=switch, as a switch component marks its input.
func isSwitch(n *html.Node) bool {
	return hasAttr(n, "switch") || strings.EqualFold(strings.TrimSpace(attrOr(n, "role")), "switch")
}

func hasAttr(n *html.Node, k string) bool {
	v, ok := attr(n, k)
	return ok && v != "false"
}

func attrOr(n *html.Node, k string) string {
	v, _ := attr(n, k)
	return v
}

func num(n *html.Node, k string, def float64) float64 {
	if s, ok := attr(n, k); ok {
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			return f
		}
	}
	return def
}
