package core

import "orglang/go-engine/internal/adt/password"

// ProofSpec is a proof supplied for a credential operation.
// Implementations are restricted to this package.
type ProofSpec interface {
	isProofSpec()
}

// PasswordProofSpec proves knowledge of a Password Cred.
type PasswordProofSpec struct {
	Password string
}

func (PasswordProofSpec) isProofSpec() {}

// ProofRec is the persisted proof data for a Cred.
// Implementations are restricted to this package.
type ProofRec interface {
	isProofRec()
}

// PasswordProofRec stores the verifier for a Password Cred.
type PasswordProofRec struct {
	PasswordHash password.Hash
}

func (PasswordProofRec) isProofRec() {}
