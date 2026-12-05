package core

import (
	"context"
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
	ref := TypeRef{RootRef: rootRef, TypeID: identity.New()}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil {
			return err
		}
		root, err := s.descRootRepo.GetRec(txCtx, conn, rootRef.DescID)
		if err != nil {
			return err
		}
		if err := s.sigRepo.AddSig(txCtx, conn, sigCK, sigRec); err != nil {
			return err
		}
		rec := DecRec{TypeRef: ref, TypeQN: descroot.TypeQN(root.DescNS, sigRec.TypeName), SigCK: sigCK}
		if err := s.decRepo.SaveDec(txCtx, conn, rec); err != nil {
			return fmt.Errorf("save Type Declaration: %w", err)
		}
		return nil
	})
	if err != nil {
		return TypeRef{}, err
	}
	return ref, nil
}

var _ = contkey.Zero
var _ = option.None[contkey.ADT]
