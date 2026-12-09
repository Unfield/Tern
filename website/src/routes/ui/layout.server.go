// Package ui is the Tern UI section: its sidebar of components.
package ui

import (
	"github.com/Unfield/Tern/kit"

	"github.com/Unfield/Tern/website/internal/uikit"
)

type Layout struct {
	Categories []uikit.Category `json:"categories"`
}

func LayoutLoad(ctx *kit.Ctx) (Layout, error) {
	return Layout{Categories: uikit.Categories()}, nil
}
