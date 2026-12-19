package adapter

import (
	"orglang/go-engine/internal/adt/execroot/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	identity "orglang/go-engine/internal/adt/identity/core"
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

func dataToEvalPtr(source EvalRec) (execroot.EvalPtr, error) {
	evalID, err := identity.ConvertFromString(source.EvalID)
	if err != nil {
		return execroot.EvalPtr{}, err
	}
	execID, err := identity.ConvertFromString(source.ExecID)
	if err != nil {
		return execroot.EvalPtr{}, err
	}
	return execroot.EvalPtr{
		EvalID:  evalID,
		RootPtr: execroot.RootPtr{ExecID: execID},
	}, nil
}
