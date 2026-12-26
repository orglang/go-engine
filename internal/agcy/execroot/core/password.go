package core

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

const (
	passwordMemory      = 64 * 1024
	passwordIterations  = 3
	passwordParallelism = 2
	passwordSaltSize    = 16
	passwordKeySize     = 32
)

const passwordHashParams = "m=65536,t=3,p=2"

// AddPasswordCred adds a Password Cred and advances the shared AgcyRoot revision.
func (rec *AgcyRec) AddPasswordCred(expectedRN seqnum.ADT, password string, createdAt time.Time) (identity.ADT, error) {
	if err := rec.ValidateRevision(expectedRN); err != nil {
		return identity.ADT{}, err
	}
	if password == "" {
		return identity.ADT{}, ErrEmptyPassword
	}
	encoded, err := hashPassword(password)
	if err != nil {
		return identity.ADT{}, ErrPasswordHashFailed
	}

	id := identity.New()
	rec.Creds = append(rec.Creds, Cred{
		CredID:       id,
		CredType:     PasswordCred,
		PasswordHash: encoded,
		CreatedAt:    createdAt,
	})
	rec.ExecRN = rec.ExecRN.Next()
	return id, nil
}

// VerifyPassword reports whether any Password Cred on the identity matches.
func (rec AgcyRec) VerifyPassword(password string) bool {
	if password == "" {
		return false
	}
	for _, cred := range rec.Creds {
		if cred.CredType == PasswordCred && verifyPasswordHash(cred.PasswordHash, password) {
			return true
		}
	}
	return false
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, passwordSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", ErrPasswordHashFailed
	}
	hash := argon2.IDKey([]byte(password), salt, passwordIterations, passwordMemory, passwordParallelism, passwordKeySize)
	return fmt.Sprintf("$argon2id$v=%d$%s$%s$%s",
		argon2.Version,
		passwordHashParams,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func verifyPasswordHash(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" ||
		parts[2] != "v=19" || parts[3] != passwordHashParams {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != passwordSaltSize {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != passwordKeySize {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, passwordIterations, passwordMemory, passwordParallelism, passwordKeySize)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
