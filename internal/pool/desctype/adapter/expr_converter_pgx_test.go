package adapter

import (
	"github.com/google/go-cmp/cmp"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"
	desctype "orglang/go-engine/internal/pool/desctype/core"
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

	tests := []struct {
		name string
		spec desctype.ExprSpec
	}{
		{name: "one", spec: desctype.OneSpec{}},
		{name: "link", spec: desctype.LinkSpec{TypeQN: qnA}},
		{name: "plus", spec: desctype.PlusSpec{ProcQNs: []uniqsym.ADT{qnA, qnB}, ContExpr: desctype.OneSpec{}}},
		{name: "with", spec: desctype.WithSpec{ProcQNs: []uniqsym.ADT{qnA, qnB}, ContExpr: desctype.LinkSpec{TypeQN: qnA}}},
		{name: "up", spec: desctype.UpSpec{ContExpr: desctype.OneSpec{}}},
		{name: "down", spec: desctype.DownSpec{ContExpr: desctype.LinkSpec{TypeQN: qnB}}},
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
			if diff := cmp.Diff(want, got, cmp.Comparer(func(x, y uniqsym.ADT) bool { return uniqsym.ConvertToString(x) == uniqsym.ConvertToString(y) })); diff != "" {
				t.Fatalf("round trip mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDataToExprRecRejectsUnknownKind(t *testing.T) {
	dto := ExprRec{
		ExprCK: int64(contkey.One),
		States: []exprStateRow{{ExprCK: int64(contkey.One), K: ExprKind(99)}},
	}
	if _, err := dataToExprRec(dto); err == nil {
		t.Fatal("expected unknown expression kind to be rejected")
	}
}

func TestDataToExprRecRejectsMissingCompositeSpec(t *testing.T) {
	dto := ExprRec{
		ExprCK: int64(contkey.Two),
		States: []exprStateRow{{ExprCK: int64(contkey.Two), K: UpKind}},
	}
	if _, err := dataToExprRec(dto); err == nil {
		t.Fatal("expected missing composite expression spec to be rejected")
	}
}
