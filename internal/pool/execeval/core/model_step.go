package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)

type OldStepSpec struct {
	EvalID   identity.ADT
	ExecPtr  execroot.RootPtr
	PoolExpr ExprSpec
}
