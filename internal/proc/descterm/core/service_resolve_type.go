package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolvedTypeQN struct {
	QN     uniqsym.ADT
	DescID identity.ADT
}

func (s *service) resolveTypeQNs(ctx context.Context, conn tx.Conn, root descroot.RootRec, refs []qualsym.ADT) (map[qualsym.ADT]resolvedTypeQN, []uniqsym.ADT, error) {
	resolved := make(map[qualsym.ADT]resolvedTypeQN, len(refs))
	resolvedQNs := make([]uniqsym.ADT, 0, len(refs))
	for _, ref := range refs {
		if existing, ok := resolved[ref]; ok {
			resolvedQNs = append(resolvedQNs, existing.QN)
			continue
		}

		scope := resolvedTypeQN{
			QN:     descroot.TypeQN(root.DescNS, ref.Name()),
			DescID: root.DescRef.DescID,
		}
		if qualifier := ref.Qualifier(); qualifier != symbol.Zero {
			aliasQN := root.DescNS.New(qualifier)
			importRec, err := s.descImpRepo.GetImportRecByAliasQN(ctx, conn, aliasQN)
			if err != nil {
				return nil, nil, fmt.Errorf("resolve imported Type alias %s: %w", qualifier, err)
			}
			importeeRoot, err := s.descRootRepo.GetRecByID(ctx, conn, importRec.ImporteeRef.DescID)
			if err != nil {
				return nil, nil, fmt.Errorf("resolve imported Description %s: %w", importRec.ImporteeRef.DescID, err)
			}
			scope = resolvedTypeQN{
				QN:     descroot.TypeQN(importeeRoot.DescNS, ref.Name()),
				DescID: importRec.ImporteeRef.DescID,
			}
		}
		resolved[ref] = scope
		resolvedQNs = append(resolvedQNs, scope.QN)
	}
	return resolved, resolvedQNs, nil
}
