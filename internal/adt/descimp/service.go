package descimp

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

func (s *service) Create(ctx context.Context, conn tx.Conn, importer descroot.RootRec, spec ImportSpec) (ImportRec, error) {
	importee, err := s.descRootRepo.GetRecByNS(ctx, conn, spec.DescNS)
	if err != nil {
		return ImportRec{}, fmt.Errorf("resolve importee Description namespace %s: %w", uniqsym.ConvertToString(spec.DescNS), err)
	}
	return newImportRec(importer, importee, spec)
}

func newImportRec(importer, importee descroot.RootRec, spec ImportSpec) (ImportRec, error) {
	if importee.DescRef.DescID == importer.DescRef.DescID {
		return ImportRec{}, ErrSelfReference
	}
	if !importee.DescNS.Equal(spec.DescNS) {
		return ImportRec{}, ErrSourceNamespaceMismatch
	}

	aliasQN := importer.DescNS.New(spec.AliasName)
	if importer.DescNS == (uniqsym.ADT{}) {
		aliasQN = uniqsym.New(spec.AliasName)
	}

	return ImportRec{
		ImportRef: ImportRef{
			RootRef:  importer.DescRef,
			ImportID: identity.New(),
		},
		DescRef: importee.DescRef,
		AliasQN: aliasQN,
	}, nil
}
