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

// SessPtr identifies an authenticated session within an AgcyRoot.
type SessPtr struct {
	execroot.RootPtr
	SessID identity.ADT
}

// SessSpec contains the data required to create a session.
type SessSpec struct {
	CreatedAt time.Time
}

// SessRec is the persisted state of an authenticated session.
type SessRec struct {
	SessPtr
	TokenHash [32]byte
	CreatedAt time.Time
}

// SessToken is returned once when a Sess is created.
// Value is secret material and must not be persisted or logged.
type SessToken struct {
	SessPtr
	Value string
}

// New creates a SessRec and its one-time 256-bit bearer token.
// Only the SHA-256 token hash is retained in the returned record.
func New(rootPtr execroot.RootPtr, spec SessSpec) (SessRec, SessToken, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SessRec{}, SessToken{}, ErrTokenGenerationFailed
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	ptr := SessPtr{RootPtr: rootPtr, SessID: identity.New()}
	return SessRec{
		SessPtr:   ptr,
		TokenHash: sha256.Sum256([]byte(value)),
		CreatedAt: spec.CreatedAt,
	}, SessToken{SessPtr: ptr, Value: value}, nil
}

// Verify reports whether token matches this SessRec.
func (rec SessRec) Verify(token string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(hash[:], rec.TokenHash[:]) == 1
}
