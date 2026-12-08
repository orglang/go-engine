package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootRef, spec DefSpec) (TypeRef, error) {
	exprRec, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return TypeRef{}, err
	}
	if exprRec == nil {
		return TypeRef{}, errors.New("type Definition expression is empty")
	}
	newCK := exprRec.Key()
	var result TypeRef
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		root, err := s.descRootRepo.GetRecByID(txCtx, conn, rootRef.DescID)
		if err != nil {
			return err
		}
		if root.DescRef.DescRN != rootRef.DescRN {
			return descroot.ErrConcurrentModification
		}

		typeQN := descroot.TypeQN(root.DescNS, spec.TypeName)
		typeRec, err := s.typeRepo.GetTypeByQN(txCtx, conn, typeQN)
		missing := errors.Is(err, ErrTypeMissing)
		if err != nil && !missing {
			return err
		}
		if missing {
			typeRec = TypeRec{
				RootRef: rootRef,
				TypeID:  identity.New(),
				TypeQN:  typeQN,
				SigCK:   option.None[contkey.ADT](),
				ExprCK:  option.None[contkey.ADT](),
			}
		} else if typeRec.DescID != rootRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN)
		} else if !typeRec.ExprCK.IsEmpty() && typeRec.ExprCK.Get() == newCK {
			result = TypeRef{RootRef: rootRef, TypeID: typeRec.TypeID}
			return nil
		}

		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil {
			return err
		}
		nextRoot := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		if missing {
			typeRec.RootRef = nextRoot
			if err := s.typeRepo.AddType(txCtx, conn, typeRec); err != nil {
				return err
			}
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec.TypeExpr); err != nil {
			return err
		}
		result = TypeRef{RootRef: nextRoot, TypeID: typeRec.TypeID}
		defRec := DefRec{RootRef: result.RootRef, TypeID: result.TypeID, TypeQN: typeQN, ExprCK: newCK}
		if typeRec.ExprCK.IsEmpty() {
			return s.defRepo.SaveDef(txCtx, conn, defRec)
		}
		return s.defRepo.SetDef(txCtx, conn, defRec, typeRec.ExprCK.Get())
	})
	if err != nil {
		return TypeRef{}, err
	}
	return result, nil
}
