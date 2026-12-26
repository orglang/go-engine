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

// SessionRef identifies an authenticated session.
type SessionRef struct {
	SessionID identity.ADT
}

// SessionSpec contains the data required to create a session.
type SessionSpec struct {
	CreatedAt time.Time
}

// SessionRec is the persisted state of an authenticated session.
type SessionRec struct {
	SessionRef
	TokenHash [32]byte
	CreatedAt time.Time
}

// Token is returned once when a Session is created.
// Value is secret material and must not be persisted or logged.
type Token struct {
	SessionRef
	Value string
}

// New creates a SessionRec and its one-time 256-bit bearer token.
// Only the SHA-256 token hash is retained in the returned record.
func New(spec SessionSpec) (SessionRec, Token, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SessionRec{}, Token{}, ErrTokenGenerationFailed
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	ref := SessionRef{SessionID: identity.New()}
	return SessionRec{
		SessionRef: ref,
		TokenHash:  sha256.Sum256([]byte(value)),
		CreatedAt:  spec.CreatedAt,
	}, Token{SessionRef: ref, Value: value}, nil
}

// Verify reports whether token matches this SessionRec.
func (rec SessionRec) Verify(token string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(hash[:], rec.TokenHash[:]) == 1
}
