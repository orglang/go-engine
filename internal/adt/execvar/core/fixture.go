package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)

func SampleVarRec() LinearRec {
	return LinearRec{
		EvalPtr:  execroot.EvalPtr{EvalID: identity.New(), RootPtr: execroot.New()},
		CommID:   identity.New(),
		ChnlID:   identity.New(),
		ChnlPH:   "chnl-1",
		ExprCK:   1,
		ChnlSide: LiabSide,
	}
}
