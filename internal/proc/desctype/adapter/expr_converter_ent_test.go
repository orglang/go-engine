package adapter

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func TestExprRecRoundTrip(t *testing.T) {
	qnA, err := uniqsym.ConvertFromString("domain.alpha")
	if err != nil {
		t.Fatal(err)
	}
	qnB, err := uniqsym.ConvertFromString("domain.beta")
	if err != nil {
		t.Fatal(err)
	}
	labelA, err := uniqsym.ConvertFromString("choice.alpha")
	if err != nil {
		t.Fatal(err)
	}
	labelB, err := uniqsym.ConvertFromString("choice.beta")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		spec desctype.ExprSpec
	}{
		{name: "one", spec: desctype.OneSpec{}},
		{name: "link", spec: desctype.LinkSpec{TypeQN: qnA}},
		{name: "tensor", spec: desctype.TensorSpec{Val: desctype.OneSpec{}, Cont: desctype.LinkSpec{TypeQN: qnA}}},
		{name: "lolli", spec: desctype.LolliSpec{Val: desctype.LinkSpec{TypeQN: qnB}, Cont: desctype.OneSpec{}}},
		{name: "plus", spec: desctype.PlusSpec{Choices: map[uniqsym.ADT]desctype.ExprSpec{labelA: desctype.OneSpec{}, labelB: desctype.LinkSpec{TypeQN: qnA}}}},
		{name: "with", spec: desctype.WithSpec{Choices: map[uniqsym.ADT]desctype.ExprSpec{labelA: desctype.LinkSpec{TypeQN: qnB}, labelB: desctype.OneSpec{}}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want, err := desctype.ConvertSpecToRec(test.spec)
			if err != nil {
				t.Fatalf("ConvertSpecToRec() error = %v", err)
			}
			dto := dataFromExprRec(want)
			got, err := dataToExprRec(dto)
			if err != nil {
				t.Fatalf("dataToExprRec() error = %v", err)
			}
			if diff := cmp.Diff(want, got, cmpopts.SortMaps(func(x, y uniqsym.ADT) bool { return uniqsym.ConvertToString(x) < uniqsym.ConvertToString(y) })); diff != "" {
				t.Fatalf("round trip mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDataToExprRecRejectsUnknownKind(t *testing.T) {
	dto := ExprRec{
		ExprCK: int64(contkey.One),
		States: []State{{ExprCK: int64(contkey.One), K: ExprKind(99)}},
	}
	if _, err := dataToExprRec(dto); err == nil {
		t.Fatal("expected unknown expression kind to be rejected")
	}
}

func TestDataToExprRecRejectsMissingCompositeSpec(t *testing.T) {
	dto := ExprRec{
		ExprCK: int64(contkey.Two),
		States: []State{{ExprCK: int64(contkey.Two), K: TensorKind}},
	}
	if _, err := dataToExprRec(dto); err == nil {
		t.Fatal("expected missing composite expression spec to be rejected")
	}
}
