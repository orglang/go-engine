package adapter

import (
	"testing"

	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestDataToExprRecRejectsMalformedTree(t *testing.T) {
	tests := []struct {
		name   string
		states []exprStateRow
	}{
		{
			name: "missing root",
			states: []exprStateRow{
				{ExprCK: 2, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
			},
		},
		{
			name: "duplicate expression",
			states: []exprStateRow{
				{ExprCK: 1, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
				{ExprCK: 1, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
			},
		},
		{
			name: "root has parent",
			states: []exprStateRow{
				{ExprCK: 1, SupExprCK: 2, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
			},
		},
		{
			name: "unreachable expression",
			states: []exprStateRow{
				{ExprCK: 1, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
				{ExprCK: 2, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "other"}},
			},
		},
		{
			name: "child has unexpected parent",
			states: []exprStateRow{
				{ExprCK: 1, K: WaitKind, Spec: exprStateRowSpec{ContChnlPH: "done", ContExprCK: 2}},
				{ExprCK: 2, SupExprCK: 3, K: CloseKind, Spec: exprStateRowSpec{ContChnlPH: "done"}},
			},
		},
		{
			name: "unknown expression kind",
			states: []exprStateRow{
				{ExprCK: 1, K: 99},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := dataToExprRec(ExprData{ExprCK: 1, States: tt.states})
			if err == nil {
				t.Fatal("dataToExprRec() error = nil, want malformed tree error")
			}
		})
	}
}

func TestDataToExprRecAllowsSharedCaseContinuation(t *testing.T) {
	rec, err := dataToExprRec(ExprData{
		ExprCK: 1,
		States: []exprStateRow{
			{
				ExprCK: 1,
				K:      CaseKind,
				Spec: exprStateRowSpec{
					CommChnlPH: "request",
					MatchExprs: []MatchData{{PatExpr: "accepted", ContExprCK: 2}, {PatExpr: "rejected", ContExprCK: 2}},
				},
			},
			{
				ExprCK:    2,
				SupExprCK: 1,
				K:         CloseKind,
				Spec:      exprStateRowSpec{ContChnlPH: "done"},
			},
		},
	})
	if err != nil {
		t.Fatalf("dataToExprRec() error = %v", err)
	}
	caseRec, ok := rec.(descterm.ExprCaseRec)
	if !ok {
		t.Fatalf("dataToExprRec() = %T, want ExprCaseRec", rec)
	}
	if len(caseRec.MatchExprs) != 2 {
		t.Fatalf("case branches = %d, want 2", len(caseRec.MatchExprs))
	}
}
