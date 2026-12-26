package core

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"time"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// Authenticate verifies a Password Cred, then creates a Session for the identity.
func (rec *AgcyRec) Authenticate(expectedRN seqnum.ADT, password string, createdAt time.Time) (SessionToken, error) {
	if err := rec.ValidateRevision(expectedRN); err != nil {
		return SessionToken{}, err
	}
	if !rec.VerifyPassword(password) {
		return SessionToken{}, ErrInvalidCredentials
	}
	return rec.createSession(createdAt)
}

// createSession generates an opaque 256-bit bearer token, stores only its SHA-256
// hash, and advances the shared AgcyRoot revision.
func (rec *AgcyRec) createSession(createdAt time.Time) (SessionToken, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SessionToken{}, ErrSessionTokenGenerationFailed
	}

	token := base64.RawURLEncoding.EncodeToString(raw)
	sessionID := identity.New()
	rec.Sessions = append(rec.Sessions, Session{
		SessionID: sessionID,
		TokenHash: sha256.Sum256([]byte(token)),
		CreatedAt: createdAt,
	})
	rec.ExecRN = rec.ExecRN.Next()

	return SessionToken{SessionID: sessionID, Token: token}, nil
}

// VerifySession matches a presented bearer token against the stored Session hashes.
// It returns the matching Session ID; raw tokens are never retained in AgcyRec.
func (rec AgcyRec) VerifySession(token string) (identity.ADT, bool) {
	if token == "" {
		return identity.ADT{}, false
	}
	hash := sha256.Sum256([]byte(token))
	for _, session := range rec.Sessions {
		if subtle.ConstantTimeCompare(hash[:], session.TokenHash[:]) == 1 {
			return session.SessionID, true
		}
	}
	return identity.ADT{}, false
}
