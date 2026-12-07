package core

import (
	"context"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateDescription(context.Context, uniqsym.ADT) (descroot.RootRef, error)
	RetrieveTypeIDs(context.Context) ([]identity.ADT, error)
	CreateDec(context.Context, descroot.RootRef, typesig.SigSpec) (TypeRef, error)
	RetrieveDecByID(context.Context, identity.ADT) (DecRec, error)
	RetrieveDecByQN(context.Context, uniqsym.ADT) (DecRec, error)
	RetrieveDecsByIDs(context.Context, []identity.ADT) ([]DecRec, error)
	RetrieveDecSnapByID(context.Context, identity.ADT) (DecSnap, error)
	RetrieveDecSnapByQN(context.Context, uniqsym.ADT) (DecSnap, error)
	RetrieveDecSnapsByIDs(context.Context, []identity.ADT) ([]DecSnap, error)
	CreateDef(context.Context, descroot.RootRef, symbol.ADT, ExprSpec) (TypeRef, error)
	ModifyDef(context.Context, descroot.RootRef, identity.ADT, ExprSpec) (DefSnap, error)
	RetrieveDefByID(context.Context, identity.ADT) (DefRec, error)
	RetrieveDefSnapByID(context.Context, identity.ADT) (DefSnap, error)
	RetrieveDefSpecByID(context.Context, identity.ADT) (DefSpec, error)
}
type TypeRepo interface {
	GetTypeByQN(context.Context, tx.Conn, uniqsym.ADT) (TypeRec, error)
	GetTypesByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]TypeRec, error)
	GetTypeIDs(context.Context, tx.Conn) ([]identity.ADT, error)
	AddType(context.Context, tx.Conn, TypeRec) error
}
type DecRepo interface {
	SaveDec(context.Context, tx.Conn, DecRec) error
	GetDecByID(context.Context, tx.Conn, identity.ADT) (DecRec, error)
	GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
}
type DefRepo interface {
	SaveDef(context.Context, tx.Conn, DefRec) error
	GetDefByRef(context.Context, tx.Conn, TypeRef) (DefRec, error)
	SetDef(context.Context, tx.Conn, DefRec, contkey.ADT) error
}
type ExprRepo interface {
	AddExpr(context.Context, tx.Conn, ExprSpec) error
	GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, typesig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (typesig.SigRec, error)
}


// TxAPI exposes Type creation operations for orchestration that already owns a transaction.
type TxAPI interface {
	CreateDecInTx(context.Context, tx.Conn, descroot.RootRef, typesig.SigSpec) (TypeRef, error)
	CreateDefInTx(context.Context, tx.Conn, descroot.RootRef, symbol.ADT, ExprSpec) (TypeRef, error)
}
