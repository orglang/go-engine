package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
	termdec "orglang/go-engine/internal/pool/termdec/core"
)

func NewService(descRootRepo descroot.Repo, termDecRepo termdec.Repo, termDefRepo Repo, transactor tx.Transactor) API {
	return &service{descRootRepo: descRootRepo, termDecRepo: termDecRepo, termDefRepo: termDefRepo, transactor: transactor}
}

type service struct {
	descRootRepo descroot.Repo
	termDecRepo  termdec.Repo
	termDefRepo  Repo
	transactor   tx.Transactor
}

var _ API = (*service)(nil)

func (s *service) RetrieveDefinition(ctx context.Context, termID identity.ADT) (DefSpec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefSpec, error) {
		rec, err := s.termDefRepo.GetByTermID(txCtx, conn, termID)
		if err != nil {
			return DefSpec{}, err
		}
		if rec.Expr == nil {
			return DefSpec{}, DefinitionMissing(termID)
		}
		termQN, err := s.termDecRepo.GetQNByID(txCtx, conn, rec.TermID)
		if err != nil {
			return DefSpec{}, err
		}
		return DefSpec{TermQN: termQN, Expr: rec.Expr}, nil
	})
}
