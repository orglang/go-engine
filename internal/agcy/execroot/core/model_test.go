package core

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	rec := New()
	if rec.ExecID.IsEmpty() {
		t.Fatal("New() returned an empty aggregate identity")
	}
	if rec.ExecRN == 0 {
		t.Fatal("New() returned a zero aggregate revision")
	}
	if rec.Creds == nil || rec.Sessions == nil {
		t.Fatal("New() must initialize child collections")
	}
}

func TestPasswordCred(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec := New()
	initialRN := rec.ExecRN

	if _, err := rec.AddPasswordCred(rec.ExecRN, "", now); err != ErrEmptyPassword {
		t.Fatalf("AddPasswordCred(empty) error = %v, want %v", err, ErrEmptyPassword)
	}
	if rec.ExecRN != initialRN {
		t.Fatal("failed Cred addition changed aggregate revision")
	}
	if _, err := rec.AddPasswordCred(initialRN.Next(), "stale-password", now); err != ErrConcurrentModification {
		t.Fatalf("AddPasswordCred(stale revision) error = %v, want %v", err, ErrConcurrentModification)
	}

	id, err := rec.AddPasswordCred(rec.ExecRN, "correct horse battery staple", now)
	if err != nil {
		t.Fatalf("AddPasswordCred() error = %v", err)
	}
	if id.IsEmpty() {
		t.Fatal("AddPasswordCred() returned an empty Cred ID")
	}
	if rec.ExecRN != initialRN.Next() {
		t.Fatalf("revision = %d, want %d", rec.ExecRN, initialRN.Next())
	}
	if len(rec.Creds) != 1 {
		t.Fatalf("Cred count = %d, want 1", len(rec.Creds))
	}
	cred := rec.Creds[0]
	if cred.CredType != PasswordCred || cred.CreatedAt != now {
		t.Fatalf("unexpected Cred metadata: %+v", cred)
	}
	if cred.PasswordHash == "correct horse battery staple" || !strings.HasPrefix(cred.PasswordHash, "$argon2id$") {
		t.Fatal("password was not stored as an Argon2id hash")
	}
	if !rec.VerifyPassword("correct horse battery staple") {
		t.Fatal("VerifyPassword() rejected the correct password")
	}
	if rec.VerifyPassword("incorrect") {
		t.Fatal("VerifyPassword() accepted an incorrect password")
	}
}

func TestSessionTokenExchange(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec := New()
	if _, err := rec.AddPasswordCred(rec.ExecRN, "session-password", now); err != nil {
		t.Fatalf("AddPasswordCred() error = %v", err)
	}
	initialRN := rec.ExecRN

	if _, err := rec.Authenticate(initialRN.Next(), "session-password", now); err != ErrConcurrentModification {
		t.Fatalf("Authenticate(stale revision) error = %v, want %v", err, ErrConcurrentModification)
	}
	if _, err := rec.Authenticate(initialRN, "wrong-password", now); err != ErrInvalidCredentials {
		t.Fatalf("Authenticate(wrong password) error = %v, want %v", err, ErrInvalidCredentials)
	}
	if rec.ExecRN != initialRN || len(rec.Sessions) != 0 {
		t.Fatal("failed authentication changed the AgcyRoot")
	}

	issued, err := rec.Authenticate(initialRN, "session-password", now)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if issued.SessionID.IsEmpty() {
		t.Fatal("CreateSession() returned an empty Session ID")
	}
	if len(issued.Token) != 43 {
		t.Fatalf("token length = %d, want 43 base64url characters", len(issued.Token))
	}
	if rec.ExecRN != initialRN.Next() {
		t.Fatalf("revision = %d, want %d", rec.ExecRN, initialRN.Next())
	}
	if len(rec.Sessions) != 1 {
		t.Fatalf("Session count = %d, want 1", len(rec.Sessions))
	}

	session := rec.Sessions[0]
	if session.SessionID != issued.SessionID || session.CreatedAt != now {
		t.Fatalf("unexpected Session metadata: %+v", session)
	}
	if session.TokenHash != sha256.Sum256([]byte(issued.Token)) {
		t.Fatal("stored TokenHash does not match the issued token")
	}
	if strings.Contains(fmt.Sprintf("%+v", rec), issued.Token) {
		t.Fatal("raw bearer token was persisted")
	}
	if id, ok := rec.VerifySession(issued.Token); !ok || id != issued.SessionID {
		t.Fatal("VerifySession() did not recognize the issued token")
	}
	if _, ok := rec.VerifySession(issued.Token + "x"); ok {
		t.Fatal("VerifySession() accepted an invalid token")
	}
	if _, ok := rec.VerifySession(""); ok {
		t.Fatal("VerifySession() accepted an empty token")
	}
}

func TestVerifyPasswordWithMultipleCreds(t *testing.T) {
	rec := New()
	if _, err := rec.AddPasswordCred(rec.ExecRN, "first-password", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := rec.AddPasswordCred(rec.ExecRN, "second-password", time.Now()); err != nil {
		t.Fatal(err)
	}
	if !rec.VerifyPassword("first-password") || !rec.VerifyPassword("second-password") {
		t.Fatal("VerifyPassword() must recognize each registered Password Cred")
	}
}

func TestVerifyPasswordRejectsMalformedHash(t *testing.T) {
	if verifyPasswordHash("not-a-hash", "password") {
		t.Fatal("verifyPasswordHash() accepted a malformed hash")
	}
	if verifyPasswordHash("$argon2id$v=19$m=65536,t=3,p=2$bad$bad", "password") {
		t.Fatal("verifyPasswordHash() accepted malformed hash components")
	}
}

func TestValidateRevision(t *testing.T) {
	rec := New()
	if err := rec.ValidateRevision(rec.ExecRN); err != nil {
		t.Fatalf("ValidateRevision(current) error = %v", err)
	}
	if err := rec.ValidateRevision(rec.ExecRN.Next()); err != ErrConcurrentModification {
		t.Fatalf("ValidateRevision(stale) error = %v, want %v", err, ErrConcurrentModification)
	}
}

func TestNewWithPassword(t *testing.T) {
	if _, err := NewWithPassword("", time.Now()); err != ErrEmptyPassword {
		t.Fatalf("NewWithPassword(empty) error = %v, want %v", err, ErrEmptyPassword)
	}
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec, err := NewWithPassword("initial-password", now)
	if err != nil {
		t.Fatalf("NewWithPassword() error = %v", err)
	}
	if rec.ExecRN != 1 {
		t.Fatalf("initial revision = %d, want 1", rec.ExecRN)
	}
	if len(rec.Creds) != 1 || !rec.VerifyPassword("initial-password") {
		t.Fatal("NewWithPassword() did not create the initial Password Cred")
	}
	if rec.Creds[0].CreatedAt != now {
		t.Fatalf("Cred CreatedAt = %v, want %v", rec.Creds[0].CreatedAt, now)
	}
}
