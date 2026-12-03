package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]DecSpec, error) {
		recs, err := s.decRepo.GetDecsByIDs(txCtx, conn, ids)
		if err != nil {
			return nil, err
		}
		out := make([]DecSpec, 0, len(recs))
		for _, rec := range recs {
			sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
			if err != nil {
				return nil, err
			}
			out = append(out, DecSpec{TermRef: TermRef{RootRef: rec.DescRef, TermID: rec.TermID}, TermQN: rec.TermQN, DescRef: rec.DescRef, Sig: sig})
		}
		return out, nil
	})
}
