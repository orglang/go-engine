package core

import (
	"crypto/sha256"
	"testing"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

func TestNewSess(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rootPtr := execroot.New()
	rec, token, err := New(rootPtr, SessSpec{CreatedAt: now})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.SessID.IsEmpty() || rec.SessID != token.SessID ||
		rec.ExecID != rootPtr.ExecID || rec.ExecRN != rootPtr.ExecRN ||
		token.ExecID != rootPtr.ExecID || token.ExecRN != rootPtr.ExecRN || rec.CreatedAt != now {
		t.Fatalf("unexpected SessRec or SessToken: %+v %+v", rec, token)
	}
	if len(token.Value) != 43 {
		t.Fatalf("token length = %d, want 43 base64url characters", len(token.Value))
	}
	if rec.TokenHash != sha256.Sum256([]byte(token.Value)) {
		t.Fatal("stored TokenHash does not match the issued token")
	}
	if !rec.Verify(token.Value) || rec.Verify(token.Value+"x") || rec.Verify("") {
		t.Fatal("SessRec.Verify() returned an unexpected result")
	}
}
