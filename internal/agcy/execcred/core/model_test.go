package core

import (
	"strings"
	"testing"
	"time"
)

func TestNewPasswordCred(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec, err := New(CredSpec{CredType: PasswordCred, Password: "correct horse battery staple"}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.CredID.IsEmpty() || rec.CredType != PasswordCred || rec.CreatedAt != now {
		t.Fatalf("unexpected CredRec: %+v", rec)
	}
	if rec.PasswordHash == "correct horse battery staple" || !strings.HasPrefix(rec.PasswordHash, "$argon2id$") {
		t.Fatal("password was not stored as an Argon2id hash")
	}
	if !rec.VerifyPassword("correct horse battery staple") {
		t.Fatal("VerifyPassword() rejected the correct password")
	}
	if rec.VerifyPassword("incorrect") || rec.VerifyPassword("") {
		t.Fatal("VerifyPassword() accepted an invalid password")
	}
}

func TestNewCredRejectsInvalidSpec(t *testing.T) {
	now := time.Now()
	if _, err := New(CredSpec{CredType: PasswordCred}, now); err != ErrEmptyPassword {
		t.Fatalf("New(empty password) error = %v, want %v", err, ErrEmptyPassword)
	}
	if _, err := New(CredSpec{CredType: "passkey"}, now); err != ErrUnsupportedCredType {
		t.Fatalf("New(unsupported type) error = %v, want %v", err, ErrUnsupportedCredType)
	}
}
