package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
)

func ConvertRecToRef(rec EvalSnap2) execroot.RootRef {
	return rec.RootRef
}

func ExtractExprCKs[T execvar.VarRec](vars []T) (map[symbol.ADT]contkey.ADT, error) {
	cks := make(map[symbol.ADT]contkey.ADT, len(vars))
	for _, v := range vars {
		key := v.GetChnlPH()
		if key == symbol.Zero {
			continue
		}
		if _, exists := cks[key]; exists {
			return nil, fmt.Errorf("duplicate execution variable channel placeholder %q", symbol.ConvertToString(key))
		}
		cks[key] = v.GetExprCK()
	}
	return cks, nil
}
