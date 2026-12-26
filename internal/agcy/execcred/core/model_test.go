package core

import (
	"errors"
	"strings"
	"testing"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

func TestNewPasswordCred(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rootPtr := execroot.New()
	rec, err := New(rootPtr, CredSpec{CredType: PasswordCred, Password: "correct horse battery staple"}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.CredID.IsEmpty() || rec.ExecID != rootPtr.ExecID || rec.ExecRN != rootPtr.ExecRN ||
		rec.CredType != PasswordCred || !rec.CreatedAt.Equal(now) {
		t.Fatalf("unexpected CredRec: %+v", rec)
	}
	if strings.HasPrefix(string(rec.PasswordHash), "correct horse battery staple") || !strings.HasPrefix(string(rec.PasswordHash), "$argon2id$") {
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
	rootPtr := execroot.New()
	if _, err := New(rootPtr, CredSpec{CredType: PasswordCred}, now); !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("New(empty password) error = %v, want %v", err, ErrEmptyPassword)
	}
	if _, err := New(rootPtr, CredSpec{CredType: "passkey"}, now); !errors.Is(err, ErrUnsupportedCredType) {
		t.Fatalf("New(unsupported type) error = %v, want %v", err, ErrUnsupportedCredType)
	}
}
