package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type service struct {
	decRepo      DecRepo
	sigRepo      SigRepo
	defRepo      DefRepo
	exprRepo     ExprRepo
	descRootRepo descroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
}

func NewService(decRepo DecRepo, sigRepo SigRepo, defRepo DefRepo, exprRepo ExprRepo, descRootRepo descroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor) API {
	return &service{decRepo: decRepo, sigRepo: sigRepo, defRepo: defRepo, exprRepo: exprRepo, descRootRepo: descRootRepo, typeDefRepo: typeDefRepo, transactor: transactor}
}

var _ API = (*service)(nil)

func (s *service) GetDecByID(ctx context.Context, id identity.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSpec, error) {
		rec, err := s.decRepo.GetDecByID(txCtx, conn, id)
		if err != nil {
			return DecSpec{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSpec{}, err
		}
		qn, err := s.decRepo.GetTermQNByID(txCtx, conn, rec.TermID)
		if err != nil {
			return DecSpec{}, err
		}
		return DecSpec{TermID: rec.TermID, TermQN: qn, DescRef: rec.DescRef, Sig: sig}, nil
	})
}

func (s *service) GetDecByQN(ctx context.Context, qn uniqsym.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSpec, error) {
		rec, err := s.decRepo.GetDecByQN(txCtx, conn, qn)
		if err != nil {
			return DecSpec{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSpec{}, err
		}
		return DecSpec{TermID: rec.TermID, TermQN: rec.TermQN, DescRef: rec.DescRef, Sig: sig}, nil
	})
}

func (s *service) GetDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecSpec, error) {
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
			qn, err := s.decRepo.GetTermQNByID(txCtx, conn, rec.TermID)
			if err != nil {
				return nil, err
			}
			out = append(out, DecSpec{TermID: rec.TermID, TermQN: qn, DescRef: rec.DescRef, Sig: sig})
		}
		return out, nil
	})
}

func (s *service) GetDecIDs(ctx context.Context) ([]identity.ADT, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]identity.ADT, error) {
		return s.decRepo.GetDecIDs(txCtx, conn)
	})
}

func implicit[T any](ctx context.Context, transactor tx.Transactor, fn func(context.Context, tx.Conn) (T, error)) (T, error) {
	var value T
	err := transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		var err error
		value, err = fn(txCtx, conn)
		return err
	})
	return value, err
}
