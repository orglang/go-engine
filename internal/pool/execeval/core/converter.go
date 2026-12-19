package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/adt/symbol"
)

func ConvertRecToPtr(rec EvalSnap2) execroot.RootPtr {
	return rec.EvalPtr.RootPtr
}

func ExtractExprCKs[T execvar.VarRec](vars []T) map[symbol.ADT]contkey.ADT {
	cks := make(map[symbol.ADT]contkey.ADT, len(vars))
	for _, v := range vars {
		if v.GetChnlPH() == symbol.Zero {
			continue
		}
		cks[v.GetChnlPH()] = v.GetExprCK()
	}
	return cks
}
