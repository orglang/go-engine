package core

import (
	"context"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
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

// RetrieveSigByCK loads the immutable signature content independently of its
// Type Declaration record.
func (s *service) RetrieveSigByCK(ctx context.Context, key contkey.ADT) (typesig.SigRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (typesig.SigRec, error) {
		return s.sigRepo.GetSigByCK(txCtx, conn, key)
	})
}
