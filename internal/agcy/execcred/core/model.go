// Package core defines authentication credentials owned by an AgcyRoot.
package core

import (
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/password"
	"orglang/go-engine/internal/adt/symbol"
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
	CredSN    symbol.ADT
	Proof     ProofRec
	CreatedAt time.Time
}

// New creates a credential from its specification.
// Plaintext passwords are never retained in the returned record.
func New(rootPtr execroot.RootPtr, spec CredSpec, createdAt time.Time) (CredRec, error) {
	var proofRec ProofRec
	switch proof := spec.Spec.(type) {
	case PasswordProofSpec:
		if proof.Password == "" {
			return CredRec{}, ErrEmptyPassword
		}
		hash, err := password.NewHash(proof.Password)
		if err != nil {
			return CredRec{}, err
		}
		proofRec = PasswordProofRec{PasswordHash: hash}
	default:
		return CredRec{}, ErrUnsupportedCredSpec
	}
	return CredRec{
		CredPtr:   CredPtr{RootPtr: rootPtr, CredID: identity.New()},
		CredSN:    spec.CredSN,
		Proof:     proofRec,
		CreatedAt: createdAt,
	}, nil
}

// VerifyPassword reports whether this Password Cred matches password.
func (rec CredRec) VerifyPassword(plainPassword string) bool {
	switch proof := rec.Proof.(type) {
	case PasswordProofRec:
		return plainPassword != "" && proof.PasswordHash.Verify(plainPassword)
	default:
		return false
	}
}
