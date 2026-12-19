package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"

	descterm "orglang/go-engine/internal/pool/descterm/core"
)

// ExecSpec is the partial-update command applied to one Execution aggregate.
type ExecSpec struct {
	Decl  *execroot.DeclSpec
	Evals []DriveEvalSpec
	Exchs []execroot.ExchSpec
}

// DriveEvalSpec initializes or appends a Step to one Evaluation.
type DriveEvalSpec struct {
	EvalID identity.ADT
	Init   *InitSpec
	Step   *DriveStepSpec
}

// InitSpec declares the Term and its liability/asset Exchange references.
type InitSpec struct {
	TermQN   uniqsym.ADT
	LiabName symbol.ADT
	AssetQNs []qualsym.ADT
}

// DriveStepSpec appends one expression to an Evaluation.
type DriveStepSpec struct {
	ActExpr descterm.ExprSpec
}

// DriveAPI exposes the aggregate-level create-or-drive command.
type DriveAPI interface {
	DriveExec(context.Context, execroot.RootPtr, ExecSpec) (execroot.RootPtr, []identity.ADT, error)
}
