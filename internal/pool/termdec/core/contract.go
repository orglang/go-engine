package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	Create(context.Context, descroot.RootRef, DecSpec) (identity.ADT, descroot.RootRef, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, DecRec) error
	GetRecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
}
