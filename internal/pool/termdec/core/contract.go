package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	Create(context.Context, descroot.RootRef, DecSpec) (identity.ADT, descroot.RootRef, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, DecRec, termsig.Rec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.Rec, error)
	GetRecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
}
