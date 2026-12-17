// Package docs is the documentation's layout: the sidebar of each tab.
// The page's tab picks one.
package docs

import (
	"github.com/Unfield/Tern/kit"

	"github.com/Unfield/Tern/website/internal/docs"
)

type Layout struct {
	// Navs are the sidebars by tab: "docs", "native".
	Navs map[string][]docs.Section `json:"navs"`
}

func LayoutLoad(ctx *kit.Ctx) (Layout, error) {
	navs, err := docs.Navs()
	return Layout{Navs: navs}, err
}
