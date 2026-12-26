package core

import (
	"crypto/sha256"
	"testing"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

func TestNewSession(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rootPtr := execroot.New()
	rec, token, err := New(rootPtr, SessionSpec{CreatedAt: now})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.SessionID.IsEmpty() || rec.SessionID != token.SessionID ||
		rec.ExecID != rootPtr.ExecID || rec.ExecRN != rootPtr.ExecRN ||
		token.ExecID != rootPtr.ExecID || token.ExecRN != rootPtr.ExecRN || rec.CreatedAt != now {
		t.Fatalf("unexpected SessionRec or Token: %+v %+v", rec, token)
	}
	if len(token.Value) != 43 {
		t.Fatalf("token length = %d, want 43 base64url characters", len(token.Value))
	}
	if rec.TokenHash != sha256.Sum256([]byte(token.Value)) {
		t.Fatal("stored TokenHash does not match the issued token")
	}
	if !rec.Verify(token.Value) || rec.Verify(token.Value+"x") || rec.Verify("") {
		t.Fatal("SessionRec.Verify() returned an unexpected result")
	}
}
