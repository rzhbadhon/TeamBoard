package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// SessionCookieName is the name of the session cookie. It is HttpOnly.
const SessionCookieName = "teamboard_session"

// SessionHintCookieName is a non-secret, readable flag the frontend uses to
// decide whether asking /auth/me can succeed. It carries no token, only "1",
// so a signed-out browser never triggers a 401 on first load.
const SessionHintCookieName = "teamboard_signed_in"

// tokenBytes is the entropy of session and CSRF tokens.
const tokenBytes = 32

var urlB64 = base64.RawURLEncoding

// NewToken returns a fresh random, URL-safe token. The value in the cookie is
// never stored in the database: only its hash is (see HashToken).
func NewToken() (string, error) {
	buf := make([]byte, tokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return urlB64.EncodeToString(buf), nil
}

// HashToken returns the hex SHA-256 of a token, which is what the session
// table stores as its primary key.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// SecureCompare compares two strings in constant time.
func SecureCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
