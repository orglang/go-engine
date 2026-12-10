package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) ListExecutions(ctx context.Context, termID identity.ADT) ([]execroot.RootRef, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]execroot.RootRef, error) {
		return s.execEvalRepo.ListRefsByTermID(txCtx, conn, termID)
	})
}
