// Package token defines an opaque bearer token ADT.
package token

// Zero is the empty token.
const Zero ADT = ""

// ADT is an opaque token value. Treat it as secret material.
type ADT string

// New constructs a token from its encoded representation.
func New(value string) ADT {
	return ADT(value)
}

// IsEmpty reports whether the token is empty.
func (t ADT) IsEmpty() bool {
	return t == Zero
}

// String returns the encoded token value.
func (t ADT) String() string {
	return string(t)
}
