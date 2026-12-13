package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type Repo interface {
	AddRec(context.Context, tx.Conn, EvalRec) error
	ModifyRec(context.Context, tx.Conn, EvalMod) error
	GetSnapByRef(context.Context, tx.Conn, execroot.RootRef) (EvalVarsSnapRec, error)
	ListRefsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.RootRef, error)
}
