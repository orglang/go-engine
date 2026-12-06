package core

import (
	"context"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDescription(ctx context.Context, descNS uniqsym.ADT) (descroot.RootRef, error) {
	ref := descroot.New()
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.descRootRepo.AddRec(txCtx, conn, descroot.RootRec{DescRef: ref, DescNS: descNS})
	})
	if err != nil {
		return descroot.RootRef{}, err
	}
	return ref, nil
}
