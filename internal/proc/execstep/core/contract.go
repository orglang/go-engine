package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	commact "orglang/go-engine/internal/proc/commact/core"
)

type StepSpec struct {
	RootRef  execroot.RootRef
	ProcExpr commact.ExprSpec
}
