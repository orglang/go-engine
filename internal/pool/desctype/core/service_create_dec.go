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
	var created TypeRef
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil { return err }
		next := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		var err error
		created, err = s.CreateDecInTx(txCtx, conn, next, spec)
		return err
	})
	if err != nil { return TypeRef{}, err }
	return created, nil
}

// CreateDecInTx creates a Type Declaration using the caller's transaction and
// the already-established Description revision. It does not touch the root.
func (s *service) CreateDecInTx(ctx context.Context, conn tx.Conn, rootRef descroot.RootRef, spec typesig.SigSpec) (TypeRef, error) {
	sigRec, err := typesig.ConvertSpecToRec(spec)
	if err != nil { return TypeRef{}, err }
	sigCK, _, err := typesig.ContentKey(sigRec.TypeName, sigRec.Vars)
	if err != nil { return TypeRef{}, err }
	root, err := s.descRootRepo.GetRecByID(ctx, conn, rootRef.DescID)
	if err != nil { return TypeRef{}, err }
	if root.DescRef.DescRN != rootRef.DescRN { return TypeRef{}, descroot.ErrConcurrentModification }
	typeQN := descroot.TypeQN(root.DescNS, sigRec.TypeName)
	typeRec, err := s.typeRepo.GetTypeByQN(ctx, conn, typeQN)
	if err != nil {
		if !errors.Is(err, ErrTypeMissing) { return TypeRef{}, err }
		typeRec = TypeRec{RootRef: rootRef, TypeID: identity.New(), TypeQN: typeQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
		if err := s.typeRepo.AddType(ctx, conn, typeRec); err != nil { return TypeRef{}, err }
	} else if typeRec.DescID != rootRef.DescID {
		return TypeRef{}, fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN)
	}
	if !typeRec.SigCK.IsEmpty() { return TypeRef{}, fmt.Errorf("%w: %v", ErrAlreadyExists, typeRec.TypeID) }
	if err := s.sigRepo.AddSig(ctx, conn, sigCK, sigRec); err != nil { return TypeRef{}, err }
	created := TypeRef{RootRef: rootRef, TypeID: typeRec.TypeID}
	if err := s.decRepo.SaveDec(ctx, conn, DecRec{RootRef: rootRef, TypeID: created.TypeID, TypeQN: typeQN, SigCK: sigCK}); err != nil {
		return TypeRef{}, fmt.Errorf("save Type Declaration: %w", err)
	}
	return created, nil
}
