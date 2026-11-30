package api

import (
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
)

func TestPoolStepSpecValidateRecursive(t *testing.T) {
	terminal := PoolTermExprSpec{}
	if err := terminal.FromPoolTermFireSpec(PoolTermFireSpec{CommPh: "channel"}); err != nil {
		t.Fatalf("build terminal expression: %v", err)
	}
	expr := PoolTermExprSpec{}
	if err := expr.FromPoolTermAcquireSpec(PoolTermAcquireSpec{CommPh: "channel", ContExpr: terminal}); err != nil {
		t.Fatalf("build acquire expression: %v", err)
	}
	request := PoolStepSpec{
		RootRef:  AnyExecRootRef{ExecId: identity.New().String(), ExecRn: 1},
		PoolExpr: expr,
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("valid recursive pool step rejected: %v", err)
	}

	invalidTerminal := PoolTermExprSpec{}
	if err := invalidTerminal.FromPoolTermFireSpec(PoolTermFireSpec{}); err != nil {
		t.Fatalf("build invalid terminal expression: %v", err)
	}
	invalid := PoolTermExprSpec{}
	if err := invalid.FromPoolTermAcquireSpec(PoolTermAcquireSpec{CommPh: "channel", ContExpr: invalidTerminal}); err != nil {
		t.Fatalf("build invalid acquire expression: %v", err)
	}
	request.PoolExpr = invalid
	if err := request.Validate(); err == nil {
		t.Fatal("expected nested expression validation error")
	}
}

func TestTypeDefinitionValidatesNestedExpressions(t *testing.T) {
	one := ProcTypeExprSpec{}
	if err := one.FromProcTypeOneSpec(ProcTypeOneSpec{}); err != nil {
		t.Fatalf("build one expression: %v", err)
	}
	tensor := ProcTypeExprSpec{}
	if err := tensor.FromProcTypeTensorSpec(ProcTypeTensorSpec{ValExpr: one, ContExpr: one}); err != nil {
		t.Fatalf("build tensor expression: %v", err)
	}
	if err := (ProcTypeDefSpec{TypeName: "Channel", TypeExpr: tensor}).Validate(); err != nil {
		t.Fatalf("valid recursive process type rejected: %v", err)
	}

	badLink := PoolTypeExprSpec{}
	if err := badLink.FromPoolTypeLinkSpec(PoolTypeLinkSpec{Link: AnyTypeLinkSpec{TypeQn: "invalid..name"}}); err != nil {
		t.Fatalf("build invalid link expression: %v", err)
	}
	if err := (PoolTypeDefSpec{TypeName: "Channel", Expr: badLink}).Validate(); err == nil {
		t.Fatal("expected invalid nested pool type link to be rejected")
	}
}

func TestAnyEvalSpecValidate(t *testing.T) {
	request := AnyEvalSpec{
		TermQn:  "example.Term",
		LiabVar: AnyEvalVarSpec{CommPh: "liability", TermQn: "example.Liab"},
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("valid evaluation request rejected: %v", err)
	}
	request.LiabVar.CommPh = ""
	if err := request.Validate(); err == nil {
		t.Fatal("expected invalid liability variable to be rejected")
	}
}

func TestProcTermExprValidateRecursive(t *testing.T) {
	terminal := ProcTermExprSpec{}
	if err := terminal.FromProcTermCloseSpec(ProcTermCloseSpec{CommPh: "channel"}); err != nil {
		t.Fatalf("build terminal expression: %v", err)
	}
	expr := ProcTermExprSpec{}
	if err := expr.FromProcTermWaitSpec(ProcTermWaitSpec{CommPh: "channel", ContExpr: terminal}); err != nil {
		t.Fatalf("build wait expression: %v", err)
	}
	if err := expr.Validate(); err != nil {
		t.Fatalf("valid recursive process expression rejected: %v", err)
	}

	invalidTerminal := ProcTermExprSpec{}
	if err := invalidTerminal.FromProcTermCloseSpec(ProcTermCloseSpec{}); err != nil {
		t.Fatalf("build invalid terminal expression: %v", err)
	}
	invalid := ProcTermExprSpec{}
	if err := invalid.FromProcTermWaitSpec(ProcTermWaitSpec{CommPh: "channel", ContExpr: invalidTerminal}); err != nil {
		t.Fatalf("build invalid wait expression: %v", err)
	}
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected nested process expression validation error")
	}
}
