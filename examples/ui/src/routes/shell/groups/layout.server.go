// Package groups is a sidebar with groups the user can fold. The folded
// ones are in a cookie, so the server renders them folded and nothing
// moves as the page loads.
package groups

import (
	"net/url"
	"strings"

	"github.com/Unfield/Tern/kit"
)

// Data is what the layout gets.
type Data struct {
	Closed []string `json:"closed"`
}

// LayoutLoad reads the folded groups' ids from the cookie the layout writes.
func LayoutLoad(ctx *kit.Ctx) (Data, error) {
	d := Data{Closed: []string{}}
	v, _ := ctx.Cookie("closed_groups")
	if v, err := url.QueryUnescape(v); err == nil && v != "" {
		d.Closed = strings.Split(v, ",")
	}
	return d, nil
}
