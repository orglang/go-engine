package core

import (
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
)

func variable(ph string, id identity.ADT, expr int64) termvar.VarRec {
	return termvar.VarRec{ChnlPH: symbol.New(ph), TypeID: id, ExprCK: contkey.ADT(expr)}
}

func TestContentKeyIgnoresValueOrder(t *testing.T) {
	id1, id2 := identity.New(), identity.New()
	a := variable("a", id1, 101)
	b := variable("b", id2, 202)
	c := variable("cont", identity.New(), 303)
	first, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{a, b}, c)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{b, a}, c)
	if err != nil {
		t.Fatal(err)
	}
	firstKey, _, err := ContentKey(first.TermName, first.ValExprs, first.ContExpr)
	if err != nil {
		t.Fatal(err)
	}
	secondKey, _, err := ContentKey(second.TermName, second.ValExprs, second.ContExpr)
	if err != nil {
		t.Fatal(err)
	}
	if firstKey != secondKey {
		t.Fatalf("order changed key: %d != %d", firstKey, secondKey)
	}
}

func TestContentKeyIncludesTermNameAndContinuationRole(t *testing.T) {
	value := variable("x", identity.New(), 11)
	cont := variable("y", identity.New(), 12)
	a, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{value}, cont)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewSigRec(symbol.New("Worker2"), []termvar.VarRec{value}, cont)
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{cont}, value)
	if err != nil {
		t.Fatal(err)
	}
	aKey, _, _ := ContentKey(a.TermName, a.ValExprs, a.ContExpr)
	bKey, _, _ := ContentKey(b.TermName, b.ValExprs, b.ContExpr)
	cKey, _, _ := ContentKey(c.TermName, c.ValExprs, c.ContExpr)
	if aKey == bKey {
		t.Fatal("term name did not affect key")
	}
	if aKey == cKey {
		t.Fatal("continuation role did not affect key")
	}
}

func TestNewRecRejectsDuplicatePlaceholders(t *testing.T) {
	one := variable("same", identity.New(), 1)
	two := variable("same", identity.New(), 2)
	if _, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{one}, two); err == nil {
		t.Fatal("expected duplicate placeholder error")
	}
}

func TestContentKeyChangesWhenLeafContentChanges(t *testing.T) {
	id := identity.New()
	cont := variable("cont", identity.New(), 303)
	original := variable("asset", id, 101)
	changed := variable("asset", id, 102)

	first, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{original}, cont)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSigRec(symbol.New("Worker"), []termvar.VarRec{changed}, cont)
	if err != nil {
		t.Fatal(err)
	}
	firstKey, _, _ := ContentKey(first.TermName, first.ValExprs, first.ContExpr)
	secondKey, _, _ := ContentKey(second.TermName, second.ValExprs, second.ContExpr)
	if firstKey == secondKey {
		t.Fatal("changing leaf content did not change signature key")
	}
}
