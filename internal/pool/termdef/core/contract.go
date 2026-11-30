package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	RetrieveDefinition(context.Context, identity.ADT) (DefSpec, error)
}

type Repo interface {
	GetByTermID(context.Context, tx.Conn, identity.ADT) (DefRec, error)
}
