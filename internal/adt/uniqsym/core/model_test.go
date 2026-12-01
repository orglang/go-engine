package core

import (
	"testing"

	symbol "orglang/go-engine/internal/adt/symbol/core"
)

func TestNewAllowsZeroSymbol(t *testing.T) {
	got := New(symbol.Zero)
	if got.Sym() != symbol.Zero {
		t.Fatalf("New(symbol.Zero).Sym() = %q, want zero", got.Sym())
	}
}

func TestNewAllowsZeroNamespaceAndSymbol(t *testing.T) {
	var zero ADT
	if got := zero.New(symbol.New("child")); got.Sym() != symbol.New("child") {
		t.Fatalf("zero.New(child).Sym() = %q, want child", got.Sym())
	}
	if got := New(symbol.New("parent")).New(symbol.Zero); got.Sym() != symbol.Zero {
		t.Fatalf("parent.New(zero).Sym() = %q, want zero", got.Sym())
	}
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
