package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestProcessTermDefinitionOgenRoundTrip(t *testing.T) {
	id := identity.New()
	otherID := identity.New()
	okLabel := mustUniqsym(t, "labels.ok")
	okPattern := symbol.New("ok")
	failPattern := symbol.New("fail")
	processQN := mustUniqsym(t, "process.target")
	cases := map[string]descterm.ExprSpec{
		"close": descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")},
		"wait":  descterm.ExprWaitSpec{ContChnlPH: symbol.ADT("next"), ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"send":  descterm.ExprSendSpec{CommChnlPH: symbol.ADT("comm"), ValChnlPH: symbol.ADT("value")},
		"recv":  descterm.ExprRecvSpec{CommChnlPH: symbol.ADT("comm"), NewChnlPH: symbol.ADT("new"), ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"lab":   descterm.ExprLabSpec{CommChnlPH: symbol.ADT("comm"), ValLabQN: okLabel, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"case": descterm.ExprCaseSpec{CommChnlPH: symbol.ADT("comm"), MatchExprs: []descterm.MatchSpec{
			{PatExpr: okPattern, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("ok")}},
			{PatExpr: failPattern, ContExpr: descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("fail")}},
		}},
		"link":    descterm.ExprLinkSpec{ProcTermQN: processQN, X: id, Ys: []identity.ADT{otherID}},
		"fwd":     descterm.ExprFwdSpec{CommChnlPH: symbol.ADT("comm"), ContChnlPH: symbol.ADT("cont")},
		"call":    descterm.ExprCallSpec{CommChnlPH: symbol.ADT("comm"), NewChnlPH: symbol.ADT("new"), ProcTermQN: processQN, ValChnlPHs: []symbol.ADT{symbol.ADT("value")}, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"spawn":   descterm.ExprSpawnSpec{CommChnlPH: symbol.ADT("comm"), ProcTermQN: processQN, NewChnlPHs: []symbol.ADT{symbol.ADT("left"), symbol.ADT("right")}, ContExpr: descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")}},
		"acquire": descterm.ExprAcquireSpec{CommChnlPH: symbol.ADT("comm"), ContExpr: descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("release")}},
		"accept":  descterm.ExprAcceptSpec{CommChnlPH: symbol.ADT("comm"), ContExpr: descterm.ExprDetachSpec{CommChnlPH: symbol.ADT("detach")}},
		"detach":  descterm.ExprDetachSpec{CommChnlPH: symbol.ADT("comm")},
		"release": descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("comm")},
	}

	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			dto, err := DefinitionToOgen(descterm.DefSpec{TermExpr: want})
			if err != nil {
				t.Fatal(err)
			}
			got, err := DefinitionSpecFromOgen(dto)
			if err != nil {
				t.Fatal(err)
			}
			if !processExprSpecsEqual(got, want) {
				t.Fatalf("round trip mismatch:\n got: %#v\nwant: %#v", got, want)
			}
		})
	}
}

func TestDefinitionSpecFromOgenRejectsUnknownVariant(t *testing.T) {
	_, err := DefinitionSpecFromOgen(ogenapi.ProcDescTermExprSpec{})
	if err == nil {
		t.Fatal("expected an error for an unset expression variant")
	}
}

func TestOgenProcTermSigToCore(t *testing.T) {
	got, err := OgenProcTermSigToCore(ogenapi.CreateProcTermDeclReq{
		TermName: ogenapi.AnySymbol("Payment"),
		LiabVar: ogenapi.AnyTermVarSpec{
			CommPh: ogenapi.AnySymbol("request"),
			TypeQn: ogenapi.AnyUniqsym("shared.Request"),
		},
		AssetVars: []ogenapi.AnyTermVarSpec{{
			CommPh: ogenapi.AnySymbol("response"),
			TypeQn: ogenapi.AnyUniqsym("shared.Response"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.TermName != symbol.ADT("Payment") {
		t.Fatalf("term name = %q, want Payment", got.TermName)
	}
	wantLiabilityType := mustQualsym(t, "shared.Request")
	if got.LiabVar.ChnlPH != symbol.ADT("request") || !got.LiabVar.TypeQN.Equal(wantLiabilityType) {
		t.Fatalf("unexpected liability variable: %#v", got.LiabVar)
	}
	wantAssetType := mustQualsym(t, "shared.Response")
	if len(got.AssetVars) != 1 || got.AssetVars[0].ChnlPH != symbol.ADT("response") || !got.AssetVars[0].TypeQN.Equal(wantAssetType) {
		t.Fatalf("unexpected asset variables: %#v", got.AssetVars)
	}
}

func TestProcessDecRecToOgen(t *testing.T) {
	rec := descterm.DecRec{
		TermPtr: descterm.TermPtr{
			RootPtr: descroot.RootPtr{DescID: identity.New(), DescRN: seqnum.ADT(7)},
			TermID:  identity.New(),
		},
		TermQN: mustUniqsym(t, "payment.term"),
		SigCK:  contkey.ADT(42),
	}
	got := processDecRecToOgen(rec)
	if got.TermID != ogenapi.AnyIdentity(identity.ConvertToString(rec.TermID)) {
		t.Fatalf("term id = %q", got.TermID)
	}
	if got.DescPtr.DescID != ogenapi.AnyIdentity(identity.ConvertToString(rec.DescID)) || got.DescPtr.DescRn != ogenapi.AnyRevnum(7) {
		t.Fatalf("unexpected description reference: %#v", got.DescPtr)
	}
	if got.TermQn != ogenapi.AnyUniqsym("payment.term") || got.SigCk != ogenapi.AnyContkey(42) {
		t.Fatalf("unexpected declaration record fields: %#v", got)
	}
}

func mustQualsym(t *testing.T, value string) qualsym.ADT {
	t.Helper()
	got, err := qualsym.ConvertFromString(value)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustUniqsym(t *testing.T, value string) uniqsym.ADT {
	t.Helper()
	got, err := uniqsym.ConvertFromString(value)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func processExprSpecsEqual(got, want descterm.ExprSpec) bool {
	wantCase, isCase := want.(descterm.ExprCaseSpec)
	if !isCase {
		return reflect.DeepEqual(got, want)
	}
	gotCase, ok := got.(descterm.ExprCaseSpec)
	if !ok || gotCase.CommChnlPH != wantCase.CommChnlPH || len(gotCase.MatchExprs) != len(wantCase.MatchExprs) {
		return false
	}
	for i, wantMatch := range wantCase.MatchExprs {
		gotMatch := gotCase.MatchExprs[i]
		if gotMatch.PatExpr != wantMatch.PatExpr || !reflect.DeepEqual(gotMatch.ContExpr, wantMatch.ContExpr) {
			return false
		}
	}
	return true
}

func TestPatternExprFromOgenRejectsInvalidSymbol(t *testing.T) {
	var sum ogenapi.AnyPatternExprSpecSum
	sum.SetAnyPatternSymbolSpec(ogenapi.AnyPatternSymbolSpec{Value: ogenapi.AnySymbol("not.a.symbol")})
	dto := ogenapi.AnyPatternExprSpec{OneOf: sum}
	if err := dto.Validate(); err == nil {
		t.Fatal("expected invalid pattern expression to be rejected by API validation")
	}
}
