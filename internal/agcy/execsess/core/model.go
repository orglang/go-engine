// Package core defines authenticated sessions owned by an AgcyRoot.
package core

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)

// SessionPtr identifies an authenticated session within an AgcyRoot.
type SessionPtr struct {
	execroot.RootPtr
	SessionID identity.ADT
}

// SessionSpec contains the data required to create a session.
type SessionSpec struct {
	CreatedAt time.Time
}

// SessionRec is the persisted state of an authenticated session.
type SessionRec struct {
	SessionPtr
	TokenHash [32]byte
	CreatedAt time.Time
}

// Token is returned once when a Session is created.
// Value is secret material and must not be persisted or logged.
type Token struct {
	SessionPtr
	Value string
}

// New creates a SessionRec and its one-time 256-bit bearer token.
// Only the SHA-256 token hash is retained in the returned record.
func New(rootPtr execroot.RootPtr, spec SessionSpec) (SessionRec, Token, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SessionRec{}, Token{}, ErrTokenGenerationFailed
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	ptr := SessionPtr{RootPtr: rootPtr, SessionID: identity.New()}
	return SessionRec{
		SessionPtr: ptr,
		TokenHash:  sha256.Sum256([]byte(value)),
		CreatedAt:  spec.CreatedAt,
	}, Token{SessionPtr: ptr, Value: value}, nil
}

// Verify reports whether token matches this SessionRec.
func (rec SessionRec) Verify(token string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(hash[:], rec.TokenHash[:]) == 1
}
