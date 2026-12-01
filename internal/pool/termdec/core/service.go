package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/termvar"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type service struct {
	repo         Repo
	descRootRepo descroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func NewService(repo Repo, descRootRepo descroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{repo: repo, descRootRepo: descRootRepo, typeDefRepo: typeDefRepo, transactor: transactor, log: log}
}

var _ API = (*service)(nil)

func (s *service) Create(ctx context.Context, descRef descroot.RootRef, spec DecSpec) (_ identity.ADT, _ descroot.RootRef, err error) {
	qnAttr := slog.Any("termName", spec.TermName)
	s.log.Debug("creation started", qnAttr, slog.Any("descRef", descRef), slog.Any("spec", spec))

	termID := identity.New()
	newRoot := descroot.RootRef{DescID: descRef.DescID, DescRN: seqnum.Next(descRef.DescRN)}
	typeQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, variable := range spec.AssetVars {
		typeQNs = append(typeQNs, variable.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)

	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		descRec, err := s.descRootRepo.GetRec(txCtx, conn, descRef.DescID)
		if err != nil {
			return err
		}
		if err := s.descRootRepo.TouchRef(txCtx, conn, descRef); err != nil {
			return err
		}
		typeDefs, err := s.typeDefRepo.GetRecsByQNs(txCtx, conn, typeQNs)
		if err != nil {
			return err
		}
		liabTypeDef, ok := typeDefs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liabTypeDef.DescRef.DescID != descRef.DescID {
			return fmt.Errorf("provider type definition does not belong to description %v", descRef.DescID)
		}

		newLiabVar := termvar.VarRec{TypeID: liabTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabTypeDef.ExprCK}
		newAssetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, variable := range spec.AssetVars {
			typeDef, ok := typeDefs[variable.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", variable.TypeQN)
			}
			newAssetVars = append(newAssetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: variable.ChnlPH, ExprCK: typeDef.ExprCK})
		}

		newDec := DecRec{TermQN: descRec.DescNS.New(spec.TermName), TermID: termID, DescRef: newRoot, LiabVar: newLiabVar, AssetVars: newAssetVars}
		return s.repo.AddRec(txCtx, conn, newDec)
	})
	if transactErr != nil {
		s.log.Error("creation failed", qnAttr, slog.Any("descRef", descRef), slog.Any("error", transactErr))
		return identity.ADT{}, descroot.RootRef{}, transactErr
	}
	s.log.Debug("creation succeeded", qnAttr, slog.Any("termID", termID), slog.Any("descRef", newRoot))
	return termID, newRoot, nil
}
