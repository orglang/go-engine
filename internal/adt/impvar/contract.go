package impvar

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Description import variables.
type Repo interface {
	GetVarByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (Var, error)
	GetVarsByImporterID(context.Context, tx.Conn, identity.ADT) ([]Var, error)
	UpsertVars(context.Context, tx.Conn, uniqsym.ADT, []Var) error
}
