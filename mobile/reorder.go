package mobile

import (
	"encoding/json"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// Reorder mode: a list whose rows the user moves with the platform's
// own reordering, as in Mail's or Reminders' edit mode (see
// docs/native/gestures.md#reordering):
//
//	data-native-reorder         on a list: it is in reorder mode. Its
//	                            element children are its rows, in the
//	                            order of the app's array. "false" or no
//	                            attribute: not.
//	data-native-reorder-labels  the rows' screen reader actions, "Move
//	                            up|Move down|Move to top|Move to bottom";
//	                            English without it
//
// While a list is in reorder mode, each row's view has Reorder (the host
// draws a grip at its trailing edge, which drags it) and RowMoves, the
// screen reader's actions that it can take; a row is read as one element.
// Rows and what is in them have no swipe actions, context menu, long
// press or drag, and taps on them do nothing: Event drops them.
//
// A move comes from the host as the event "reorder" on the moved row,
// detail {"to": node}, the row whose place it takes, or {"move": "up"}
// (down, top, bottom), a screen reader's action. The list then gets the
// event reorder with detail {from, to}, the row's index and its index in
// the reordered list, as SortableList's onreorder has them. The list
// never moves its rows itself: the app does, in its handler.

const (
	reorderAttr       = "data-native-reorder"
	reorderLabelsAttr = "data-native-reorder-labels"
	reorderEvent      = "reorder"
)

// reorderLabels are the screen reader's actions in English, for a list
// without data-native-reorder-labels.
var reorderLabels = [4]string{"Move up", "Move down", "Move to top", "Move to bottom"}

// reorderOn reports whether n is a list in reorder mode.
func reorderOn(n *html.Node) bool {
	v, ok := attr(n, reorderAttr)
	return ok && v != "false"
}

// reorderChanged notes that n's data-native-reorder or its labels
// changed: its rows are laid out again, with their reorder mode.
func (a *App) reorderChanged(n *html.Node) {
	on := reorderOn(n)
	if on == a.reorders[n] && !on {
		return
	}
	if on {
		a.reorders[n] = true
	} else {
		delete(a.reorders, n)
	}
	a.reorderRowsChanged(n)
}

// reorderRowsChanged marks the rows of list n, whose views say their
// reorder mode and the actions their place allows.
func (a *App) reorderRowsChanged(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			a.changed(c)
		}
	}
}

// reorderRowOf returns the row of a list in reorder mode that n is or is
// in, and that list; nil when there is none.
func (a *App) reorderRowOf(n *html.Node) (row, list *html.Node) {
	if len(a.reorders) == 0 {
		return nil, nil
	}
	for c := n; c != nil && c.Parent != nil; c = c.Parent {
		if c.Type == html.ElementNode && a.reorders[c.Parent] {
			return c, c.Parent
		}
	}
	return nil, nil
}

// reorderRows returns list's rows: its element children.
func reorderRows(list *html.Node) []*html.Node {
	var rows []*html.Node
	for c := list.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			rows = append(rows, c)
		}
	}
	return rows
}

// reorderView fills in the reorder mode of n's view: a row's, or that of
// an element in one, which has no gestures of its own then.
func (vs *views) reorderView(v *View, n *html.Node) {
	row, list := vs.a.reorderRowOf(n)
	if row == nil {
		return
	}
	v.Swipe, v.Menu, v.Press, v.Pan, v.Tap = "", "", false, false, false
	if n != row {
		return
	}
	v.Reorder = true
	// Read as one element: its text, and the actions.
	v.AX = v.AX&^(axHidden|axLandmark|axAdjustable) | axElement
	if strings.TrimSpace(attrOr(n, "aria-label")) == "" {
		if t := collapseRepeats(vs.text(n)); t != "" {
			v.Label = t
		}
	}
	rows := reorderRows(list)
	i := 0
	for j, r := range rows {
		if r == n {
			i = j
		}
	}
	labels := reorderLabels
	if s, ok := attr(list, reorderLabelsAttr); ok {
		for j, l := range strings.SplitN(s, "|", 4) {
			if l = strings.TrimSpace(l); l != "" {
				labels[j] = l
			}
		}
	}
	var b strings.Builder
	add := func(move, label string) {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(move)
		b.WriteByte('\t')
		b.WriteString(label)
	}
	if i > 0 {
		add("up", labels[0])
	}
	if i < len(rows)-1 {
		add("down", labels[1])
	}
	if i > 0 {
		add("top", labels[2])
	}
	if i < len(rows)-1 {
		add("bottom", labels[3])
	}
	v.RowMoves = b.String()
}

