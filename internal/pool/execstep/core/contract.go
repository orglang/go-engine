package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)

type ExprSpec interface {
	IsPoolExpr()
}

type StepSpec struct {
	EvalID   identity.ADT
	RootPtr  execroot.RootPtr
	PoolExpr ExprSpec
}
