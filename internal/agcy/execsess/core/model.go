// Package core defines authenticated sessions owned by an AgcyRoot.
package core

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"time"

	identity "orglang/go-engine/internal/adt/identity/core"
)

// Session is an authenticated interaction owned by one AgcyRoot.
type Session struct {
	SessionID identity.ADT
	// TokenHash is the SHA-256 digest of the opaque bearer token.
	TokenHash [32]byte
	CreatedAt time.Time
}

// Token is returned once when a Session is created.
// Value is secret material and must not be persisted or logged.
type Token struct {
	SessionID identity.ADT
	Value     string
}

// New creates a Session and its one-time 256-bit bearer token.
// Only the SHA-256 token hash is retained in the returned Session.
func New(createdAt time.Time) (Session, Token, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, Token{}, ErrTokenGenerationFailed
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	id := identity.New()
	return Session{
		SessionID: id,
		TokenHash: sha256.Sum256([]byte(value)),
		CreatedAt: createdAt,
	}, Token{SessionID: id, Value: value}, nil
}

// Verify reports whether token matches this Session.
func (session Session) Verify(token string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(hash[:], session.TokenHash[:]) == 1
}
