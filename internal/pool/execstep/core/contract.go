package core

import "orglang/go-engine/internal/adt/execroot"

type ExprSpec interface {
	IsPoolExpr()
}

type StepSpec struct {
	RootRef  execroot.RootRef
	PoolExpr ExprSpec
}
