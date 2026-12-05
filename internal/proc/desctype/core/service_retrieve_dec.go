package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecRec, error) {
		return s.decRepo.GetDecByID(txCtx, conn, id)
	})
}

func (s *service) RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecRec, error) {
		return s.decRepo.GetDecByQN(txCtx, conn, qn)
	})
}

func (s *service) RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]DecRec, error) {
		return s.decRepo.GetDecsByIDs(txCtx, conn, ids)
	})
}
