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
	OgenEvalSpecToCore func(ogenapi.AnyEvalSpec) (execeval.OldEvalSpec, error)
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/uniqsym:Convert.*
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Convert.*
// goverter:extend orglang/go-engine/internal/adt/execvar/adapter:Data.*
// goverter:extend DataToEvalSnap1
// goverter:extend DataToEvalSnap2
var (
	DataToRootPtrMap func(map[uniqsym.ADT]EvalSnap2) (map[uniqsym.ADT]execeval.EvalSnap2, error)
	DataToSnapMap    func(map[uniqsym.ADT]EvalSnap1) (map[uniqsym.ADT]execeval.EvalSnap1, error)
)
