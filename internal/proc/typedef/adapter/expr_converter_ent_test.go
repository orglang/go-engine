package adapter

import "testing"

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

func TestDataToExprRecRejectsMissingChildState(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: TensorKind, Spec: ExprSpec{Tensor: &Prod{ValExprCK: 2, ContExprCK: 3}}},
			{ExprCK: 2, K: OneKind},
		},
	})
	if err == nil {
		t.Fatal("expected missing child state error")
	}
}

func TestDataToExprRecRejectsCyclicStateReferences(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{
			{ExprCK: 1, K: TensorKind, Spec: ExprSpec{Tensor: &Prod{ValExprCK: 1, ContExprCK: 1}}},
		},
	})
	if err == nil {
		t.Fatal("expected cyclic state reference error")
	}
}

func TestDataToExprRecRejectsMissingVariantPayload(t *testing.T) {
	_, err := dataToExprRec(ExprRec{
		ExprCK: 1,
		States: []State{{ExprCK: 1, K: TensorKind}},
	})
	if err == nil {
		t.Fatal("expected missing tensor payload error")
	}
}
