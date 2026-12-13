package adapter

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	commact "orglang/go-engine/internal/proc/commact/core"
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
	wait, ok := got.(commact.WaitSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want commact.WaitSpec", got)
	}
	if wait.ContChnlPH != "next" {
		t.Fatalf("wait channel = %q, want next", wait.ContChnlPH)
	}
	closeSpec, ok := wait.ContExpr.(commact.CloseSpec)
	if !ok {
		t.Fatalf("continuation type = %T, want commact.CloseSpec", wait.ContExpr)
	}
	if closeSpec.ContChnlPH != "done" {
		t.Fatalf("close channel = %q, want done", closeSpec.ContChnlPH)
	}
}

func TestProcessExprFromOgenLinkUsesSymbolFields(t *testing.T) {
	x, y := symbol.New("x"), symbol.New("y")
	input := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermLinkSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermLinkSpec{
				ProcQn: "example.process",
				X:      ogenapi.AnySymbol(x),
				Ys:     []ogenapi.AnySymbol{ogenapi.AnySymbol(y)},
			},
		),
	}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	link, ok := got.(commact.LinkSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want commact.LinkSpec", got)
	}
	if link.X != x || len(link.Ys) != 1 || link.Ys[0] != y {
		t.Fatalf("unexpected link identities: %#v", link)
	}
}

func TestProcessExprFromOgenLinkAcceptsSymbolFields(t *testing.T) {
	input := &ogenapi.ProcExecTermExprSpec{
		OneOf: ogenapi.NewProcExecTermLinkSpecProcExecTermExprSpecSum(
			ogenapi.ProcExecTermLinkSpec{ProcQn: "example.process", X: "x", Ys: []ogenapi.AnySymbol{"y"}},
		),
	}

	got, err := processExprFromOgen(input)
	if err != nil {
		t.Fatalf("processExprFromOgen() error = %v", err)
	}
	if _, ok := got.(commact.LinkSpec); !ok {
		t.Fatalf("processExprFromOgen() type = %T, want commact.LinkSpec", got)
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
	caseSpec, ok := got.(commact.CaseSpec)
	if !ok {
		t.Fatalf("processExprFromOgen() type = %T, want commact.CaseSpec", got)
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
		closeSpec, ok := branch.(commact.CloseSpec)
		if !ok {
			t.Fatalf("continuation %q type = %T, want commact.CloseSpec", label, branch)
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

func testProcessPattern(value string) ogenapi.AnyPatternExprSpec {
	var sum ogenapi.AnyPatternExprSpecSum
	sum.SetAnyPatternSymbolSpec(ogenapi.AnyPatternSymbolSpec{Value: ogenapi.AnySymbol(value)})
	return ogenapi.AnyPatternExprSpec{OneOf: sum}
}
