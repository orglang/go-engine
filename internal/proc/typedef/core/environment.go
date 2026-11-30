package core

import (
	"iter"

	contkey "orglang/go-engine/internal/adt/contkey/core"
)

func CollectEnv(recs iter.Seq[DefRec]) []contkey.ADT {
	exprIDs := []contkey.ADT{}
	for r := range recs {
		exprIDs = append(exprIDs, r.ExprCK)
	}
	return exprIDs
}
