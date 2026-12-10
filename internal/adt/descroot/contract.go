package descroot

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Description aggregate references and enforces their OCC boundary.
type Repo interface {
	AddRec(context.Context, tx.Conn, RootRec) error
	GetRecByID(context.Context, tx.Conn, identity.ADT) (RootRec, error)
	GetRecByNS(context.Context, tx.Conn, uniqsym.ADT) (RootRec, error)
	TouchPtr(context.Context, tx.Conn, RootPtr) error
	UpdateDescNS(context.Context, tx.Conn, RootPtr, uniqsym.ADT, uniqsym.ADT) error
}
