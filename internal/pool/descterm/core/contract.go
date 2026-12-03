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
	CreateDec(context.Context, descroot.RootRef, termsig.SigSpec) (identity.ADT, descroot.RootRef, error)
	RetrieveDecByID(context.Context, identity.ADT) (DecSpec, error)
	RetrieveDecByQN(context.Context, uniqsym.ADT) (DecSpec, error)
	RetrieveDecsByIDs(context.Context, []identity.ADT) ([]DecSpec, error)
	CreateDef(context.Context, descroot.RootRef, identity.ADT, ExprSpec) (descroot.RootRef, error)
	RetrieveDefByID(context.Context, identity.ADT) (DefSpec, error)
}

type DecRepo interface {
	AddDec(context.Context, tx.Conn, DecRec) error
	GetDecByID(context.Context, tx.Conn, identity.ADT) (DecRec, error)
	GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
	GetTermQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error)
}

type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, termsig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error)
}

type DefRepo interface {
	AddDef(context.Context, tx.Conn, identity.ADT, identity.ADT) error
	GetDefByID(context.Context, tx.Conn, identity.ADT) (DefRec, error)
	SetDefExprCK(context.Context, tx.Conn, identity.ADT, contkey.ADT) error
}

type ExprRepo interface {
	AddExpr(context.Context, tx.Conn, ExprSpec) error
	GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
