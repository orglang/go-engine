// Package password provides secure password hashing and verification.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024
	iterations  = 3
	parallelism = 2
	saltSize    = 16
	keySize     = 32
)

const hashParams = "m=65536,t=3,p=2"

// Hash is an encoded Argon2id password hash, including its salt and parameters.
type Hash string

// NewHash hashes password using Argon2id with a cryptographically random salt.
func NewHash(password string) (Hash, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}

	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", ErrHashFailed
	}
	key := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keySize)
	encoded := fmt.Sprintf("$argon2id$v=%d$%s$%s$%s",
		argon2.Version,
		hashParams,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
	return Hash(encoded), nil
}

// Verify reports whether password matches h.
func (h Hash) Verify(password string) bool {
	if password == "" {
		return false
	}
	parts := strings.Split(string(h), "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" ||
		parts[2] != fmt.Sprintf("v=%d", argon2.Version) || parts[3] != hashParams {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != saltSize {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != keySize {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keySize)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
