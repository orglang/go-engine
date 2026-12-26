package agcy

import (
	"time"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// AddCred adds a credential and advances the shared AgcyRoot revision.
func (rec *AgcyRec) AddCred(expectedRN seqnum.ADT, spec execcred.CredSpec, createdAt time.Time) (identity.ADT, error) {
	if err := rec.ValidateRevision(expectedRN); err != nil {
		return identity.ADT{}, err
	}
	cred, err := execcred.New(rec.RootPtr, spec, createdAt)
	if err != nil {
		return identity.ADT{}, err
	}
	rec.Creds = append(rec.Creds, cred)
	rec.ExecRN = rec.ExecRN.Next()
	return cred.CredID, nil
}

// VerifyPassword reports whether any Password Cred on the identity matches.
func (rec AgcyRec) VerifyPassword(password string) bool {
	for _, cred := range rec.Creds {
		if cred.VerifyPassword(password) {
			return true
		}
	}
	return false
}
