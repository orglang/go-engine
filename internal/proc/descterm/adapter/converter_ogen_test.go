package adapter

import (
	"reflect"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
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
