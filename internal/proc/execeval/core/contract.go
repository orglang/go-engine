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
	GetSnapByRootPtr(context.Context, tx.Conn, execroot.RootPtr) (EvalSnap, error)
	ListRootPtrsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.RootPtr, error)
}
