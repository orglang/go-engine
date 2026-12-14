package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) ListExecutions(ctx context.Context, termID identity.ADT) ([]execroot.RootPtr, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]execroot.RootPtr, error) {
		return s.execEvalRepo.ListRootPtrsByTermID(txCtx, conn, termID)
	})
}
