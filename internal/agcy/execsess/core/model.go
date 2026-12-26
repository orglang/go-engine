// Package core defines authenticated sessions owned by an AgcyRoot.
package core

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/token"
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
	TokenHash token.Hash
	CreatedAt time.Time
}

// New creates a SessRec and its one-time 256-bit bearer token.
// Only the SHA-256 token hash is retained in the returned record.
func New(rootPtr execroot.RootPtr, spec SessSpec) (SessRec, token.ADT, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SessRec{}, token.Zero, ErrTokenGenerationFailed
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	sessTkn := token.New(value)
	ptr := SessPtr{RootPtr: rootPtr, SessID: identity.New()}
	return SessRec{
		SessPtr:   ptr,
		TokenHash: token.HashOf(sessTkn),
		CreatedAt: spec.CreatedAt,
	}, sessTkn, nil
}

// Verify reports whether sessTkn matches this SessRec.
func (rec SessRec) Verify(sessTkn token.ADT) bool {
	if sessTkn.IsEmpty() {
		return false
	}
	hash := token.HashOf(sessTkn)
	return subtle.ConstantTimeCompare(hash[:], rec.TokenHash[:]) == 1
}