// reorderMove works out the move the host's reorder event on node id
// asks for (see above): the list, the row's index and where it goes. ok
// is false for no move: the row is in no list in reorder mode, the place
// is its own, or the detail names no row of its list.
func (a *App) reorderMove(id int, detail string) (list *html.Node, from, to int, ok bool) {
	n := a.nodes[id]
	if n == nil {
		return nil, 0, 0, false
	}
	row, list := a.reorderRowOf(n)
	if row != n {
		return nil, 0, 0, false
	}
	var d struct {
		To   int
		Move string
	}
	if json.Unmarshal([]byte(detail), &d) != nil {
		return nil, 0, 0, false
	}
	rows := reorderRows(list)
	from = -1
	for i, r := range rows {
		if r == n {
			from = i
		}
	}
	to = -1
	switch d.Move {
	case "up":
		to = from - 1
	case "down":
		to = from + 1
	case "top":
		to = 0
	case "bottom":
		to = len(rows) - 1
	case "":
		if t := a.nodes[d.To]; t != nil {
			for i, r := range rows {
				if r == t {
					to = i
				}
			}
		}
	}
	if from < 0 || to < 0 || to >= len(rows) || to == from {
		return nil, 0, 0, false
	}
	return list, from, to, true
}

// reorder dispatches a reorder of the row id to its list, as reorder
// with detail {from, to}.
func (a *App) reorder(id int, detail string) (string, bool, error) {
	list, from, to, ok := a.reorderMove(id, detail)
	if !ok {
		return "", false, nil
	}
	d := `{"detail":{"from":` + strconv.Itoa(from) + `,"to":` + strconv.Itoa(to) + `}}`
	out, err := a.call("event", a.ids[list], reorderEvent, d)
	return out, true, err
}

// reorderDrops reports whether an event of type typ on node id is
// dropped, as one on a row of a list in reorder mode: a tap, a press, a
// long press or a pointer.
func (a *App) reorderDrops(id int, typ string) bool {
	if len(a.reorders) == 0 {
		return false
	}
	switch typ {
	case "click", "dblclick", "contextmenu", activeEvent, pressEvent, "pointerdown", "pointermove", "pointerup":
	default:
		return false
	}
	n := a.nodes[id]
	if n == nil {
		return false
	}
	row, _ := a.reorderRowOf(n)
	return row != nil
}

// ReorderMove is a screen reader's action on a row in reorder mode, as
// a host reads it from View.RowMoves.
type ReorderMove struct {
	// Move is up, down, top or bottom: the reorder event's detail.
	Move  string
	Label string
}

// ReorderMoves returns the screen reader's actions of a row in reorder
// mode, from View.RowMoves.
func (v View) ReorderMoves() []ReorderMove {
	var out []ReorderMove
	for l := range strings.SplitSeq(v.RowMoves, "\n") {
		m, label, ok := strings.Cut(l, "\t")
		if ok {
			out = append(out, ReorderMove{Move: m, Label: label})
		}
	}
	return out
}

// collapseRepeats drops words that repeat the ones just before them, as a
// row reads its avatar's name and then the name itself: "Ada Lovelace Ada
// Lovelace 3 unread" is "Ada Lovelace 3 unread".
func collapseRepeats(s string) string {
	w := strings.Fields(s)
	for i := 0; i < len(w); i++ {
		for l := (len(w) - i) / 2; l > 0; l-- {
			same := true
			for k := range l {
				if w[i+k] != w[i+l+k] {
					same = false
					break
				}
			}
			if same {
				w = append(w[:i+l], w[i+2*l:]...)
				i--
				break
			}
		}
	}
	return strings.Join(w, " ")
}
