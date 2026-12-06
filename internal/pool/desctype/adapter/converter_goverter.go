package adapter

import (
	typesig "orglang/go-engine/internal/adt/typesig/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
var (
	// goverter:map TypeName TypeName
	// goverter:map Vars Vars
	OgenTypeSigToCore func(ogenapi.PoolTypeSigSpec) (typesig.SigSpec, error)
)
