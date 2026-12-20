package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	DriveAPI
	Run(context.Context, OldEvalSpec) (execroot.EvalPtr, error)
	Take(context.Context, OldStepSpec) error
	Spawn(context.Context, OldStepSpec) (execroot.EvalPtr, error)
	ListExecutions(context.Context, identity.ADT) ([]execroot.EvalPtr, error)
}

type DriveAPI interface {
	DriveExec(context.Context, execroot.RootPtr, ExecSpec) (execroot.RootPtr, []identity.ADT, error)
}

type Broker interface {
	Subscribe(api API)
	SendSpec(OldStepSpec) error
}

type Repo interface {
	AddRec(context.Context, tx.Conn, EvalRec) error
	AddVars(context.Context, tx.Conn, []execvar.VarRec) error
	GetSnapByEvalPtr(context.Context, tx.Conn, execroot.EvalPtr) (EvalSnap2, error)
	GetSnapMapByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]EvalSnap1, error)
	ListEvalPtrsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.EvalPtr, error)
}

// VarRepo persists the variable records owned by a Pool Evaluation.
type VarRepo interface {
	AddRecs(context.Context, tx.Conn, []execvar.VarRec) error
}
