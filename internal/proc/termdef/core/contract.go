package core

import (
	"context"

	"orglang/go-engine/internal/adt/identity"
)

type API interface {
	RetrieveDefinition(context.Context, identity.ADT) (DefSpec, error)
}

type Repo interface {
	SetExprCK(context.Context, tx.Conn, identity.ADT, contkey.ADT) error
	GetRecByID(context.Context, tx.Conn, identity.ADT) (DefRec, error)
	InsertSpec(context.Context, tx.Conn, ExprSpec) error
	SelectSpecByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error)
}
