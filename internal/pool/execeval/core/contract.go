package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type Repo interface {
	AddRec(context.Context, tx.Conn, EvalRec) error
	GetSnapByRootPtr(context.Context, tx.Conn, execroot.RootPtr) (EvalSnap2, error)
	GetSnapMapByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]EvalSnap1, error)
	ListRootPtrsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.RootPtr, error)
}
