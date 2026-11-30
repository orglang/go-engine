package core

import (
	"context"
	"orglang/go-engine/internal/lib/tx"

	execvar "orglang/go-engine/internal/adt/execvar/core"
)

type Repo interface {
	AddRecs(context.Context, tx.Conn, []execvar.VarRec) error
}
