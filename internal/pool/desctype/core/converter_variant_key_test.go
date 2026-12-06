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
	plus, err := ConvertSpecToRec(PlusSpec{ProcQNs: []uniqsym.ADT{qn}, ContExpr: OneSpec{}})
	if err != nil {
		t.Fatal(err)
	}
	with, err := ConvertSpecToRec(WithSpec{ProcQNs: []uniqsym.ADT{qn}, ContExpr: OneSpec{}})
	if err != nil {
		t.Fatal(err)
	}
	if plus.Key() == with.Key() {
		t.Fatal("Plus and With expressions must have distinct content keys")
	}

	up, err := ConvertSpecToRec(UpSpec{ContExpr: OneSpec{}})
	if err != nil {
		t.Fatal(err)
	}
	down, err := ConvertSpecToRec(DownSpec{ContExpr: OneSpec{}})
	if err != nil {
		t.Fatal(err)
	}
	if up.Key() == down.Key() {
		t.Fatal("Up and Down expressions must have distinct content keys")
	}
}
