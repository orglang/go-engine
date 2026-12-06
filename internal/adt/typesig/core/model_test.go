package core

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/typevar"
)

func variable(name string) typevar.VarRec {
	return typevar.VarRec{Name: symbol.New(name)}
}

func TestContentKeyIgnoresVariableOrder(t *testing.T) {
	first, err := NewSigRec(symbol.New("Pair"), []typevar.VarRec{variable("left"), variable("right")})
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSigRec(symbol.New("Pair"), []typevar.VarRec{variable("right"), variable("left")})
	if err != nil {
		t.Fatal(err)
	}

	firstKey, _, err := ContentKey(first.TypeName, first.Vars)
	if err != nil {
		t.Fatal(err)
	}
	secondKey, _, err := ContentKey(second.TypeName, second.Vars)
	if err != nil {
		t.Fatal(err)
	}
	if firstKey != secondKey {
		t.Fatalf("variable order changed key: %d != %d", firstKey, secondKey)
	}
	for i, want := range []symbol.ADT{symbol.New("left"), symbol.New("right")} {
		if first.Vars[i].Name != want || second.Vars[i].Name != want {
			t.Fatalf("signature variables are not canonical at index %d: first=%v second=%v", i, first.Vars, second.Vars)
		}
	}
}

func TestContentKeyIncludesTypeNameAndVariableNames(t *testing.T) {
	base, err := NewSigRec(symbol.New("Pair"), []typevar.VarRec{variable("left")})
	if err != nil {
		t.Fatal(err)
	}
	otherType, err := NewSigRec(symbol.New("Other"), []typevar.VarRec{variable("left")})
	if err != nil {
		t.Fatal(err)
	}
	otherVar, err := NewSigRec(symbol.New("Pair"), []typevar.VarRec{variable("right")})
	if err != nil {
		t.Fatal(err)
	}
	key, _, _ := ContentKey(base.TypeName, base.Vars)
	typeKey, _, _ := ContentKey(otherType.TypeName, otherType.Vars)
	varKey, _, _ := ContentKey(otherVar.TypeName, otherVar.Vars)
	if key == typeKey || key == varKey {
		t.Fatal("changing signature content did not change key")
	}
}

func TestNewSigRecRejectsEmptyAndDuplicateVariableNames(t *testing.T) {
	for _, vars := range [][]typevar.VarRec{
		{{Name: symbol.Zero}},
		{variable("same"), variable("same")},
	} {
		if _, err := NewSigRec(symbol.New("Pair"), vars); err == nil {
			t.Fatal("expected invalid variable list to be rejected")
		}
	}
}
