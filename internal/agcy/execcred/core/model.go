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
	execroot "orglang/go-engine/internal/adt/execroot/core"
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

// CredPtr identifies a credential within an AgcyRoot.
type CredPtr struct {
	execroot.RootPtr
	CredID identity.ADT
}

// CredSpec contains the data required to create a credential.
type CredSpec struct {
	CredType CredType
	Password string
}

// CredRec is the persisted state of a credential.
type CredRec struct {
	CredPtr
	CredType     CredType
	PasswordHash string
	CreatedAt    time.Time
}

// New creates a credential from its specification.
// Plaintext passwords are never retained in the returned record.
func New(rootPtr execroot.RootPtr, spec CredSpec, createdAt time.Time) (CredRec, error) {
	if spec.CredType != PasswordCred {
		return CredRec{}, ErrUnsupportedCredType
	}
	if spec.Password == "" {
		return CredRec{}, ErrEmptyPassword
	}
	hash, err := hashPassword(spec.Password)
	if err != nil {
		return CredRec{}, err
	}
	return CredRec{
		CredPtr:      CredPtr{RootPtr: rootPtr, CredID: identity.New()},
		CredType:     spec.CredType,
		PasswordHash: hash,
		CreatedAt:    createdAt,
	}, nil
}

// VerifyPassword reports whether this Password Cred matches password.
func (rec CredRec) VerifyPassword(password string) bool {
	return password != "" && rec.CredType == PasswordCred && verifyPasswordHash(rec.PasswordHash, password)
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
