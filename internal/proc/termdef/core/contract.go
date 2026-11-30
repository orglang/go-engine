package core

import (
	"context"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateDefinition(context.Context, descroot.RootRef, identity.ADT, ExprSpec) (descroot.RootRef, error)
	RetrieveDefinition(context.Context, identity.ADT) (DefSpec, error)
}

type Repo interface {
	SetExprCK(context.Context, tx.Conn, identity.ADT, contkey.ADT) error
	GetRecByID(context.Context, tx.Conn, identity.ADT) (DefRec, error)
	InsertSpec(context.Context, tx.Conn, ExprSpec) error
	SelectSpecByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
