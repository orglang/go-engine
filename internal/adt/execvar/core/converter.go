package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/symbol"
)

func ConvertRecToPtr(rec LinearRec) execroot.RootPtr {
	return rec.EvalPtr.RootPtr
}

func ConvertRecsToPtrs(recs []LinearRec) []execroot.RootPtr {
	if recs == nil {
		return nil
	}
	refs := make([]execroot.RootPtr, len(recs))
	for i, rec := range recs {
		refs[i] = ConvertRecToPtr(rec)
	}
	return refs
}

func ConvertRecsToRecMap[T VarRec](recs []T) map[symbol.ADT]T {
	recMap := make(map[symbol.ADT]T, len(recs))
	for _, rec := range recs {
		recMap[rec.GetChnlPH()] = rec
	}
	return recMap
}
