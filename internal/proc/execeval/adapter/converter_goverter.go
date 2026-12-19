package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Data.*
var (
	// goverter:map . EvalPtr | dataToEvalPtr
	// goverter:map . TermPtr | dataToTermPtr
	DataToEvalRec func(EvalRec) (execeval.EvalRec, error)
	// goverter:autoMap EvalPtr
	// goverter:map TermPtr.TermID TermID
	DataFromEvalRec func(execeval.EvalRec) EvalRec
	// goverter:ignore ExecRN
	dataToEvalPtr func(EvalRec) (execroot.EvalPtr, error)
	dataToTermPtr func(EvalRec) (descterm.TermPtr, error)
)
