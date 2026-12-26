package core

import (
	"errors"
	"testing"
)

func TestNew(t *testing.T) {
	rec := New()
	if rec.ExecID.IsEmpty() || rec.ExecRN == 0 {
		t.Fatal("New() returned an invalid aggregate identity or revision")
	}
	if rec.Creds == nil || rec.Sessions == nil {
		t.Fatal("New() must initialize child collections")
	}
}

func TestValidateRevision(t *testing.T) {
	rec := New()
	if err := rec.ValidateRevision(rec.ExecRN); err != nil {
		t.Fatalf("ValidateRevision(current) error = %v", err)
	}
	if err := rec.ValidateRevision(rec.ExecRN.Next()); !errors.Is(err, ErrConcurrentModification) {
		t.Fatalf("ValidateRevision(stale) error = %v, want %v", err, ErrConcurrentModification)
	}
}
