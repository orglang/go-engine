package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// API creates Description imports from their specifications.
type API interface {
	Create(context.Context, tx.Conn, descroot.RootRec, VarSpec) (VarRec, error)
}

// Repo persists Description imports.
type Repo interface {
	AddVarRec(context.Context, tx.Conn, VarRec) error
	GetVarRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (VarRec, error)
	GetVarRecsByImporterPtr(context.Context, tx.Conn, descroot.RootPtr) ([]VarRec, error)
	ReplaceVarRecs(context.Context, tx.Conn, descroot.RootPtr, []VarRec) error
	GetImporteeRootRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (descroot.RootRec, error)
}
