package descroot

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Description aggregate references and enforces their OCC boundary.
type Repo interface {
	// AddRec inserts a new aggregate root at its initial revision.
	AddRec(context.Context, tx.Conn, RootRec) error
	// GetRec returns the persisted Description root record.
	GetRec(context.Context, tx.Conn, identity.ADT) (RootRec, error)
	// GetRecByNS returns the Description root with the given namespace.
	GetRecByNS(context.Context, tx.Conn, uniqsym.ADT) (RootRec, error)
	// AddImportRec persists an import owned by the given Description.
	AddImportRec(context.Context, tx.Conn, identity.ADT, ImportRec) error
	// GetImportRecByAliasQN resolves an import by its local fully qualified alias.
	GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (ImportRec, error)
	// TouchRef advances the persisted revision when the supplied revision matches.
	TouchRef(context.Context, tx.Conn, RootRef) error
}
