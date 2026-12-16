package pdf

import (
	"strconv"
	"strings"
	"testing"
)

// TestGrid: a report laid out with CSS grid: areas, a card grid with
// auto-fill, and a long three-column grid that breaks between its rows.
func TestGrid(t *testing.T) {
	var rows strings.Builder
	for i := range 70 {
		n := strconv.Itoa(i)
		rows.WriteString(`<div>D` + n + `</div><div>Task ` + n + ` with a longer name</div><div class="h">H` + n + `</div>`)
	}
	src := `<html><head><style>
		@page { size: A5; margin: 14mm }
		body { font-size: 9pt }
		.top { display: grid; grid-template-areas: "brand meta" "title title"; grid-template-columns: 1fr auto }
		.brand { grid-area: brand } .meta { grid-area: meta } h1 { grid-area: title; margin: 0 }
		.cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(90pt, 1fr)); gap: 8pt }
		.cards .wide { grid-column: 1 / -1 }
		.log { display: grid; grid-template-columns: max-content 1fr 3em; column-gap: 8pt }
		.log > div { padding: 3pt 0 }
		.h { text-align: right }
	</style></head><body>
	<div class="top"><div class="brand">Acme</div><div class="meta">Report 7</div><h1>Grid report</h1></div>
	<div class="cards"><div>Hours</div><div>Tasks</div><div>Billed</div><div class="wide">Note</div></div>
	<div class="log">` + rows.String() + `</div></body></html>`
	out, err := Render(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	p := readPDF(t, out)
	if len(p.pages) < 3 {
		t.Fatalf("%d pages", len(p.pages))
	}
	// (The reader joins separate runs without a space.)
	if first := words(p.pages[0]); !strings.HasPrefix(first, "AcmeReport 7 Grid report HoursTasksBilled Note") {
		t.Errorf("the first page starts %q", first[:min(len(first), 80)])
	}
	// Every row's three cells are on one page, in order.
	next := 0
	for i, pg := range p.pages {
		text := words(pg)
		for ; next < 70; next++ {
			n := strconv.Itoa(next)
			d := strings.Index(text, "D"+n+"Task")
			if d < 0 {
				break
			}
			if !strings.Contains(text[d:], "D"+n+"Task "+n+" with a longer nameH"+n) {
				t.Errorf("page %d: row %d is split or out of order", i+1, next)
			}
		}
	}
	if next != 70 {
		t.Errorf("%d rows drawn, want 70", next)
	}
}
