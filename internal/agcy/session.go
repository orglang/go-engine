package agcy

import (
	"time"

	execsess "orglang/go-engine/internal/agcy/execsess/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// Authenticate verifies a Password Cred, then creates a Session for the identity.
func (rec *AgcyRec) Authenticate(expectedRN seqnum.ADT, password string, createdAt time.Time) (execsess.Token, error) {
	if err := rec.ValidateRevision(expectedRN); err != nil {
		return execsess.Token{}, err
	}
	if !rec.VerifyPassword(password) {
		return execsess.Token{}, ErrInvalidCredentials
	}
	session, token, err := execsess.New(rec.RootPtr, execsess.SessionSpec{CreatedAt: createdAt})
	if err != nil {
		return execsess.Token{}, err
	}
	rec.Sessions = append(rec.Sessions, session)
	rec.ExecRN = rec.ExecRN.Next()
	return token, nil
}

// VerifySession matches a presented bearer token against the stored Session hashes.
func (rec AgcyRec) VerifySession(token string) (identity.ADT, bool) {
	for _, session := range rec.Sessions {
		if session.Verify(token) {
			return session.SessionID, true
		}
	}
	return identity.ADT{}, false
}
