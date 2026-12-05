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

func (s *service) RetrieveDecSnapByID(ctx context.Context, id identity.ADT) (DecSnap, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSnap, error) {
		rec, err := s.decRepo.GetDecByID(txCtx, conn, id)
		if err != nil {
			return DecSnap{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSnap{}, err
		}
		return DecSnap{DecRec: rec, Sig: sig}, nil
	})
}

func (s *service) RetrieveDecSnapByQN(ctx context.Context, qn uniqsym.ADT) (DecSnap, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSnap, error) {
		rec, err := s.decRepo.GetDecByQN(txCtx, conn, qn)
		if err != nil {
			return DecSnap{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSnap{}, err
		}
		return DecSnap{DecRec: rec, Sig: sig}, nil
	})
}

func (s *service) RetrieveDecSnapsByIDs(ctx context.Context, ids []identity.ADT) ([]DecSnap, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]DecSnap, error) {
		recs, err := s.decRepo.GetDecsByIDs(txCtx, conn, ids)
		if err != nil {
			return nil, err
		}
		snaps := make([]DecSnap, 0, len(recs))
		for _, rec := range recs {
			sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
			if err != nil {
				return nil, err
			}
			snaps = append(snaps, DecSnap{DecRec: rec, Sig: sig})
		}
		return snaps, nil
	})
}

// RetrieveSigByCK loads immutable signature content independently of a declaration.
func (s *service) RetrieveSigByCK(ctx context.Context, key contkey.ADT) (typesig.SigRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (typesig.SigRec, error) {
		return s.sigRepo.GetSigByCK(txCtx, conn, key)
	})
}
