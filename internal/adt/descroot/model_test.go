package descroot

import (
	"testing"

	"orglang/go-engine/internal/adt/uniqsym"
)

func TestNew(t *testing.T) {
	t.Parallel()

	ref := New()
	if ref.DescID.IsEmpty() || ref.DescRN == 0 {
		t.Fatalf("New() = %#v, want non-empty identity and revision", ref)
	}
}

func TestTypeQN(t *testing.T) {
	t.Parallel()

	ns, err := uniqsym.ConvertFromString("org.example")
	if err != nil {
		t.Fatal(err)
	}
	if got := uniqsym.ConvertToString(TypeQN(ns, "Address")); got != "org.example.Address" {
		t.Fatalf("TypeQN() = %q, want org.example.Address", got)
	}
	if got := uniqsym.ConvertToString(TypeQN(uniqsym.ADT{}, "Address")); got != "Address" {
		t.Fatalf("TypeQN() = %q, want Address", got)
	}
}
