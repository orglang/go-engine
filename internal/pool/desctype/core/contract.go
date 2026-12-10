package core

import (
	"context"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateDesc(context.Context, uniqsym.ADT) (descroot.RootPtr, error)
	RetrieveTypeIDs(context.Context) ([]identity.ADT, error)
	CreateDec(ctx context.Context, rootPtr descroot.RootPtr, spec typesig.SigSpec) (TypePtr, error)
	RetrieveDecByID(context.Context, identity.ADT) (DecRec, error)
	RetrieveDecByQN(context.Context, uniqsym.ADT) (DecRec, error)
	RetrieveDecsByIDs(context.Context, []identity.ADT) ([]DecRec, error)
	RetrieveDecSnapByID(context.Context, identity.ADT) (DecSnap, error)
	RetrieveDecSnapByQN(context.Context, uniqsym.ADT) (DecSnap, error)
	RetrieveDecSnapsByIDs(context.Context, []identity.ADT) ([]DecSnap, error)
	CreateDef(ctx context.Context, rootPtr descroot.RootPtr, spec DefSpec) (TypePtr, error)
	ModifyDef(ctx context.Context, expectedRootPtr descroot.RootPtr, id identity.ADT, spec ExprSpec) (DefSnap, error)
	RetrieveDefByID(context.Context, identity.ADT) (DefRec, error)
	RetrieveDefSnapByID(context.Context, identity.ADT) (DefSnap, error)
	RetrieveDefSpecByID(context.Context, identity.ADT) (DefSpec, error)
}
type TypeRepo interface {
	GetTypeByQN(context.Context, tx.Conn, uniqsym.ADT) (TypeRec, error)
	GetTypeByID(context.Context, tx.Conn, identity.ADT) (TypeRec, error)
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
	GetDefByPtr(context.Context, tx.Conn, TypePtr) (DefRec, error)
}
type ExprRepo interface {
	AddExpr(context.Context, tx.Conn, ExprSpec) error
	GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, typesig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (typesig.SigRec, error)
}
