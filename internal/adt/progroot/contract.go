package progroot

import (
	"context"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Program aggregate references and enforces their OCC boundary.
type Repo interface {
	// AddRef inserts a new aggregate root at its initial revision.
	AddRef(context.Context, tx.Conn, RootRef, uniqsym.ADT) error
	// TouchRef advances the persisted revision when the supplied revision matches.
	TouchRef(context.Context, tx.Conn, RootRef) error
	// AdvanceRef atomically increments a Program revision and returns the new reference.
	AdvanceRef(context.Context, tx.Conn, identity.ADT) (RootRef, error)
}
