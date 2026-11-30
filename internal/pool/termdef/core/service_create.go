package core

import (
	"context"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDefinition(ctx context.Context, expectedRoot descroot.RootRef, termID identity.ADT, spec ExprSpec) (descroot.RootRef, error) {
	rec, err := ConvertSpecToRec(spec)
	if err != nil {
		return descroot.RootRef{}, err
	}
	exprCK := rec.ContentKey()

	var updatedRoot descroot.RootRef
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		initialRoot, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		if initialRoot.DescRef.DescRN != expectedRoot.DescRN {
			return descroot.ErrConcurrentModification
		}
		if err := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		rootRec, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		termRec, err := s.termDefRepo.GetByTermID(txCtx, conn, termID)
		if err != nil {
			return err
		}
		if termRec.DescID != expectedRoot.DescID {
			return fmt.Errorf("%w: %v does not belong to description %v", ErrTermDoesNotExist, termID, expectedRoot.DescID)
		}
		if termRec.Expr != nil {
			return fmt.Errorf("%w: %v", ErrDefinitionAlreadyExists, termID)
		}
		if err := s.termDefRepo.InsertSpec(txCtx, conn, spec); err != nil {
			return err
		}
		if err := s.termDefRepo.SetExprCK(txCtx, conn, termID, exprCK); err != nil {
			return err
		}
		updatedRoot = rootRec.DescRef
		return nil
	})
	if err != nil {
		return descroot.RootRef{}, err
	}
	return updatedRoot, nil
}
