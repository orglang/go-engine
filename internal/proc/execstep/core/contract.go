package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type StepSpec struct {
	RootPtr  execroot.RootPtr
	ProcExpr descterm.ExprSpec
}
