package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestProcessTermDefinitionOgenRoundTrip(t *testing.T) {
	id := identity.ADT("0123456789abcdefghij")
	otherID := identity.ADT("1123456789abcdefghij")
	cases := map[string]descterm.ExprSpec{
		"close": descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")},
		"wait":  descterm.ExprWaitSpec{ContChnlPH: symbol.ADT("next"), ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"send":  descterm.ExprSendSpec{CommChnlPH: symbol.ADT("comm"), ValChnlPH: symbol.ADT("value")},
		"recv":  descterm.ExprRecvSpec{CommChnlPH: symbol.ADT("comm"), NewChnlPH: symbol.ADT("new"), ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"lab":   descterm.ExprLabSpec{CommChnlPH: symbol.ADT("comm"), ValLabQN: uniqsym.ADT("labels.ok"), ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"case": descterm.ExprCaseSpec{CommChnlPH: symbol.ADT("comm"), ContExprs: map[uniqsym.ADT]descterm.ExprSpec{
			uniqsym.ADT("labels.ok"):   descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("ok")},
			uniqsym.ADT("labels.fail"): descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("fail")},
		}},
		"link":    descterm.ExprLinkSpec{ProcTermQN: uniqsym.ADT("process.target"), X: id, Ys: []identity.ADT{otherID}},
		"fwd":     descterm.ExprFwdSpec{CommChnlPH: symbol.ADT("comm"), ContChnlPH: symbol.ADT("cont")},
		"call":    descterm.ExprCallSpec{CommChnlPH: symbol.ADT("comm"), NewChnlPH: symbol.ADT("new"), ProcTermQN: uniqsym.ADT("process.target"), ValChnlPHs: []symbol.ADT{symbol.ADT("value")}, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"spawn":   descterm.ExprSpawnSpec{CommChnlPH: symbol.ADT("comm"), ProcTermQN: uniqsym.ADT("process.target"), NewChnlPHs: []symbol.ADT{symbol.ADT("left"), symbol.ADT("right")}, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"acquire": descterm.ExprAcquireSpec{CommChnlPH: symbol.ADT("comm"), ContExpr: descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("release")}},
		"accept":  descterm.ExprAcceptSpec{CommChnlPH: symbol.ADT("comm"), ContExpr: descterm.ExprDetachSpec{CommChnlPH: symbol.ADT("detach")}},
		"detach":  descterm.ExprDetachSpec{CommChnlPH: symbol.ADT("comm")},
		"release": descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("comm")},
	}

	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			dto, err := DefinitionToOgen(descterm.DefSpec{Expr: want})
			if err != nil {
				t.Fatal(err)
			}
			got, err := DefinitionSpecFromOgen(dto)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round trip mismatch:\n got: %#v\nwant: %#v", got, want)
			}
		})
	}
}

func TestDefinitionSpecFromOgenRejectsUnknownVariant(t *testing.T) {
	_, err := DefinitionSpecFromOgen(ogenapi.ProcTermDefinitionSpec{})
	if err == nil {
		t.Fatal("expected an error for an unset expression variant")
	}
}

func TestOgenProcTermSigToCore(t *testing.T) {
	got, err := OgenProcTermSigToCore(ogenapi.ProcCreateTermDeclarationRequest{
		TermName: ogenapi.AnySymbol("Payment"),
		LiabVar: ogenapi.AnyTermVarSpec{
			CommPh: ogenapi.AnySymbol("request"),
			TypeQn: ogenapi.AnyUniqsym("Payment.Request"),
		},
		AssetVars: []ogenapi.AnyTermVarSpec{{
			CommPh: ogenapi.AnySymbol("response"),
			TypeQn: ogenapi.AnyUniqsym("Payment.Response"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.TermName != symbol.ADT("Payment") {
		t.Fatalf("term name = %q, want Payment", got.TermName)
	}
	if got.LiabVar != (termvar.VarSpec{ChnlPH: symbol.ADT("request"), TypeQN: uniqsym.ADT("Payment.Request")}) {
		t.Fatalf("unexpected liability variable: %#v", got.LiabVar)
	}
	wantAsset := termvar.VarSpec{ChnlPH: symbol.ADT("response"), TypeQN: uniqsym.ADT("Payment.Response")}
	if len(got.AssetVars) != 1 || got.AssetVars[0] != wantAsset {
		t.Fatalf("unexpected asset variables: %#v", got.AssetVars)
	}
}

func TestProcessDecRecToOgen(t *testing.T) {
	rec := descterm.DecRec{
		TermRef: descterm.TermRef{
			RootRef: descroot.RootRef{DescID: identity.ADT("0123456789abcdefghij"), DescRN: seqnum.ADT(7)},
			TermID:  identity.ADT("1123456789abcdefghij"),
		},
		TermQN: uniqsym.ADT("payment.term"),
		SigCK:  contkey.ADT(42),
	}
	got := processDecRecToOgen(rec)
	if got.TermID != ogenapi.AnyIdentity("1123456789abcdefghij") {
		t.Fatalf("term id = %q", got.TermID)
	}
	if got.DescRef.DescID != ogenapi.AnyIdentity("0123456789abcdefghij") || got.DescRef.DescRn != ogenapi.AnySeqnum(7) {
		t.Fatalf("unexpected description reference: %#v", got.DescRef)
	}
	if got.TermQn != ogenapi.AnyUniqsym("payment.term") || got.SigCk != ogenapi.AnyContkey(42) {
		t.Fatalf("unexpected declaration record fields: %#v", got)
	}
}
