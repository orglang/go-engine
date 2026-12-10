package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootPtr descroot.RootPtr, spec DefSpec) (TypePtr, error) {
	exprRec, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return TypePtr{}, err
	}
	if exprRec == nil {
		return TypePtr{}, errors.New("type Definition expression is empty")
	}
	newCK := exprRec.Key()
	var result TypePtr
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		root, err := s.descRootRepo.GetRecByID(txCtx, conn, rootPtr.DescID)
		if err != nil {
			return err
		}
		if root.RootPtr.DescRN != rootPtr.DescRN {
			return descroot.ErrConcurrentModification
		}

		typeQN := descroot.TypeQN(root.DescNS, spec.TypeName)
		typeRec, err := s.typeRepo.GetTypeByQN(txCtx, conn, typeQN)
		missing := errors.Is(err, ErrTypeMissing)
		if err != nil && !missing {
			return err
		}
		switch {
		case missing:
			typeRec = TypeRec{
				RootPtr: rootPtr,
				TypeID:  identity.New(),
				TypeQN:  typeQN,
				SigCK:   option.None[contkey.ADT](),
				ExprCK:  option.None[contkey.ADT](),
			}
		case typeRec.DescID != rootPtr.DescID:
			return fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN)
		case !typeRec.ExprCK.IsEmpty() && typeRec.ExprCK.Get() == newCK:
			result = TypePtr{RootPtr: rootPtr, TypeID: typeRec.TypeID}
			return nil
		default:
		}

		if err := s.descRootRepo.TouchPtr(txCtx, conn, rootPtr); err != nil {
			return err
		}
		nextRootPtr := descroot.RootPtr{DescID: rootPtr.DescID, DescRN: rootPtr.DescRN.Next()}
		if missing {
			typeRec.RootPtr = nextRootPtr
			if err := s.typeRepo.AddType(txCtx, conn, typeRec); err != nil {
				return err
			}
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec.TypeExpr); err != nil {
			return err
		}
		result = TypePtr{RootPtr: nextRootPtr, TypeID: typeRec.TypeID}
		defRec := DefRec{RootPtr: result.RootPtr, TypeID: result.TypeID, TypeQN: typeQN, ExprCK: newCK}
		return s.defRepo.SaveDef(txCtx, conn, defRec)
	})
	if err != nil {
		return TypePtr{}, err
	}
	return result, nil
}
