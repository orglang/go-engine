package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Data.*
var (
	// goverter:map . ExecPtr | dataToRootPtr
	// goverter:map TermID TermPtr.TermID
	DataToEvalRec func(EvalRec) (execeval.EvalRec, error)
	// goverter:autoMap ExecPtr
	// goverter:map TermPtr.TermID TermID
	DataFromEvalRec func(execeval.EvalRec) EvalRec
	// goverter:ignore ExecRN
	dataToRootPtr func(EvalRec) (execroot.RootPtr, error)
)
