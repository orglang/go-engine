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

type API interface {
	Create(context.Context, descroot.RootRef, termsig.SigSpec) (identity.ADT, descroot.RootRef, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, DecRec, termsig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error)
	GetRecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
}
