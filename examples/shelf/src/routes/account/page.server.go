package account

import (
	"github.com/Unfield/Tern/accounts"
	"github.com/Unfield/Tern/kit"

	"shelf/internal/shelf"
)

// Access: the account page is for signed-in users.
var Access = kit.SignedIn

type Page struct {
	Passkeys []accounts.Passkey `json:"passkeys"`
}

// Load lists the user's passkeys, which sign in without a password (on
// the web and in the native app; see docs/native/device-apis.md).
func Load(ctx *kit.Ctx) (Page, error) {
	keys, err := shelf.Accounts.Passkeys(ctx)
	if err != nil {
		return Page{}, err
	}
	return Page{Passkeys: keys}, nil
}

type ID struct {
	ID string `form:"id" validate:"required"`
}

var Actions = kit.Actions{
	"removePasskey": kit.FormAction(func(ctx *kit.Ctx, in ID) (struct{}, error) {
		if err := shelf.Accounts.RemovePasskey(ctx, in.ID); err != nil {
			return struct{}{}, accounts.FormError(ctx, err)
		}
		return struct{}{}, nil
	}),
}
