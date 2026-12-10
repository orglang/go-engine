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
	ModifyRec(context.Context, tx.Conn, EvalMod) error
	GetSnapByRef(context.Context, tx.Conn, execroot.RootRef) (EvalSnap2, error)
	GetSnapMapByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]EvalSnap1, error)
	ListRefsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.RootRef, error)
}
