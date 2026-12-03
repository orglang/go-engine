package core

import (
	"context"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type Repo interface {
	AddRec(context.Context, tx.Conn, DecRec, termsig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error)
	GetIDs(context.Context, tx.Conn) ([]identity.ADT, error)
	GetQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
	GetSnap(context.Context, tx.Conn, identity.ADT) (DecSnap, error)
	GetRecs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
	SelectEnv(context.Context, tx.Conn, []identity.ADT) (map[identity.ADT]DecRec, error)
}

type API interface {
	Create(context.Context, descroot.RootRef, termsig.SigSpec) (identity.ADT, descroot.RootRef, error)
	RetrieveSnap(context.Context, identity.ADT) (DecSnap, error)
	RetreiveRefs(context.Context) ([]identity.ADT, error)
}
