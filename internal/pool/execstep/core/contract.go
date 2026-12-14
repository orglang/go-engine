package core

import execroot "orglang/go-engine/internal/adt/execroot/core"

type ExprSpec interface {
	IsPoolExpr()
}

type StepSpec struct {
	RootPtr  execroot.RootPtr
	PoolExpr ExprSpec
}
