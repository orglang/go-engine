package core

import (
	"testing"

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
