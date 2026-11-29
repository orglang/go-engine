package progroot

import (
	"context"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Program aggregate references and enforces their OCC boundary.
type Repo interface {
	// AddRec inserts a new aggregate root at its initial revision.
	AddRec(context.Context, tx.Conn, RootRef, string) error
	// GetRec returns the persisted Program root record.
	GetRec(context.Context, tx.Conn, identity.ADT) (RootRec, error)
	// TouchRef advances the persisted revision when the supplied revision matches.
	TouchRef(context.Context, tx.Conn, RootRef) error
}
