package descimp

import (
	"context"

	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// Repo persists Description imports.
type Repo interface {
	AddImportRec(context.Context, tx.Conn, Rec) error
	GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (Rec, error)
}
