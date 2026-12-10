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
	CreateDec(ctx context.Context, rootPtr descroot.RootPtr, spec termsig.SigSpec) (TermPtr, error)
	RetrieveDecByID(ctx context.Context, id identity.ADT) (DecRec, error)
	RetrieveDecSnapByID(ctx context.Context, id identity.ADT) (DecSnap, error)
	RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecRec, error)
	RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecRec, error)
	CreateDef(ctx context.Context, rootPtr descroot.RootPtr, spec DefSpec) (TermPtr, error)
	RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error)
	RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error)
}

type TermRepo interface {
	GetTermByQN(context.Context, tx.Conn, uniqsym.ADT) (TermRec, error)
	GetTermByPtr(context.Context, tx.Conn, TermPtr) (TermRec, error)
	AddTerm(context.Context, tx.Conn, TermRec) error
}
type DecRepo interface {
	SaveDec(context.Context, tx.Conn, DecRec) error
	GetDecByPtr(context.Context, tx.Conn, TermPtr) (DecRec, error)
	GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
}
type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, termsig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error)
}
type DefRepo interface {
	SaveDef(context.Context, tx.Conn, DefRec) error
	GetDefByPtr(context.Context, tx.Conn, TermPtr) (DefRec, error)
}
type ExprRepo interface {
	AddExpr(context.Context, tx.Conn, ExprSpec) error
	GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
