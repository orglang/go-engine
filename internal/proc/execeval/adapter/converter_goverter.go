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
	// goverter:map . EvalPtr | dataToEvalPtr
	// goverter:map . EvalPtr | dataToEvalPtr
	// goverter:map . TermPtr | dataToTermPtr
	DataToEvalRec func(EvalRec) (execeval.EvalRec, error)
	// goverter:ignore ExecRN
	dataToEvalPtr func(EvalRec) (execroot.EvalPtr, error)
	// goverter:map EvalPtr.EvalID EvalID
	// goverter:map EvalPtr.RootPtr.ExecID ExecID
	// goverter:map TermPtr.TermID TermID
	// goverter:map LiabMode LiabMode
	DataFromEvalRec func(execeval.EvalRec) EvalRec
)
