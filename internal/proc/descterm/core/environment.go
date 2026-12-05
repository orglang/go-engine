package core

import (
	"iter"
	"orglang/go-engine/internal/adt/uniqsym"
)

func CollectEnv(recs iter.Seq[TermRec]) []uniqsym.ADT {
	values := make([]uniqsym.ADT, 0)
	for rec := range recs {
		values = append(values, rec.TermQN)
	}
	return values
}
