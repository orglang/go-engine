package adapter

import (
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestProcessExprFromOgenNestedWait(t *testing.T) {
	closeExpr := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermCloseSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermCloseSpec{CommPh: "done"},
		),
	}
	input := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermWaitSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermWaitSpec{CommPh: "next", ContExpr: closeExpr},
		),
	}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	wait, ok := got.(descterm.ExprWaitSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want descterm.ExprWaitSpec", got)
	}
	if wait.ContChnlPH != "next" {
		t.Fatalf("wait channel = %q, want next", wait.ContChnlPH)
	}
	closeSpec, ok := wait.ContExpr.(descterm.ExprCloseSpec)
	if !ok {
		t.Fatalf("continuation type = %T, want descterm.ExprCloseSpec", wait.ContExpr)
	}
	if closeSpec.ContChnlPH != "done" {
		t.Fatalf("close channel = %q, want done", closeSpec.ContChnlPH)
	}
}

func TestProcessExprFromOgenLinkUsesResolvedIdentities(t *testing.T) {
	x, y := identity.New(), identity.New()
	input := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermLinkSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermLinkSpec{
				ProcQn: "example.process",
				X:      ogenapi.AnySymbol(identity.ConvertToString(x)),
				Ys:     []ogenapi.AnySymbol{ogenapi.AnySymbol(identity.ConvertToString(y))},
			},
		),
	}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	link, ok := got.(descterm.ExprLinkSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want descterm.ExprLinkSpec", got)
	}
	if link.X != x || len(link.Ys) != 1 || link.Ys[0] != y {
		t.Fatalf("unexpected link identities: %#v", link)
	}
}

func TestProcessExprFromOgenLinkAcceptsIdentityFields(t *testing.T) {
	input := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermLinkSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermLinkSpec{ProcQn: "example.process", X: ogenapi.AnySymbol(identity.ConvertToString(identity.New())), Ys: []ogenapi.AnySymbol{ogenapi.AnySymbol(identity.ConvertToString(identity.New()))}},
		),
	}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	if _, ok := got.(descterm.ExprLinkSpec); !ok {
		t.Fatalf("processExprFromOgen() type = %T, want descterm.ExprLinkSpec", got)
	}
}

func TestProcessExprFromOgenCaseUsesContinuationExpressions(t *testing.T) {
	closeExpr := func(channel string) *ogenapi.ProcExecTermExprSpec {
		return &ogenapi.ProcExecTermExprSpec{
			OneOf: ogenapi.NewProcExecTermCloseSpecProcExecTermExprSpecSum(
				ogenapi.ProcExecTermCloseSpec{CommPh: ogenapi.AnySymbol(channel)},
			),
		}
	}
	var sum ogenapi.ProcExecTermExprSpecSum
	sum.SetProcExecTermCaseSpec(ogenapi.ProcExecTermCaseSpec{
		CommPh: "choice",
		MatchExprs: []ogenapi.ProcExecTermMatchSpec{
			{PatExpr: testProcessPattern("left"), ContExpr: closeExpr("left")},
			{PatExpr: testProcessPattern("right"), ContExpr: closeExpr("right")},
		},
	})
	input := &ogenapi.ProcExecTermExprSpec{OneOf: sum}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	caseSpec, ok := got.(descterm.ExprCaseSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want descterm.ExprCaseSpec", got)
	}
	if caseSpec.CommChnlPH != "choice" {
		t.Fatalf("case channel = %q, want choice", caseSpec.CommChnlPH)
	}
	wantChannels := map[string]string{"left": "left", "right": "right"}
	for _, match := range caseSpec.MatchExprs {
		label := string(match.PatExpr)
		branch := match.ContExpr
		channel, ok := wantChannels[label]
		if !ok {
			t.Fatalf("unexpected continuation expression %q", label)
		}
		closeSpec, ok := branch.(descterm.ExprCloseSpec)
		if !ok {
			t.Fatalf("continuation %q type = %T, want descterm.ExprCloseSpec", label, branch)
		}
		if closeSpec.ContChnlPH != symbol.ADT(channel) {
			t.Fatalf("continuation %q channel = %q, want %q", label, closeSpec.ContChnlPH, channel)
		}
		delete(wantChannels, label)
	}
	if len(wantChannels) != 0 {
		t.Fatalf("missing continuation expressions: %v", wantChannels)
	}
}

func testProcessPattern(value string) ogenapi.AnySymbol {
	return ogenapi.AnySymbol(value)
}
