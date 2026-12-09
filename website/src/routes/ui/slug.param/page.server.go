// Package page is a component's page.
package page

import (
	"errors"

	"github.com/Unfield/Tern/kit"

	"github.com/Unfield/Tern/website/internal/uikit"
)

const Prerender = true

// Entries lists every component, so tern build prerenders their pages.
func Entries(ctx *kit.Ctx) ([]map[string]string, error) {
	var out []map[string]string
	for _, s := range uikit.Slugs() {
		out = append(out, map[string]string{"slug": s})
	}
	return out, nil
}

func Load(ctx *kit.Ctx) (*uikit.Page, error) {
	p, err := uikit.Get(ctx.Param("slug"))
	if errors.Is(err, uikit.ErrNotFound) {
		return nil, kit.NotFound()
	}
	return p, err
}
