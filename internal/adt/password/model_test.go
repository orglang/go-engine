package password

import (
	"errors"
	"strings"
	"testing"
)

func TestNewHashAndVerify(t *testing.T) {
	const value = "correct horse battery staple"
	hash, err := NewHash(value)
	if err != nil {
		t.Fatalf("NewHash() error = %v", err)
	}
	if !strings.HasPrefix(string(hash), "$argon2id$") {
		t.Fatal("NewHash() did not return an Argon2id hash")
	}
	if !hash.Verify(value) {
		t.Fatal("Verify() rejected the correct password")
	}
	if hash.Verify("incorrect") || hash.Verify("") {
		t.Fatal("Verify() accepted an invalid password")
	}
	other, err := NewHash(value)
	if err != nil {
		t.Fatalf("NewHash() second call error = %v", err)
	}
	if hash == other {
		t.Fatal("NewHash() reused the salt")
	}
}

func TestNewHashRejectsEmptyPassword(t *testing.T) {
	if _, err := NewHash(""); !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("NewHash(empty) error = %v, want %v", err, ErrEmptyPassword)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	if Hash("not-a-hash").Verify("password") {
		t.Fatal("Verify() accepted a malformed hash")
	}
}
