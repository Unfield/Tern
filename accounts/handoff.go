package accounts

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"time"

	"github.com/Unfield/Tern/kit"
)

// handOffFor is how long a hand-off code can be taken.
const handOffFor = 2 * time.Minute

// HandOff gives the signed-in user's session to a native app, the way
// RFC 8252 signs apps in through the browser: the app opens the web
// sign-in (ASWebAuthenticationSession, Custom Tabs) with a PKCE challenge,
// a page that needs a signed-in user calls HandOff and redirects to the
// app with the code, and the app sends the code and its verifier to an
// endpoint calling TakeHandOff, which starts a session of its own.
//
// challenge is the app's S256 PKCE challenge: the unpadded base64url
// SHA-256 of its verifier. The code is good for one use within two
// minutes. Two-step sign-in isn't asked again: the handing session passed
// it.
func (a *Accounts) HandOff(c *kit.Ctx, challenge string) (code string, err error) {
	u := Current(c)
	if u == nil {
		return "", ErrSignedOut
	}
	if b, err := base64.RawURLEncoding.DecodeString(challenge); err != nil || len(b) != sha256.Size {
		return "", errors.New("accounts: a hand-off challenge is the base64url SHA-256 of the verifier")
	}
	code, hash := newToken()
	now := time.Now()
	if _, err := a.exec(c.Request.Context(), `INSERT INTO tern_tokens (hash, purpose, user_id, data, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
		hash, "handoff", u.ID, challenge, now.UnixMilli(), now.Add(handOffFor).UnixMilli()); err != nil {
		return "", err
	}
	return code, nil
}

// TakeHandOff starts a session for the user who made code with HandOff,
// when verifier matches its challenge. The code is used up either way.
// An unknown, used or expired code, or a wrong verifier, is
// ErrInvalidCredentials; attempts are limited as sign-ins are.
//
// The new session is remembered, like any sign-in that doesn't ask, and
// its device is named from the app's User-Agent. The audit log records
// "user.signed_in" with {"via": "handoff"}.
func (a *Accounts) TakeHandOff(c *kit.Ctx, code, verifier string) (*User, error) {
	if err := a.limit(c, "signin", ""); err != nil {
		return nil, err
	}
	// RFC 7636: a verifier is 43 to 128 characters.
	if code == "" || len(verifier) < 43 || len(verifier) > 128 {
		return nil, ErrInvalidCredentials
	}
	userID, challenge, err := a.redeem(c.Request.Context(), "handoff", code)
	if errors.Is(err, ErrInvalidToken) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(verifier))
	if subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) != 1 {
		return nil, ErrInvalidCredentials
	}
	u, err := a.UserByID(c.Request.Context(), userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrInvalidCredentials
	}
	if err := a.startSessionVia(c, u, true, "handoff"); err != nil {
		return nil, err
	}
	return u, nil
}
