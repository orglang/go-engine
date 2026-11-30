package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type Repo interface {
	AddRec(context.Context, tx.Conn, DecRec) error
	GetIDs(context.Context, tx.Conn) ([]identity.ADT, error)
	GetQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
	GetSnap(context.Context, tx.Conn, identity.ADT) (DecSnap, error)
	GetRecs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
	SelectEnv(context.Context, tx.Conn, []identity.ADT) (map[identity.ADT]DecRec, error)
}

type API interface {
	Create(context.Context, progroot.RootRef, DecSpec) (identity.ADT, progroot.RootRef, error)
	RetrieveSnap(context.Context, identity.ADT) (DecSnap, error)
	RetreiveRefs(context.Context) ([]identity.ADT, error)
}
