// Package core defines authentication credentials owned by an AgcyRoot.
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
)

const (
	passwordMemory      = 64 * 1024
	passwordIterations  = 3
	passwordParallelism = 2
	passwordSaltSize    = 16
	passwordKeySize     = 32
)

const passwordHashParams = "m=65536,t=3,p=2"

// CredType identifies the authentication method represented by a Cred.
type CredType string

const (
	// PasswordCred identifies a password authentication method.
	PasswordCred CredType = "password"
)

// Cred is an authentication method owned by one human identity.
type Cred struct {
	CredID       identity.ADT
	CredType     CredType
	// PasswordHash is an Argon2id PHC string; plaintext passwords are never stored.
	PasswordHash string
	CreatedAt    time.Time
}

// NewPassword creates a Password Cred with an Argon2id password hash.
func NewPassword(password string, createdAt time.Time) (Cred, error) {
	if password == "" {
		return Cred{}, ErrEmptyPassword
	}
	hash, err := hashPassword(password)
	if err != nil {
		return Cred{}, err
	}
	return Cred{
		CredID:       identity.New(),
		CredType:     PasswordCred,
		PasswordHash: hash,
		CreatedAt:    createdAt,
	}, nil
}

// VerifyPassword reports whether this Password Cred matches password.
func (cred Cred) VerifyPassword(password string) bool {
	return password != "" && cred.CredType == PasswordCred && verifyPasswordHash(cred.PasswordHash, password)
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, passwordSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", ErrHashFailed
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
