package adapter

import (
	typesig "orglang/go-engine/internal/adt/typesig/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
var (
	// goverter:map TypeVars Vars
	// goverter:extend OgenTypeVarToCore
	OgenProcTypeSigToCore func(ogenapi.ProcTypeSigSpec) (typesig.SigSpec, error)
)
