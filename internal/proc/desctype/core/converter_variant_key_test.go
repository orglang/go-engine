package core

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestCompositeExpressionKindsHaveDistinctContentKeys(t *testing.T) {
	qn, err := uniqsym.ConvertFromString("domain.protocol")
	if err != nil {
		t.Fatal(err)
	}
	label := symbol.New("next")

	tensor, err := ConvertSpecToRec(TensorSpec{Val: OneSpec{}, Cont: LinkSpec{TypeQN: qn}})
	if err != nil {
		t.Fatal(err)
	}
	lolli, err := ConvertSpecToRec(LolliSpec{Val: OneSpec{}, Cont: LinkSpec{TypeQN: qn}})
	if err != nil {
		t.Fatal(err)
	}
	if tensor.Key() == lolli.Key() {
		t.Fatal("Tensor and Lolli expressions must have distinct content keys")
	}

	matches := []MatchSpec{{PatExpr: label, ContExpr: LinkSpec{TypeQN: qn}}}
	plus, err := ConvertSpecToRec(PlusSpec{Matches: matches})
	if err != nil {
		t.Fatal(err)
	}
	with, err := ConvertSpecToRec(WithSpec{Matches: matches})
	if err != nil {
		t.Fatal(err)
	}
	if plus.Key() == with.Key() {
		t.Fatal("Plus and With expressions must have distinct content keys")
	}
}
