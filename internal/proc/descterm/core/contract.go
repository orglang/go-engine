package core

import (
	"context"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateDec(context.Context, descroot.RootRef, termsig.SigSpec) (TermRef, error)
	RetrieveDecByID(context.Context, identity.ADT) (DecRec, error)
	RetrieveDecByQN(context.Context, uniqsym.ADT) (DecRec, error)
	RetrieveDecsByIDs(context.Context, []identity.ADT) ([]DecRec, error)
	CreateDef(context.Context, descroot.RootRef, symbol.ADT, ExprSpec) (TermRef, error)
	RetrieveDefByID(context.Context, identity.ADT) (DefRec, error)
	RetrieveDefSpecByID(context.Context, identity.ADT) (DefSpec, error)
}

// TxAPI exposes Term creation operations for orchestration that already owns a transaction.
type TxAPI interface {
	CreateDecInTx(context.Context, tx.Conn, descroot.RootRef, termsig.SigSpec) (TermRef, error)
	CreateDefInTx(context.Context, tx.Conn, descroot.RootRef, symbol.ADT, ExprSpec) (TermRef, error)
}

type TermRepo interface {
	GetTermByQN(context.Context, tx.Conn, uniqsym.ADT) (TermRec, error)
	GetTermByRef(context.Context, tx.Conn, TermRef) (TermRec, error)
	AddTerm(context.Context, tx.Conn, TermRec) error
}
type DecRepo interface {
	SaveDec(context.Context, tx.Conn, DecRec) error
	GetDecByRef(context.Context, tx.Conn, TermRef) (DecRec, error)
	GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
}
type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, termsig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error)
}
type DefRepo interface {
	SaveDef(context.Context, tx.Conn, DefRec) error
	GetDefByRef(context.Context, tx.Conn, TermRef) (DefRec, error)
}
type ExprRepo interface {
	AddExpr(context.Context, tx.Conn, ExprSpec) error
	GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
