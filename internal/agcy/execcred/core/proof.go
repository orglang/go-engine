package core

// ProofSpec is a proof supplied for a credential operation.
// Implementations are restricted to this package.
type ProofSpec interface {
	isProof()
}

// PasswordProofSpec proves knowledge of a Password Cred.
type PasswordProofSpec struct {
	Password string
}

func (PasswordProofSpec) isProof() {}
