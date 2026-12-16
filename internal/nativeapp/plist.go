package nativeapp

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Property lists in XML, which release builds write (ExportOptions.plist,
// PrivacyInfo.xcprivacy) and read (provisioning profiles, an archive's
// Info.plist). Values are map[string]any, []any, string, bool, int,
// float64, []byte and time.Time; an ordered *plist keeps its keys' order.

const plistHeader = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
`

// encodePlist writes v as an XML property list, maps with sorted keys.
func encodePlist(v any) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(plistHeader)
	if err := writePlistValue(&b, v, 0); err != nil {
		return nil, err
	}
	b.WriteString("</plist>\n")
	return b.Bytes(), nil
}

func writePlistValue(b *bytes.Buffer, v any, depth int) error {
	ind := strings.Repeat("\t", depth)
	esc := func(s string) string {
		var w strings.Builder
		_ = xml.EscapeText(&w, []byte(s))
		return w.String()
	}
	switch x := v.(type) {
	case *plist:
		fmt.Fprintf(b, "%s<dict>\n", ind)
		for _, k := range x.keys {
			fmt.Fprintf(b, "%s\t<key>%s</key>\n", ind, esc(k))
			if err := writePlistValue(b, x.vals[k], depth+1); err != nil {
				return err
			}
		}
		fmt.Fprintf(b, "%s</dict>\n", ind)
	case map[string]any:
		fmt.Fprintf(b, "%s<dict>\n", ind)
		for _, k := range sortedKeys(x) {
			fmt.Fprintf(b, "%s\t<key>%s</key>\n", ind, esc(k))
			if err := writePlistValue(b, x[k], depth+1); err != nil {
				return err
			}
		}
		fmt.Fprintf(b, "%s</dict>\n", ind)
	case map[string]string:
		m := make(map[string]any, len(x))
		for k, s := range x {
			m[k] = s
		}
		return writePlistValue(b, m, depth)
	case []any:
		if len(x) == 0 {
			fmt.Fprintf(b, "%s<array/>\n", ind)
			return nil
		}
		fmt.Fprintf(b, "%s<array>\n", ind)
		for _, e := range x {
			if err := writePlistValue(b, e, depth+1); err != nil {
				return err
			}
		}
		fmt.Fprintf(b, "%s</array>\n", ind)
	case []string:
		list := make([]any, len(x))
		for i, s := range x {
			list[i] = s
		}
		return writePlistValue(b, list, depth)
	case []map[string]any:
		list := make([]any, len(x))
		for i, m := range x {
			list[i] = m
		}
		return writePlistValue(b, list, depth)
	case string:
		fmt.Fprintf(b, "%s<string>%s</string>\n", ind, esc(x))
	case bool:
		if x {
			fmt.Fprintf(b, "%s<true/>\n", ind)
		} else {
			fmt.Fprintf(b, "%s<false/>\n", ind)
		}
	case int:
		fmt.Fprintf(b, "%s<integer>%d</integer>\n", ind, x)
	case float64:
		fmt.Fprintf(b, "%s<real>%s</real>\n", ind, strconv.FormatFloat(x, 'g', -1, 64))
	case []byte:
		fmt.Fprintf(b, "%s<data>%s</data>\n", ind, base64.StdEncoding.EncodeToString(x))
	case time.Time:
		fmt.Fprintf(b, "%s<date>%s</date>\n", ind, x.UTC().Format(time.RFC3339))
	default:
		return fmt.Errorf("plist: can't encode %T", v)
	}
	return nil
}

// decodePlist reads an XML property list.
func decodePlist(data []byte) (any, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("plist: %w", err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "plist" {
			v, end, err := readPlistValue(d)
			if err != nil {
				return nil, err
			}
			if end {
				return nil, errors.New("plist: empty")
			}
			return v, nil
		}
	}
}

// readPlistValue reads the next value; end reports the end of the
// enclosing element instead.
func readPlistValue(d *xml.Decoder) (v any, end bool, err error) {
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, false, fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.EndElement:
			return nil, true, nil
		case xml.StartElement:
			switch t.Name.Local {
			case "dict":
				m := map[string]any{}
				for {
					var key string
					tok, err := nextStart(d)
					if err != nil {
						return nil, false, err
					}
					if tok == nil {
						return m, false, nil
					}
					if tok.Name.Local != "key" {
						return nil, false, fmt.Errorf("plist: <%s> where a <key> belongs", tok.Name.Local)
					}
					if err := d.DecodeElement(&key, tok); err != nil {
						return nil, false, err
					}
					val, end, err := readPlistValue(d)
					if err != nil {
						return nil, false, err
					}
					if end {
						return nil, false, fmt.Errorf("plist: key %q has no value", key)
					}
					m[key] = val
				}
			case "array":
				list := []any{}
				for {
					val, end, err := readPlistValue(d)
					if err != nil {
						return nil, false, err
					}
					if end {
						return list, false, nil
					}
					list = append(list, val)
				}
			case "true", "false":
				if err := d.Skip(); err != nil {
					return nil, false, err
				}
				return t.Name.Local == "true", false, nil
			}
			var s string
			if err := d.DecodeElement(&s, &t); err != nil {
				return nil, false, err
			}
			switch t.Name.Local {
			case "string", "key":
				return s, false, nil
			case "integer":
				n, err := strconv.Atoi(strings.TrimSpace(s))
				return n, false, err
			case "real":
				f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
				return f, false, err
			case "data":
				raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
				return raw, false, err
			case "date":
				tm, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
				return tm, false, err
			default:
				return nil, false, fmt.Errorf("plist: unknown element <%s>", t.Name.Local)
			}
		}
	}
}

// nextStart returns the next start element, or nil at the enclosing
// element's end.
func nextStart(d *xml.Decoder) (*xml.StartElement, error) {
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("plist: unexpected end")
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return &t, nil
		case xml.EndElement:
			return nil, nil
		}
	}
}

// plistString returns m[key] as a string ("" if it isn't one).
func plistString(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

// orderedPlist makes a plist from key/value pairs, in their order.
func orderedPlist(kv ...any) *plist {
	l := &plist{}
	for i := 0; i+1 < len(kv); i += 2 {
		l.set(kv[i].(string), kv[i+1])
	}
	return l
}

// sortedStrings returns the strings sorted, without duplicates.
func sortedStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
