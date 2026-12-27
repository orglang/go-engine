package core

import (
	"errors"
	"strings"
	"testing"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/symbol"
)

func TestNewPasswordCred(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rootPtr := execroot.New()
	credSN := symbol.ADT("password")
	rec, err := New(rootPtr, CredSpec{
		CredSN: credSN,
		Spec:   PasswordProofSpec{Password: "correct horse battery staple"},
	}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.CredID.IsEmpty() || rec.ExecID != rootPtr.ExecID || rec.ExecRN != rootPtr.ExecRN ||
		rec.CredSN != credSN || !rec.CreatedAt.Equal(now) {
		t.Fatalf("unexpected CredRec: %+v", rec)
	}
	proof, ok := rec.Proof.(PasswordProofRec)
	if !ok {
		t.Fatalf("CredRec.Proof type = %T, want PasswordProofRec", rec.Proof)
	}
	if strings.HasPrefix(string(proof.PasswordHash), "correct horse battery staple") || !strings.HasPrefix(string(proof.PasswordHash), "$argon2id$") {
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
	if _, err := New(rootPtr, CredSpec{
		CredSN: symbol.ADT("password"),
		Spec:   PasswordProofSpec{},
	}, now); !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("New(empty password) error = %v, want %v", err, ErrEmptyPassword)
	}
	if _, err := New(rootPtr, CredSpec{CredSN: symbol.ADT("passkey")}, now); !errors.Is(err, ErrUnsupportedCredSpec) {
		t.Fatalf("New(unsupported spec) error = %v, want %v", err, ErrUnsupportedCredSpec)
	}
}
