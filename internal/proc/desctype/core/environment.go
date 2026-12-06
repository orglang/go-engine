package core

import (
	"iter"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
)

type Context struct {
	Assets map[symbol.ADT]ExprRec
	Liabs  map[symbol.ADT]ExprRec
}

func CollectEnv(recs iter.Seq[DefRec]) []contkey.ADT {
	ids := make([]contkey.ADT, 0)
	for rec := range recs {
		ids = append(ids, rec.ExprCK)
	}
	return ids
}
