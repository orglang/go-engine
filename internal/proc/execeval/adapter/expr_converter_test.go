package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"

	commact "orglang/go-engine/internal/proc/commact/core"
)

func TestExprRecRoundTripPreservesCommunicationIDs(t *testing.T) {
	commID := identity.New()
	contID := identity.New()
	valueID := identity.New()
	commChnl := symbol.ADT("conn")
	contChnl := symbol.ADT("cont")
	newChnl := symbol.ADT("new")
	label := uniqsym.New(symbol.ADT("label"))

	tests := []commact.ExprRec{
		commact.SendRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			ValChnlID:  valueID,
			ValExprCK:  contkey.ADT(7),
			CommID:     commID,
		},
		commact.RecvRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			NewChnlPH:  newChnl,
			ContExpr:   commact.CloseSpec{ContChnlPH: contChnl},
		},
		commact.LabRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			ValExprCK:  contkey.ADT(9),
			ValLabQN:   label,
		},
		commact.CaseRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			ContExprs: map[uniqsym.ADT]commact.ExprSpec{
				label: commact.CloseSpec{ContChnlPH: contChnl},
			},
		},
	}

	for _, want := range tests {
		dto, err := DataFromExprRec(want)
		if err != nil {
			t.Fatalf("DataFromExprRec(%T): %v", want, err)
		}
		got, err := DataToExprRec(dto)
		if err != nil {
			t.Fatalf("DataToExprRec(%T): %v", want, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("round-trip mismatch for %T:\n got: %#v\nwant: %#v", want, got, want)
		}
	}
}

func TestDataToExprRecRejectsMissingPayload(t *testing.T) {
	_, err := DataToExprRec(ExprRec{K: CloseExpr})
	if err == nil {
		t.Fatal("expected missing close payload error")
	}
}

func TestDataToExprSpecRejectsMissingPayload(t *testing.T) {
	_, err := dataToExprSpec(ExprSpec{K: WaitExpr})
	if err == nil {
		t.Fatal("expected missing wait payload error")
	}
}

func TestDataToExprRecRejectsUnknownKind(t *testing.T) {
	_, err := DataToExprRec(ExprRec{K: NonExpr})
	if err == nil {
		t.Fatal("expected unknown expression kind error")
	}
}

func TestDataToExprRecRejectsDuplicateCaseLabels(t *testing.T) {
	closeExpr := ExprSpec{K: CloseExpr, Close: &CloseSpec{X: "continuation"}}
	_, err := DataToExprRec(ExprRec{
		K: CaseExpr,
		Case: &CaseRec{
			X: "channel",
			A: identity.ConvertToString(identity.New()),
			Branches: []BranchRec{
				{Label: "same", ContES: closeExpr},
				{Label: "same", ContES: closeExpr},
			},
		},
	})
	if err == nil {
		t.Fatal("expected duplicate case branch label error")
	}
}

func TestDataFromExprRecSortsCaseBranches(t *testing.T) {
	expr := commact.CaseRec{
		CommChnlPH: "channel",
		ContChnlID: identity.New(),
		ContExprs: map[uniqsym.ADT]commact.ExprSpec{
			uniqsym.New(symbol.ADT("z")): commact.CloseSpec{ContChnlPH: "z"},
			uniqsym.New(symbol.ADT("a")): commact.CloseSpec{ContChnlPH: "a"},
		},
	}
	got, err := DataFromExprRec(expr)
	if err != nil {
		t.Fatal(err)
	}
	if got.Case.Branches[0].Label != "a" || got.Case.Branches[1].Label != "z" {
		t.Fatalf("unexpected branch order: %q, %q", got.Case.Branches[0].Label, got.Case.Branches[1].Label)
	}
}
