package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"

	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestExprRecRoundTripPreservesCommunicationIDs(t *testing.T) {
	commID := identity.New()
	contID := identity.New()
	valueID := identity.New()
	commChnl := symbol.ADT("conn")
	contChnl := symbol.ADT("cont")
	newChnl := symbol.ADT("new")
	label := symbol.ADT("label")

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
			ContExpr:   descterm.ExprCloseSpec{ContChnlPH: contChnl},
		},
		commact.DataRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			DataExprCK: contkey.ADT(9),
			DataExpr:   label,
		},
		commact.CaseRec{
			CommChnlPH: commChnl,
			ContChnlID: contID,
			MatchExprs: []commact.MatchRec{
				{PatExpr: symbol.New("label"), PatExprCK: mustPatExprContentKey(t, symbol.New("label")), ContExpr: descterm.ExprCloseSpec{ContChnlPH: contChnl}},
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

func mustPatExprContentKey(t *testing.T, value symbol.ADT) contkey.ADT {
	t.Helper()
	key, _, err := commact.PatExprContentKey(value)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestDataExprSpecDoesNotStoreContentKey(t *testing.T) {
	dto := ExprSpec{
		K: DataExpr,
		Data: &DataSpec{
			X:        "conn",
			DataExpr: "label",
			ContES: ExprSpec{
				K:     CloseExpr,
				Close: &CloseSpec{X: "next"},
			},
		},
	}

	got, err := dataToExprSpec(dto)
	if err != nil {
		t.Fatal(err)
	}
	want := descterm.ExprDataSpec{
		CommChnlPH: symbol.New("conn"),
		DataExpr:   symbol.New("label"),
		ContExpr:   descterm.ExprCloseSpec{ContChnlPH: symbol.New("next")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected data expression spec: got %#v, want %#v", got, want)
	}
}
