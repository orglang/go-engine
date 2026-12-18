package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

// Repo is the persistence port for Execution aggregate roots.
type Repo interface {
	AddRec(context.Context, tx.Conn, RootRec) error
	GetRecByID(context.Context, tx.Conn, identity.ADT) (RootRec, error)
	TouchRec(context.Context, tx.Conn, RootPtr) error

	// TouchRootPtr is retained for existing aggregate mutations during migration.
	TouchRootPtr(context.Context, tx.Conn, RootPtr) error
}
