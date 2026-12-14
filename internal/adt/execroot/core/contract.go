package core

import (
	"context"

	"orglang/go-engine/internal/lib/tx"
)

// Repo is the persistence port for execution aggregate revision tracking.
type Repo interface {
	TouchRootPtr(context.Context, tx.Conn, RootPtr) error
}
