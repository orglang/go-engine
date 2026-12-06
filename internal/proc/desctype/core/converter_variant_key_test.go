package core

import (
	"testing"

	"orglang/go-engine/internal/adt/uniqsym"
)

func TestCompositeExpressionKindsHaveDistinctContentKeys(t *testing.T) {
	qn, err := uniqsym.ConvertFromString("domain.protocol")
	if err != nil {
		t.Fatal(err)
	}
	label, err := uniqsym.ConvertFromString("choice.next")
	if err != nil {
		t.Fatal(err)
	}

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

	choices := map[uniqsym.ADT]ExprSpec{label: LinkSpec{TypeQN: qn}}
	plus, err := ConvertSpecToRec(PlusSpec{Choices: choices})
	if err != nil {
		t.Fatal(err)
	}
	with, err := ConvertSpecToRec(WithSpec{Choices: choices})
	if err != nil {
		t.Fatal(err)
	}
	if plus.Key() == with.Key() {
		t.Fatal("Plus and With expressions must have distinct content keys")
	}
}
