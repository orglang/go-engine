package adapter

import (
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	commact "orglang/go-engine/internal/proc/commact/core"
)

func TestProcessExprFromOgenNestedWait(t *testing.T) {
	closeExpr := &ogenapi.ProcTermExprSpec{
		OneOf: ogenapi.NewProcTermCloseSpecProcTermExprSpecSum(
			ogenapi.ProcTermCloseSpec{CommPh: "done"},
		),
	}
	input := &ogenapi.ProcTermExprSpec{
		OneOf: ogenapi.NewProcTermWaitSpecProcTermExprSpecSum(
			ogenapi.ProcTermWaitSpec{CommPh: "next", ContExpr: closeExpr},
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

func TestProcessExprFromOgenLinkUsesIdentityFields(t *testing.T) {
	x, y := identity.New(), identity.New()
	input := &ogenapi.ProcTermExprSpec{
		OneOf: ogenapi.NewProcTermLinkSpecProcTermExprSpecSum(
			ogenapi.ProcTermLinkSpec{
				ProcQn: "example.process",
				X:      ogenapi.AnyIdentity(identity.ConvertToString(x)),
				Ys:     []ogenapi.AnyIdentity{ogenapi.AnyIdentity(identity.ConvertToString(y))},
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

func TestProcessExprFromOgenRejectsInvalidLinkIdentity(t *testing.T) {
	input := &ogenapi.ProcTermExprSpec{
		OneOf: ogenapi.NewProcTermLinkSpecProcTermExprSpecSum(
			ogenapi.ProcTermLinkSpec{ProcQn: "example.process", X: "not-an-identity"},
		),
	}

	if _, err := processExprFromOgen(input); err == nil {
		t.Fatal("processExprFromOgen() error = nil, want invalid identity error")
	}
}
