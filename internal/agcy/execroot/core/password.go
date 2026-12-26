package core

import (
	"time"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// AddPasswordCred adds a Password Cred and advances the shared AgcyRoot revision.
func (rec *AgcyRec) AddPasswordCred(expectedRN seqnum.ADT, password string, createdAt time.Time) (identity.ADT, error) {
	if err := rec.ValidateRevision(expectedRN); err != nil {
		return identity.ADT{}, err
	}
	cred, err := execcred.NewPassword(password, createdAt)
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
