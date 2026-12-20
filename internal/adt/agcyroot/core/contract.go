package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Agency aggregate roots and enforces their OCC boundary.
type Repo interface {
	AddRec(context.Context, tx.Conn, RootRec) error
	GetRecByID(context.Context, tx.Conn, identity.ADT) (RootRec, error)
	GetRecBySN(context.Context, tx.Conn, symbol.ADT) (RootRec, error)
	TouchRec(context.Context, tx.Conn, RootPtr) error
	UpdateSN(context.Context, tx.Conn, identity.ADT, symbol.ADT) error
}

// API provides transactional operations on Agency aggregates.
type API interface {
	EditAgcy(context.Context, RootRef, RootSpec) (RootPtr, error)
	RetrieveAgcy(context.Context, RootRef) (RootRec, error)
}
