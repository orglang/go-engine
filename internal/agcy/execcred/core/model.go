// Package core defines authentication credentials owned by an AgcyRoot.
package core

import (
	"time"

	adtpassword "orglang/go-engine/internal/adt/password"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)


// CredType identifies the authentication method represented by a Cred.
type CredType string

const (
	// PasswordCred identifies a password authentication method.
	PasswordCred CredType = "password"
)

// CredPtr identifies a credential within an AgcyRoot.
type CredPtr struct {
	execroot.RootPtr
	CredID identity.ADT
}

// CredSpec contains the data required to create a credential.
type CredSpec struct {
	CredType CredType
	Password string
}

// CredRec is the persisted state of a credential.
type CredRec struct {
	CredPtr
	CredType     CredType
	PasswordHash adtpassword.Hash
	CreatedAt    time.Time
}

// New creates a credential from its specification.
// Plaintext passwords are never retained in the returned record.
func New(rootPtr execroot.RootPtr, spec CredSpec, createdAt time.Time) (CredRec, error) {
	if spec.CredType != PasswordCred {
		return CredRec{}, ErrUnsupportedCredType
	}
	if spec.Password == "" {
		return CredRec{}, ErrEmptyPassword
	}
	hash, err := adtpassword.NewHash(spec.Password)
	if err != nil {
		return CredRec{}, err
	}
	return CredRec{
		CredPtr:      CredPtr{RootPtr: rootPtr, CredID: identity.New()},
		CredType:     spec.CredType,
		PasswordHash: hash,
		CreatedAt:    createdAt,
	}, nil
}

// VerifyPassword reports whether this Password Cred matches password.
func (rec CredRec) VerifyPassword(password string) bool {
	return password != "" && rec.CredType == PasswordCred && rec.PasswordHash.Verify(password)
}
