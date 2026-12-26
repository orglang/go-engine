package core

import (
	"crypto/sha256"
	"testing"
	"time"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/token"
)

func TestNewSess(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	rootPtr := execroot.New()
	rec, sessTkn, err := New(rootPtr, SessSpec{CreatedAt: now})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if rec.SessID.IsEmpty() || sessTkn.IsEmpty() ||
		rec.ExecID != rootPtr.ExecID || rec.ExecRN != rootPtr.ExecRN || rec.CreatedAt != now {
		t.Fatalf("unexpected SessRec or SessTkn: %+v %q", rec, sessTkn)
	}
	if len(sessTkn.String()) != 43 {
		t.Fatalf("token length = %d, want 43 base64url characters", len(sessTkn.String()))
	}
	if rec.TokenHash != sha256.Sum256([]byte(sessTkn.String())) {
		t.Fatal("stored TokenHash does not match the issued token")
	}
	if !rec.Verify(sessTkn) || rec.Verify(token.New(sessTkn.String()+"x")) || rec.Verify(token.Zero) {
		t.Fatal("SessRec.Verify() returned an unexpected result")
	}
	if token.New(sessTkn.String()) != sessTkn {
		t.Fatal("token round-trip changed its value")
	}
}
