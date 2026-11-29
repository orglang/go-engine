package progroot

import (
	"context"

	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Program aggregate references and enforces their OCC boundary.
type Repo interface {
	// AddRef inserts a new aggregate root at its initial revision.
	AddRef(context.Context, tx.Conn, RootRef) error
	// TouchRef advances the persisted revision when the supplied revision matches.
	TouchRef(context.Context, tx.Conn, RootRef) error
	// AddProviderBinding associates a Provider Type QN with a newly created Program.
	AddProviderBinding(context.Context, tx.Conn, uniqsym.ADT, RootRef) error
}
