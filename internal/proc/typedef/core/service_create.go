package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

func (s *service) CreateDescription(ctx context.Context, descNS uniqsym.ADT) (descroot.RootRef, error) {
	ref := descroot.New()
	rec := descroot.RootRec{DescRef: ref, DescNS: descNS}
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.descRootRepo.AddRec(txCtx, conn, rec)
	})
	if err != nil {
		s.log.Error("description creation failed", slog.String("descNS", uniqsym.ConvertToString(descNS)))
		return descroot.RootRef{}, err
	}
	s.log.Debug("description creation succeeded", slog.String("descNS", uniqsym.ConvertToString(descNS)), slog.Any("descRef", ref))
	return ref, nil
}

func (s *service) CreateTypeDefinition(ctx context.Context, expectedRoot descroot.RootRef, spec DefSpec) (_ DefSnap, err error) {
	nameAttr := slog.Any("name", spec.TypeName)
	s.log.Debug("type definition creation started", nameAttr, slog.Any("descRef", expectedRoot), slog.Any("spec", spec))
	newExpr, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	newDef := DefRec{TypeID: identity.New(), ExprCK: newExpr.Key()}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		descRec, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		newDef.TypeQN = descroot.TypeQN(descRec.DescNS, spec.TypeName)
		newDef.DescRef = descRec.DescRef
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if err != nil {
		s.log.Error("type definition creation failed", nameAttr)
		return DefSnap{}, err
	}
	s.log.Debug("type definition creation succeeded", nameAttr, slog.Any("typeID", newDef.TypeID), slog.Any("descRef", newDef.DescRef))
	return DefSnap{TypeID: newDef.TypeID, DescRef: newDef.DescRef, DefSpec: DefSpec{TypeName: newDef.TypeQN.Sym(), TypeExpr: spec.TypeExpr}}, nil
}
