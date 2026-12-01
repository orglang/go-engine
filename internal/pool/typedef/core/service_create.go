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

func (s *service) CreateTypeDefinition(ctx context.Context, expectedRoot descroot.RootRef, spec DefSpec) (_ identity.ADT, _ descroot.RootRef, err error) {
	nameAttr := slog.Any("name", spec.TypeName)
	s.log.Debug("type definition creation started", nameAttr, slog.Any("descRef", expectedRoot), slog.Any("spec", spec))
	newExpr, convErr := ConvertSpecToRec(spec.TypeExpr)
	if convErr != nil {
		return identity.ADT{}, descroot.RootRef{}, convErr
	}
	typeID := identity.New()
	newDef := DefRec{TypeID: typeID, ExprCK: newExpr.Key(), TypeExpr: newExpr}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		descRec, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		newDef.TypeQN = descroot.TypeQN(descRec.DescNS, spec.TypeName)
		newDef.DescRef = descRec.DescRef
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if transactErr != nil {
		s.log.Error("type definition creation failed", nameAttr)
		return identity.ADT{}, descroot.RootRef{}, transactErr
	}
	s.log.Debug("type definition creation succeeded", nameAttr, slog.Any("typeID", typeID), slog.Any("descRef", newDef.DescRef))
	return typeID, newDef.DescRef, nil
}
