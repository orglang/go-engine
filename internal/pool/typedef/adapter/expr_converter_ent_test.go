package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

func TestDownRecRoundTrip(t *testing.T) {
	t.Parallel()

	want := typedef.DownRec{
		ExprCK:   contkey.Three,
		ContExpr: typedef.OneRec{ExprCK: contkey.One},
	}

	dto, err := dataFromExprRec(want)
	if err != nil {
		t.Fatalf("dataFromExprRec() error = %v", err)
	}
	got, err := dataToExprRec(dto)
	if err != nil {
		t.Fatalf("dataToExprRec() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch: got %#v, want %#v", got, want)
	}
}

func TestDataToExprRecRejectsDuplicateStateIDs(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: OneKind},
			{ExprCK: 1, K: OneKind},
		},
	})
	if err == nil {
		t.Fatal("expected duplicate state ID error")
	}
}

func TestDataToExprRecRejectsMissingRootState(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{{ExprCK: 2, K: OneKind}},
	})
	if err == nil {
		t.Fatal("expected missing root state error")
	}
}

func TestDataToExprRecRejectsMissingContinuation(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: UpKind, Spec: ExprSpec{Up: &Shift{ContExprCK: 2}}},
		},
	})
	if err == nil {
		t.Fatal("expected missing continuation state error")
	}
}

func TestDataToExprRecRejectsCyclicStateReferences(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: UpKind, Spec: ExprSpec{Up: &Shift{ContExprCK: 1}}},
		},
	})
	if err == nil {
		t.Fatal("expected cyclic state reference error")
	}
}

func TestDataToExprRecRejectsMissingVariantPayload(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{{ExprCK: 1, K: PlusKind}},
	})
	if err == nil {
		t.Fatal("expected missing plus payload error")
	}
}

func TestDataToExprRecRejectsDuplicateProcessNames(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: PlusKind, Spec: ExprSpec{
				Plus: &Sum{ProcQNs: []string{"ProcA", "ProcA"}, ContExprCK: 2},
			}},
			{ExprCK: 2, K: OneKind},
		},
	})
	if err == nil {
		t.Fatal("expected duplicate process qualified name error")
	}
}
