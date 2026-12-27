// Package core defines authentication credentials owned by an AgcyRoot.
package core

import (
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	adtpassword "orglang/go-engine/internal/adt/password"
	"orglang/go-engine/internal/adt/symbol"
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

// CredSpec contains the symbolic name and method-specific data for a Cred.
type CredSpec struct {
	CredSN symbol.ADT
	Spec   ProofSpec
}

// CredRec is the persisted state of a credential.
type CredRec struct {
	CredPtr
	CredSN       symbol.ADT
	CredType     CredType
	PasswordHash adtpassword.Hash
	CreatedAt    time.Time
}

// New creates a credential from its specification.
// Plaintext passwords are never retained in the returned record.
func New(rootPtr execroot.RootPtr, spec CredSpec, createdAt time.Time) (CredRec, error) {
	var (
		credType CredType
		password string
	)
	switch proof := spec.Spec.(type) {
	case PasswordProofSpec:
		credType = PasswordCred
		password = proof.Password
	default:
		return CredRec{}, ErrUnsupportedCredSpec
	}
	if password == "" {
		return CredRec{}, ErrEmptyPassword
	}
	hash, err := adtpassword.NewHash(password)
	if err != nil {
		return CredRec{}, err
	}
	return CredRec{
		CredPtr:      CredPtr{RootPtr: rootPtr, CredID: identity.New()},
		CredSN:       spec.CredSN,
		CredType:     credType,
		PasswordHash: hash,
		CreatedAt:    createdAt,
	}, nil
}

// VerifyPassword reports whether this Password Cred matches password.
func (rec CredRec) VerifyPassword(password string) bool {
	return password != "" && rec.CredType == PasswordCred && rec.PasswordHash.Verify(password)
}
