package core

import (
	"testing"

	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

func TestConvertSpecToRecProducesStableChoiceContentKeys(t *testing.T) {
	labelA, err := uniqsym.ConvertFromString("choice.a")
	if err != nil {
		t.Fatal(err)
	}
	labelB, err := uniqsym.ConvertFromString("choice.b")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		make func() ExprSpec
	}{
		{
			name: "plus",
			make: func() ExprSpec {
				return PlusSpec{Choices: map[uniqsym.ADT]ExprSpec{
					labelB: OneSpec{},
					labelA: LinkSpec{TypeQN: labelB},
				}}
			},
		},
		{
			name: "with",
			make: func() ExprSpec {
				return WithSpec{Choices: map[uniqsym.ADT]ExprSpec{
					labelA: LinkSpec{TypeQN: labelB},
					labelB: OneSpec{},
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
