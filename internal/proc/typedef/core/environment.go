package core

import (
	"iter"

	"orglang/go-engine/internal/adt/contkey"
)

func CollectEnv(recs iter.Seq[DefRec]) []contkey.ADT {
	exprIDs := []contkey.ADT{}
	for r := range recs {
		exprIDs = append(exprIDs, r.ExprCK)
	}
	return exprIDs
}
