package core

import (
	"context"
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootRef, name symbol.ADT, spec ExprSpec) (TypeRef, error) {
	var created TypeRef
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil { return err }
		next := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		var err error
		created, err = s.CreateDefInTx(txCtx, conn, next, name, spec)
		return err
	})
	if err != nil { return TypeRef{}, err }
	return created, nil
}

// CreateDefInTx creates a Type Definition using the caller's transaction and
// the already-established Description revision. It does not touch the root.
func (s *service) CreateDefInTx(ctx context.Context, conn tx.Conn, rootRef descroot.RootRef, name symbol.ADT, spec ExprSpec) (TypeRef, error) {
	exprRec, err := ConvertSpecToRec(spec)
	if err != nil { return TypeRef{}, err }
	if exprRec == nil { return TypeRef{}, errors.New("type Definition expression is empty") }
	root, err := s.descRootRepo.GetRecByID(ctx, conn, rootRef.DescID)
	if err != nil { return TypeRef{}, err }
	if root.DescRef.DescRN != rootRef.DescRN { return TypeRef{}, descroot.ErrConcurrentModification }
	typeQN := descroot.TypeQN(root.DescNS, name)
	typeRec, err := s.typeRepo.GetTypeByQN(ctx, conn, typeQN)
	if err != nil {
		if errors.Is(err, ErrTypeMissing) { return TypeRef{}, ErrTypeMissing }
		return TypeRef{}, err
	}
	if typeRec.DescID != rootRef.DescID { return TypeRef{}, fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN) }
	if typeRec.SigCK.IsEmpty() { return TypeRef{}, fmt.Errorf("%w: %v", ErrDecMissing, typeRec.TypeID) }
	if !typeRec.ExprCK.IsEmpty() { return TypeRef{}, fmt.Errorf("%w: %v", ErrDefAlreadyExists, typeRec.TypeID) }
	if err := s.exprRepo.AddExpr(ctx, conn, spec); err != nil { return TypeRef{}, err }
	created := TypeRef{RootRef: rootRef, TypeID: typeRec.TypeID}
	if err := s.defRepo.SaveDef(ctx, conn, DefRec{RootRef: rootRef, TypeID: created.TypeID, TypeQN: typeQN, ExprCK: exprRec.Key()}); err != nil {
		return TypeRef{}, err
	}
	return created, nil
}
