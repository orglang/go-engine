package core

import (
	"context"

	"orglang/go-engine/internal/adt/contkey"
	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateProgram(context.Context, uniqsym.ADT) (progroot.RootRef, error)
	CreateTypeDefinition(context.Context, progroot.RootRef, DefSpec) (DefSnap, error)
	Modify(context.Context, DefSnap) (DefSnap, error)
	RetrieveSnap(context.Context, identity.ADT) (DefSnap, error)
	RetreiveRefs(context.Context) ([]identity.ADT, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, DefRec) error
	ModifyRec(context.Context, tx.Conn, DefRec) error
	GetIDs(context.Context, tx.Conn) ([]identity.ADT, error)
	GetRecByID(context.Context, tx.Conn, identity.ADT) (DefRec, error)
	GetRecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DefRec, error)
	GetRecByQN(context.Context, tx.Conn, uniqsym.ADT) (DefRec, error)
	GetRecsByQNs(context.Context, tx.Conn, []uniqsym.ADT) ([]DefRec, error)
	SelectEnv(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]DefRec, error)
	AddExprRec(context.Context, tx.Conn, ExprRec) error
	SelectExprRecByCK(context.Context, tx.Conn, contkey.ADT) (ExprRec, error)
	SelectExprRecsByCKs(context.Context, tx.Conn, []contkey.ADT) ([]ExprRec, error)
	SelectExprEnv(context.Context, tx.Conn, []contkey.ADT) (map[contkey.ADT]ExprRec, error)
}
