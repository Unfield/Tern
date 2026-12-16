package mobile

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Live regions: what changes in an element with aria-live (or the role
// alert, status or log) is announced, as a screen reader in a browser
// announces it. Go compares each region's text after every update and
// sends an announce patch (Title the text, Type polite or assertive);
// the host hands it to VoiceOver or TalkBack, which say it only when
// they run.
//
//   - A region that is on screen when its screen opens says nothing; one
//     that appears later says nothing either, except an alert, which says
//     its text.
//   - When the text of a region changes, the region says what was added:
//     the text of its new children (a toast in a toaster's list), else
//     its whole text. With aria-atomic=true it always says its whole text.
//   - A region inside another region is the outer one's.
//   - aria-live=off, aria-busy=true and an empty text say nothing.

// liveRegion is what a live region said last.
type liveRegion struct {
	shown bool   // on a screen at the last update
	text  string // its whole text then
	own   string // the text of its own text nodes
	kids  map[*html.Node]string
}

// liveKind is how a live region speaks: "assertive", "polite" or ""
// when n isn't one.
func liveKind(n *html.Node) string {
	if v, ok := attr(n, "aria-live"); ok {
		switch v {
		case "assertive", "polite":
			return v
		}
		return ""
	}
	switch roleOf(n) {
	case "alert":
		return "assertive"
	case "status", "log":
		return "polite"
	}
	return ""
}

// noteLive notes whether n is a live region, after its role or
// aria-live changed.
func (a *App) noteLive(n *html.Node) {
	if liveKind(n) == "" {
		delete(a.live, n)
		return
	}
	if a.live == nil {
		a.live = map[*html.Node]*liveRegion{}
	}
	if a.live[n] == nil {
		a.live[n] = &liveRegion{}
	}
}

// announcements returns the announce patches of the live regions that
// changed since the last update, in the order of their nodes.
func (a *App) announcements() []Patch {
	if len(a.live) == 0 {
		return nil
	}
	regions := make([]*html.Node, 0, len(a.live))
	for n := range a.live {
		regions = append(regions, n)
	}
	slices.SortFunc(regions, func(x, y *html.Node) int { return a.ids[x] - a.ids[y] })
	var out []Patch
	for _, n := range regions {
		r := a.live[n]
		sc := a.screenOf(n)
		if sc == nil || a.inLive(n) {
			r.shown = false
			continue
		}
		vs := sc.views
		text := vs.spoken(n)
		var own strings.Builder
		kids := map[*html.Node]string{}
		var order []*html.Node
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch c.Type {
			case html.TextNode:
				own.WriteString(c.Data)
			case html.ElementNode:
				if !axHiddenNode(c) && sc.live.Rendered(c) && !control(c) {
					kids[c] = vs.spoken(c)
					order = append(order, c)
				}
			}
		}
		ownText := strings.Join(strings.Fields(own.String()), " ")
		quiet := a.axHiddenUp(n) || !sc.live.Rendered(n)
		was := *r
		r.text, r.own, r.kids = text, ownText, kids
		if !was.shown {
			// It appeared: an alert says its text, unless its screen just
			// opened (a page that opens with an error says nothing).
			r.shown = true
			if roleOf(n) == "alert" && attrOr(n, "aria-live") == "" && text != "" && !sc.fresh && !quiet {
				out = append(out, Patch{Op: "announce", S: sc.id, Title: text, Type: "assertive"})
			}
			continue
		}
		if text == was.text || text == "" || quiet || attrOr(n, "aria-busy") == "true" {
			continue
		}
		say := text
		if attrOr(n, "aria-atomic") != "true" {
			var parts []string
			if ownText != "" && ownText != was.own {
				parts = append(parts, ownText)
			}
			for _, c := range order {
				if t, ok := was.kids[c]; (!ok || t != kids[c]) && kids[c] != "" {
					parts = append(parts, kids[c])
				}
			}
			say = strings.Join(parts, " ")
		}
		if say != "" {
			out = append(out, Patch{Op: "announce", S: sc.id, Title: say, Type: liveKind(n)})
		}
	}
	return out
}

// inLive reports whether n is inside another live region, which speaks
// for it.
func (a *App) inLive(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if a.live[p] != nil {
			return true
		}
	}
	return false
}

// axHiddenUp reports whether n or an ancestor is hidden from
// accessibility.
func (a *App) axHiddenUp(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n.Type == html.ElementNode && axHiddenNode(n) {
			return true
		}
	}
	return false
}

// control reports whether n is a button, a link or has an interactive
// role: live regions don't announce their text.
func control(n *html.Node) bool {
	return n.Data == "button" || n.Data == "a" && hasAttr(n, "href") || interactiveRoles[roleOf(n)]
}
