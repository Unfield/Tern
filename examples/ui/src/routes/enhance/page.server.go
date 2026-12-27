// Package enhance has forms that post in the background, with enhance and
// pan attached in each way Svelte offers.
package enhance

import "github.com/Unfield/Tern/kit"

// Note is what the forms post.
type Note struct {
	Text string `form:"text" validate:"required" label:"Text"`
}

// Saved is what a successful post returns.
type Saved struct {
	Text string `json:"text"`
}

var Actions = kit.Actions{
	"default": kit.FormAction(func(_ *kit.Ctx, in Note) (Saved, error) {
		return Saved(in), nil
	}),
}
