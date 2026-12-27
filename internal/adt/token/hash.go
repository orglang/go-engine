package token

import "crypto/sha256"

// Hash is the SHA-256 digest of an opaque bearer token.
type Hash [sha256.Size]byte

// HashOf computes the SHA-256 digest of t.
func HashOf(t ADT) Hash {
	return sha256.Sum256([]byte(t))
}
