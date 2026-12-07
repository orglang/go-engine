package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) resolveTypeQNs(ctx context.Context, conn tx.Conn, root descroot.RootRec, typeQNs []qualsym.ADT) (map[qualsym.ADT]descroot.RootRec, error) {
	resolved := make(map[qualsym.ADT]descroot.RootRec, len(typeQNs))
	for _, typeQN := range typeQNs {
		if existing, ok := resolved[typeQN]; ok {
			continue
		}

		scope := root
		if qualifier := typeQN.Qualifier(); qualifier != symbol.Zero {
			aliasQN := root.DescNS.New(qualifier)
			importeeRoot, err := s.descImpRepo.GetImporteeRootRecByAliasQN(ctx, conn, aliasQN)
			if err != nil {
				return nil, fmt.Errorf("resolve imported Type alias %s: %w", qualifier, err)
			}
			scope = importeeRoot
		}
		resolved[typeQN] = scope
		 	}
	return resolved, nil
}
