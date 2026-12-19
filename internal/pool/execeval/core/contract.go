package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"

	identity "orglang/go-engine/internal/adt/identity/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/uniqsym"
)

type Repo interface {
	AddRec(context.Context, tx.Conn, EvalRec) error
	GetSnapByEvalPtr(context.Context, tx.Conn, execroot.EvalPtr) (EvalSnap2, error)
	GetSnapMapByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]EvalSnap1, error)
	ListEvalPtrsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.EvalPtr, error)
}

// VarRepo persists the variable records owned by a Pool Evaluation.
type VarRepo interface {
	AddRecs(context.Context, tx.Conn, []execvar.VarRec) error
}
