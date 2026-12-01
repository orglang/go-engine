package core

import (
	"fmt"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
)

func ConvertRecToRef(rec LinearRec) execroot.RootRef {
	return rec.RootRef
}

func ConvertRecsToRefs(recs []LinearRec) []execroot.RootRef {
	if recs == nil {
		return nil
	}
	refs := make([]execroot.RootRef, len(recs))
	for i, rec := range recs {
		refs[i] = ConvertRecToRef(rec)
	}
	return refs
}

func ConvertRecsToRecMap[T VarRec](recs []T) (map[symbol.ADT]T, error) {
	recMap := make(map[symbol.ADT]T, len(recs))
	for _, rec := range recs {
		key := rec.GetChnlPH()
		if _, exists := recMap[key]; exists {
			return nil, fmt.Errorf("duplicate execution variable channel placeholder %q", symbol.ConvertToString(key))
		}
		recMap[key] = rec
	}
	return recMap, nil
}
