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
	// goverter:map . RootPtr | dataToRootPtr
	// goverter:ignore TermQN
	DataToEvalRec func(EvalRec) (execeval.EvalRec, error)
	// goverter:autoMap RootPtr
	// goverter:ignore ExecRN
	// goverter:ignore TermQN
	DataFromEvalRec func(execeval.EvalRec) EvalRec
	// goverter:ignore ExecRN
	dataToRootPtr func(EvalRec) (execroot.RootPtr, error)
)
