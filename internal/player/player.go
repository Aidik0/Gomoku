// Package player handles lightweight player identity. There are no accounts or
// passwords. Instead, each browser is given a random, durable token stored in a
// cookie the first time it visits. That token identifies "who you are" so the
// server can assign you a seat (black or white) in a room and — in the
// persistence phase — recognize you when you reconnect after a disconnect or
// logout.
//
// The token is opaque: it carries no meaning and grants no privileges beyond
// "I am the holder of this token". It is not a security credential in the
// authentication sense; it only distinguishes the two players of a game.
package player

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
)

// CookieName is the cookie that stores the player's token.
const CookieName = "gomoku_player"

// newToken returns a cryptographically-random, URL-safe token. crypto/rand
// (not math/rand) is used so tokens are unguessable — you should not be able to
// hijack another player's seat by guessing their token.
func newToken() (string, error) {
	b := make([]byte, 16) // 128 bits of randomness
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// FromRequest returns the player's existing token from the request cookie, or
// "" if the request carries none.
func FromRequest(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// Ensure returns the caller's token, creating and setting a new cookie if the
// request has none. The returned bool reports whether a new token was issued.
// Callers use this at the lobby so every visitor has an identity before they
// create or join a game.
func Ensure(w http.ResponseWriter, r *http.Request) (string, bool, error) {
	if tok := FromRequest(r); tok != "" {
		return tok, false, nil
	}
	tok, err := newToken()
	if err != nil {
		return "", false, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,                    // not readable by JavaScript
		SameSite: http.SameSiteLaxMode,    // sent on top-level navigations
		MaxAge:   60 * 60 * 24 * 30,       // persist ~30 days
	})
	return tok, true, nil
}
