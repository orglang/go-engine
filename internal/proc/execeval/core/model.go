package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type EvalPtr struct {
	EvalID identity.ADT
	execroot.RootPtr
}

type EvalRec struct {
	EvalID identity.ADT
	ExecPtr execroot.RootPtr
	TermPtr descterm.TermPtr
	LiabMode execvar.Mode
}

type EvalMod struct {
	ExecPtrs []execroot.RootPtr
	LinearVars []execvar.LinearRec
}

type EvalSnap struct {
	EvalID identity.ADT
	ExecPtr execroot.RootPtr
	LinearVars []execvar.LinearRec
}

type EvalVarsSnap struct {
	EvalID identity.ADT
	ExecPtr execroot.RootPtr
	LinearVars map[string]execvar.LinearRec
}
