package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	descRootRepo descroot.Repo
}

func NewService(descRootRepo descroot.Repo) API {
	return &service{descRootRepo: descRootRepo}
}

var _ API = (*service)(nil)

func (s *service) Create(ctx context.Context, conn tx.Conn, importer descroot.RootRec, spec VarSpec) (VarRec, error) {
	importee, err := s.descRootRepo.GetRecByNS(ctx, conn, spec.DescNS)
	if err != nil {
		return VarRec{}, fmt.Errorf("resolve importee Description namespace %s: %w", uniqsym.ConvertToString(spec.DescNS), err)
	}
	return newVarRec(importer, importee, spec)
}

func newVarRec(importer, importee descroot.RootRec, spec VarSpec) (VarRec, error) {
	if importee.RootPtr.DescID == importer.RootPtr.DescID {
		return VarRec{}, ErrSelfReference
	}
	if !importee.DescNS.Equal(spec.DescNS) {
		return VarRec{}, ErrImporteeNamespaceMismatch
	}

	aliasQN := importer.DescNS.New(spec.AliasName)
	if importer.DescNS == (uniqsym.ADT{}) {
		aliasQN = uniqsym.New(spec.AliasName)
	}

	return VarRec{
		ImportID:    identity.New(),
		ImporterPtr: importer.RootPtr,
		ImporteePtr: importee.RootPtr,
		DescNS:      importee.DescNS,
		AliasQN:     aliasQN,
	}, nil
}
