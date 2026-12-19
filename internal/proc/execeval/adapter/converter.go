package adapter

import (
	"orglang/go-engine/internal/adt/execroot/adapter"
	identity "orglang/go-engine/internal/adt/identity/core"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func DataFromMod(source execeval.EvalMod) (EvalMod, error) {
	execRootPtrs, err := adapter.DataFromRootPtrs(source.ExecPtrs)
	if err != nil {
		return EvalMod{}, err
	}
	return EvalMod{
		ExecPtrs:   execRootPtrs,
		LinearVars: execvaradapter.DataFromLinearRecs(source.LinearVars),
	}, nil
}

func dataToTermPtr(source EvalRec) (descterm.TermPtr, error) {
	termID, err := identity.ConvertFromString(source.TermID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	return descterm.TermPtr{TermID: termID}, nil
}

func DataFromEvalRec(source execeval.EvalRec) EvalRec {
	return EvalRec{
		EvalID:   identity.ConvertToString(source.EvalPtr.EvalID),
		ExecID:   identity.ConvertToString(source.EvalPtr.RootPtr.ExecID),
		TermID:   identity.ConvertToString(source.TermPtr.TermID),
		LiabMode: int16(source.LiabMode),
	}
}
