package adapter

import (
	"orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
// goverter:extend OgenUniqsymToCore
var (
	// goverter:map CommPh ChnlPH
	// goverter:map TermQn TermQN
	OgenEvalVarToCore func(ogenapi.AnyEvalVarSpec) (core.VarSpec, error)
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/uniqsym:Convert.*
// goverter:extend OgenUniqsymToCore
// goverter:extend OgenEvalVarToCore
var (
	// goverter:map TermQn TermQN
	OgenEvalSpecToCore func(ogenapi.AnyEvalSpec) (execeval.EvalSpec, error)
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/uniqsym:Convert.*
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Data.*
// goverter:extend DataToEvalSnap1
var (
	// goverter:map EvalPtr.EvalID EvalID
	// goverter:map . EvalPtr.RootPtr
	DataToEvalRec func(EvalRec) (execeval.EvalRec, error)
	// goverter:map EvalPtr.EvalID EvalID
	// goverter:map EvalPtr.RootPtr .
	DataFromEvalRec func(execeval.EvalRec) EvalRec
	// goverter:map EvalPtr.EvalID EvalID
	// goverter:map . EvalPtr.RootPtr
	DataToEvalSnap2 func(EvalSnap2) (execeval.EvalSnap2, error)
	// goverter:map EvalPtr.EvalID EvalID
	// goverter:map EvalPtr.RootPtr .
	DataFromEvalSnap2 func(execeval.EvalSnap2) EvalSnap2

	DataToRootPtrMap func(map[uniqsym.ADT]EvalSnap2) (map[uniqsym.ADT]execeval.EvalSnap2, error)
	DataToSnapMap    func(map[uniqsym.ADT]EvalSnap1) (map[uniqsym.ADT]execeval.EvalSnap1, error)
)
