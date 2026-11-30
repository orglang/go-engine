package execvar

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/identity"
)

func SampleVarRec() LinearRec {
	return LinearRec{
		RootRef: execroot.New(),
		CommID:  identity.New(),
		ChnlID:  identity.New(),
		ChnlPH:  "chnl-1",
		ExprCK:  1,
		ChnlBS:  LiabSide,
	}
}
