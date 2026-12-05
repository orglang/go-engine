package core

import (
	"context"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txContext context.Context, txConn tx.Conn) (DecRec, error) {
		return s.decRepo.GetDecByQN(txContext, txConn, qn)
	})
}
