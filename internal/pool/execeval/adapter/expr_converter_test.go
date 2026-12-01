package adapter

import "testing"

func TestDataToExprRejectsUnknownKind(t *testing.T) {
	if _, err := DataToExprSpec(ExprSpec{K: ExprKind(999)}); err == nil {
		t.Fatal("DataToExprSpec() error = nil, want unexpected kind error")
	}
	if _, err := DataToExprRec(ExprRec{K: ExprKind(999)}); err == nil {
		t.Fatal("DataToExprRec() error = nil, want unexpected kind error")
	}
}
