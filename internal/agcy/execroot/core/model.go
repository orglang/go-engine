// Package core defines the AgcyRoot identity aggregate and its child entities.
package core

import (
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// CredType identifies the authentication method represented by a Cred.
type CredType string

const (
	// PasswordCred identifies a password authentication method.
	PasswordCred CredType = "password"
)

// Cred is an authentication method owned by one human identity.
type Cred struct {
	CredID       identity.ADT
	CredType     CredType
	// PasswordHash is an Argon2id PHC string; plaintext passwords are never stored.
	PasswordHash string
	CreatedAt    time.Time
}

// Session is an authenticated interaction owned by one AgcyRoot.
type Session struct {
	SessionID identity.ADT
	// TokenHash is the SHA-256 digest of the opaque bearer token.
	TokenHash [32]byte
	CreatedAt time.Time
}

// AgcyRec is the current state of one human identity aggregate.
// Creds and Sessions are child entities and share the aggregate's ExecRN.
type AgcyRec struct {
	execroot.RootRec
	Creds    []Cred
	Sessions []Session
}

// ValidateRevision checks the expected optimistic-concurrency revision.
func (rec AgcyRec) ValidateRevision(expected seqnum.ADT) error {
	if rec.ExecRN != expected {
		return ErrConcurrentModification
	}
	return nil
}

// SessionToken is returned once when a Session is created.
// Token is secret material and must not be persisted or logged.
type SessionToken struct {
	SessionID identity.ADT
	Token     string
}

// NewWithPassword creates an AgcyRoot with its initial Password Cred.
func NewWithPassword(password string, createdAt time.Time) (AgcyRec, error) {
	if password == "" {
		return AgcyRec{}, ErrEmptyPassword
	}
	hash, err := hashPassword(password)
	if err != nil {
		return AgcyRec{}, err
	}
	rec := New()
	rec.Creds = append(rec.Creds, Cred{
		CredID:       identity.New(),
		CredType:     PasswordCred,
		PasswordHash: hash,
		CreatedAt:    createdAt,
	})
	return rec, nil
}

// New creates an empty AgcyRoot with a new shared aggregate identity.
func New() AgcyRec {
	return AgcyRec{
		RootRec: execroot.RootRec{RootPtr: execroot.New()},
		Creds:    []Cred{},
		Sessions: []Session{},
	}
}
