package core

import (
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestConvertSpecToRecProducesStableMatchContentKeys(t *testing.T) {
	labelA := symbol.New("a")
	labelB := symbol.New("b")

	tests := []struct {
		name string
		make func() ExprSpec
	}{
		{
			name: "plus",
			make: func() ExprSpec {
				return PlusSpec{Matches: []MatchSpec{
					{PatExpr: labelB, ContExpr: OneSpec{}},
					{PatExpr: labelA, ContExpr: LinkSpec{TypeQN: uniqsym.New(labelB)}},
				}}
			},
		},
		{
			name: "with",
			make: func() ExprSpec {
				return WithSpec{Matches: []MatchSpec{
					{PatExpr: labelA, ContExpr: LinkSpec{TypeQN: uniqsym.New(labelB)}},
					{PatExpr: labelB, ContExpr: OneSpec{}},
				}}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			first, err := ConvertSpecToRec(test.make())
			if err != nil {
				t.Fatalf("first conversion: %v", err)
			}
			for i := 0; i < 20; i++ {
				got, err := ConvertSpecToRec(test.make())
				if err != nil {
					t.Fatalf("conversion %d: %v", i, err)
				}
				if got.Key() != first.Key() {
					t.Fatalf("conversion %d key = %v, want stable key %v", i, got.Key(), first.Key())
				}
			}
		})
	}
}

func TestConvertSpecToRecPreservesMatchOrderAndDuplicatePatterns(t *testing.T) {
	pattern := symbol.New("same")
	matches := []MatchSpec{
		{PatExpr: pattern, ContExpr: OneSpec{}},
		{PatExpr: pattern, ContExpr: LinkSpec{TypeQN: uniqsym.New(symbol.New("next"))}},
	}
	first, err := ConvertSpecToRec(PlusSpec{Matches: matches})
	if err != nil {
		t.Fatalf("convert ordered matches: %v", err)
	}
	plus, ok := first.(PlusRec)
	if !ok {
		t.Fatalf("record type = %T, want PlusRec", first)
	}
	if len(plus.Matches) != 2 {
		t.Fatalf("matches = %d, want 2", len(plus.Matches))
	}

	reordered := []MatchSpec{matches[1], matches[0]}
	second, err := ConvertSpecToRec(PlusSpec{Matches: reordered})
	if err != nil {
		t.Fatalf("convert reordered matches: %v", err)
	}
	if first.Key() == second.Key() {
		t.Fatal("reordered match expressions must have different content keys")
	}
}

func TestSumRecSelectsFirstMatchingPattern(t *testing.T) {
	pattern := symbol.New("same")
	first := OneRec{ExprCK: contkey.ADT(11)}
	second := OneRec{ExprCK: contkey.ADT(12)}
	matches := []MatchRec{
		{PatExpr: pattern, ContExpr: first},
		{PatExpr: pattern, ContExpr: second},
	}
	label := pattern
	if got := (PlusRec{Matches: matches}).Next(label); got != first.Key() {
		t.Fatalf("PlusRec.Next() = %v, want first continuation %v", got, first.Key())
	}
	if got := (WithRec{Matches: matches}).Next(label); got != first.Key() {
		t.Fatalf("WithRec.Next() = %v, want first continuation %v", got, first.Key())
	}
}
