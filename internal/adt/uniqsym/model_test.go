package uniqsym

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
)

func TestNewRejectsEmptySymbol(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New(symbol.Zero) did not panic")
		}
	}()
	New(symbol.Zero)
}

func TestNewRejectsEmptyNamespace(t *testing.T) {
	var empty ADT
	defer func() {
		if recover() == nil {
			t.Fatal("empty.New did not panic")
		}
	}()
	empty.New(symbol.New("child"))
}

func TestKeyRejectsEmptyValue(t *testing.T) {
	var empty ADT
	if _, err := empty.Key(); err == nil {
		t.Fatal("empty.Key() returned nil error")
	}
}

func TestConstructedQualifiedSymbolRoundTrips(t *testing.T) {
	got := New(symbol.New("root")).New(symbol.New("child"))
	if want := "root.child"; got.String() != want {
		t.Fatalf("String() = %q, want %q", got.String(), want)
	}
	if parsed, err := ConvertFromString(got.String()); err != nil || !parsed.Equal(got) {
		t.Fatalf("ConvertFromString() = (%v, %v), want %v", parsed, err, got)
	}
}
