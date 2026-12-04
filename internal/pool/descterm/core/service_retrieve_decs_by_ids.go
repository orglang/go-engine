package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecRec, error) {
	return implicit(ctx, s.transactor, func(txContext context.Context, txConn tx.Conn) ([]DecRec, error) {
		return s.decRepo.GetDecsByIDs(txContext, txConn, ids)
	})
}
