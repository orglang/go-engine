package core

import (
	"context"
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDec(ctx context.Context, rootRef descroot.RootRef, spec typesig.SigSpec) (TypeRef, error) {
	sigRec, err := typesig.ConvertSpecToRec(spec)
	if err != nil {
		return TypeRef{}, err
	}
	sigCK, _, err := typesig.ContentKey(sigRec.TypeName, sigRec.Vars)
	if err != nil {
		return TypeRef{}, err
	}
	var createdRef TypeRef
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		root, err := s.descRootRepo.GetRecByID(txCtx, conn, rootRef.DescID)
		if err != nil {
			return err
		}
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil {
			return err
		}
		root.DescRef = descroot.RootRef{DescID: root.DescRef.DescID, DescRN: rootRef.DescRN.Next()}
		typeQN := descroot.TypeQN(root.DescNS, sigRec.TypeName)
		typeRec, err := s.typeRepo.GetTypeByQN(txCtx, conn, typeQN)
		if err != nil {
			if !errors.Is(err, ErrTypeMissing) {
				return err
			}
			typeRec = TypeRec{RootRef: root.DescRef, TypeID: identity.New(), TypeQN: typeQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if err := s.typeRepo.AddType(txCtx, conn, typeRec); err != nil {
				return err
			}
		} else if typeRec.DescID != root.DescRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN)
		}
		if !typeRec.SigCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrAlreadyExists, typeRec.TypeID)
		}
		if err := s.sigRepo.AddSig(txCtx, conn, sigCK, sigRec); err != nil {
			return err
		}
		createdRef = TypeRef{RootRef: root.DescRef, TypeID: typeRec.TypeID}
		if err := s.decRepo.SaveDec(txCtx, conn, DecRec{RootRef: createdRef.RootRef, TypeID: createdRef.TypeID, TypeQN: typeQN, SigCK: sigCK}); err != nil {
			return fmt.Errorf("save Type Declaration: %w", err)
		}
		return nil
	})
	if err != nil {
		return TypeRef{}, err
	}
	return createdRef, nil
}
