package core

import (
	"context"
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) ModifyDef(ctx context.Context, expectedRoot descroot.RootRef, id identity.ADT, spec ExprSpec) (DefSnap, error) {
	exprRec, err := ConvertSpecToRec(spec)
	if err != nil {
		return DefSnap{}, err
	}
	if exprRec == nil {
		return DefSnap{}, errors.New("type Definition expression is empty")
	}
	newCK := exprRec.Key()
	type currentState struct {
		rec  DefRec
		spec ExprSpec
	}
	current, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (currentState, error) {
		rec, e := s.defRepo.GetDefByRef(txCtx, conn, TypeRef{RootRef: expectedRoot, TypeID: id})
		if e != nil {
			return currentState{}, e
		}
		if rec.DescRN != expectedRoot.DescRN {
			return currentState{}, descroot.ErrConcurrentModification
		}
		old, e := s.exprRepo.GetExprByCK(txCtx, conn, rec.ExprCK)
		if e != nil {
			return currentState{}, e
		}
		return currentState{rec: rec, spec: old}, nil
	})
	if err != nil {
		return DefSnap{}, err
	}
	if current.rec.ExprCK == newCK {
		return DefSnap{RootRef: current.rec.RootRef, TypeID: current.rec.TypeID, TypeQN: current.rec.TypeQN, ExprCK: current.rec.ExprCK, TypeExpr: current.spec}, nil
	}
	var updated DefRec
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if e := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); e != nil {
			return e
		}
		if e := s.exprRepo.AddExpr(txCtx, conn, spec); e != nil {
			return e
		}
		updated = DefRec{
			RootRef: descroot.RootRef{DescID: expectedRoot.DescID, DescRN: expectedRoot.DescRN.Next()},
			TypeID:  id,
			TypeQN:  current.rec.TypeQN,
			ExprCK:  newCK,
		}
		return s.defRepo.SetDef(txCtx, conn, updated, current.rec.ExprCK)
	})
	if err != nil {
		return DefSnap{}, fmt.Errorf("modify Type Definition: %w", err)
	}
	return DefSnap{RootRef: updated.RootRef, TypeID: updated.TypeID, TypeQN: updated.TypeQN, ExprCK: updated.ExprCK, TypeExpr: spec}, nil
}
