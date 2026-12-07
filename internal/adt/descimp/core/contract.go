package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// API creates Description imports from their specifications.
type API interface {
	Create(context.Context, tx.Conn, descroot.RootRec, ImportSpec) (ImportRec, error)
}

// Repo persists Description imports.
type Repo interface {
	AddImportRec(context.Context, tx.Conn, ImportRec) error
	GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (ImportRec, error)
	GetImporteeRootRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (descroot.RootRec, error)
}
