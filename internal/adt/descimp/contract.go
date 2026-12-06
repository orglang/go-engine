package descimp

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// API resolves Description import specifications.
type API interface {
	Resolve(context.Context, tx.Conn, descroot.RootRec, ImportSpec) (Rec, error)
}

// Repo persists Description imports.
type Repo interface {
	AddImportRec(context.Context, tx.Conn, Rec) error
	GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (Rec, error)
}
