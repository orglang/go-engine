package core

import (
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestConvertSpecToRecProducesStableChoiceContentKeys(t *testing.T) {
	labelA := symbol.New("a")
	labelB := symbol.New("b")

	tests := []struct {
		name string
		make func() ExprSpec
	}{
		{
			name: "plus",
			make: func() ExprSpec {
				return PlusSpec{Choices: []MatchSpec{
					{PatExpr: labelB, ContExpr: OneSpec{}},
					{PatExpr: labelA, ContExpr: LinkSpec{TypeQN: uniqsym.New(labelB)}},
				}}
			},
		},
		{
			name: "with",
			make: func() ExprSpec {
				return WithSpec{Choices: []MatchSpec{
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
	choices := []MatchSpec{
		{PatExpr: pattern, ContExpr: OneSpec{}},
		{PatExpr: pattern, ContExpr: LinkSpec{TypeQN: uniqsym.New(symbol.New("next"))}},
	}
	first, err := ConvertSpecToRec(PlusSpec{Choices: choices})
	if err != nil {
		t.Fatalf("convert ordered choices: %v", err)
	}
	plus, ok := first.(PlusRec)
	if !ok {
		t.Fatalf("record type = %T, want PlusRec", first)
	}
	if len(plus.Choices) != 2 {
		t.Fatalf("choices = %d, want 2", len(plus.Choices))
	}

	reordered := []MatchSpec{choices[1], choices[0]}
	second, err := ConvertSpecToRec(PlusSpec{Choices: reordered})
	if err != nil {
		t.Fatalf("convert reordered choices: %v", err)
	}
	if first.Key() == second.Key() {
		t.Fatal("reordered match expressions must have different content keys")
	}
}

func TestSumRecSelectsFirstMatchingPattern(t *testing.T) {
	pattern := symbol.New("same")
	first := OneRec{ExprCK: contkey.ADT(11)}
	second := OneRec{ExprCK: contkey.ADT(12)}
	choices := []MatchRec{
		{PatExpr: pattern, ContExpr: first},
		{PatExpr: pattern, ContExpr: second},
	}
	label := uniqsym.New(pattern)
	if got := (PlusRec{Choices: choices}).Next(label); got != first.Key() {
		t.Fatalf("PlusRec.Next() = %v, want first continuation %v", got, first.Key())
	}
	if got := (WithRec{Choices: choices}).Next(label); got != first.Key() {
		t.Fatalf("WithRec.Next() = %v, want first continuation %v", got, first.Key())
	}
}
