package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	DriveAPI
	Take(context.Context, OldStepSpec) error
	RetrieveSnap(context.Context, execroot.RootPtr) (EvalVarsSnap, error)
	ListExecutions(context.Context, identity.ADT) ([]execroot.RootPtr, error)
}

type DriveAPI interface {
	DriveExec(context.Context, execroot.RootPtr, ExecSpec) (execroot.RootPtr, []identity.ADT, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, EvalRec) error
	ModifyRec(context.Context, tx.Conn, EvalMod) error
	GetSnapByRootPtr(context.Context, tx.Conn, execroot.RootPtr) (EvalSnap, error)
	ListRootPtrsByTermID(context.Context, tx.Conn, identity.ADT) ([]execroot.RootPtr, error)
}
