package agcy

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
)

func TestNew(t *testing.T) {
	rec, err := New(AgcySpec{}, time.Now())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.ExecID.IsEmpty() || rec.ExecRN == 0 {
		t.Fatal("New() returned an invalid aggregate identity or revision")
	}
	if rec.Creds == nil || rec.Sessions == nil {
		t.Fatal("New() must initialize child collections")
	}
}

func TestCredLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec, err := New(AgcySpec{}, now)
	if err != nil {
		t.Fatal(err)
	}
	initialRN := rec.ExecRN
	spec := execcred.CredSpec{CredType: execcred.PasswordCred, Password: "correct horse battery staple"}

	if _, err := rec.AddCred(initialRN.Next(), spec, now); err != ErrConcurrentModification {
		t.Fatalf("AddCred(stale revision) error = %v, want %v", err, ErrConcurrentModification)
	}
	if _, err := rec.AddCred(initialRN, execcred.CredSpec{CredType: execcred.PasswordCred}, now); err != execcred.ErrEmptyPassword {
		t.Fatalf("AddCred(empty password) error = %v, want %v", err, execcred.ErrEmptyPassword)
	}
	if rec.ExecRN != initialRN || len(rec.Creds) != 0 {
		t.Fatal("failed Cred addition changed the AgcyRoot")
	}

	id, err := rec.AddCred(initialRN, spec, now)
	if err != nil {
		t.Fatalf("AddCred() error = %v", err)
	}
	if id.IsEmpty() || rec.ExecRN != initialRN.Next() || len(rec.Creds) != 1 {
		t.Fatal("AddCred() did not add the Cred and advance the revision")
	}
	cred := rec.Creds[0]
	if cred.ExecID != rec.ExecID || cred.ExecRN != rec.ExecRN-1 {
		t.Fatal("CredPtr does not identify its owning AgcyRoot at the creation revision")
	}
	if cred.CredType != execcred.PasswordCred || cred.CreatedAt != now ||
		cred.PasswordHash == spec.Password || !strings.HasPrefix(cred.PasswordHash, "$argon2id$") {
		t.Fatalf("unexpected CredRec: %+v", cred)
	}
	if !rec.VerifyPassword(spec.Password) || rec.VerifyPassword("incorrect") {
		t.Fatal("VerifyPassword() returned an unexpected result")
	}
}

func TestAuthenticateSessionTokenExchange(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rec, err := New(AgcySpec{Creds: []execcred.CredSpec{{CredType: execcred.PasswordCred, Password: "session-password"}}}, now)
	if err != nil {
		t.Fatal(err)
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
	if issued.SessionID.IsEmpty() || len(issued.Value) != 43 {
		t.Fatal("Authenticate() returned an invalid session token")
	}
	if rec.ExecRN != initialRN.Next() || len(rec.Sessions) != 1 {
		t.Fatal("Authenticate() did not add a Session and advance the revision")
	}

	session := rec.Sessions[0]
	if session.SessionID != issued.SessionID || session.ExecID != rec.ExecID ||
		session.ExecRN != initialRN || issued.ExecID != rec.ExecID || issued.ExecRN != initialRN ||
		session.CreatedAt != now || session.TokenHash != sha256.Sum256([]byte(issued.Value)) {
		t.Fatalf("unexpected SessionRec or Token: %+v %+v", session, issued)
	}
	if strings.Contains(fmt.Sprintf("%+v", rec), issued.Value) {
		t.Fatal("raw bearer token was persisted")
	}
	if id, ok := rec.VerifySession(issued.Value); !ok || id != issued.SessionID {
		t.Fatal("VerifySession() did not recognize the issued token")
	}
	if _, ok := rec.VerifySession(issued.Value + "x"); ok {
		t.Fatal("VerifySession() accepted an invalid token")
	}
	if _, ok := rec.VerifySession(""); ok {
		t.Fatal("VerifySession() accepted an empty token")
	}
}

func TestNewWithInitialPassword(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	spec := AgcySpec{Creds: []execcred.CredSpec{{CredType: execcred.PasswordCred, Password: "initial-password"}}}
	rec, err := New(spec, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.ExecRN != 1 || len(rec.Creds) != 1 || !rec.VerifyPassword("initial-password") {
		t.Fatal("New() did not create the initial Password Cred")
	}
	if rec.Creds[0].CreatedAt != now || rec.Creds[0].ExecID != rec.ExecID || rec.Creds[0].ExecRN != rec.ExecRN {
		t.Fatalf("initial CredPtr does not reference its AgcyRoot: %+v", rec.Creds[0].CredPtr)
	}
}

func TestValidateRevision(t *testing.T) {
	rec, err := New(AgcySpec{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.ValidateRevision(rec.ExecRN); err != nil {
		t.Fatalf("ValidateRevision(current) error = %v", err)
	}
	if err := rec.ValidateRevision(rec.ExecRN.Next()); err != ErrConcurrentModification {
		t.Fatalf("ValidateRevision(stale) error = %v, want %v", err, ErrConcurrentModification)
	}
}
