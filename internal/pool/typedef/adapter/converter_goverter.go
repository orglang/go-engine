package adapter

import (
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"

	typedef "orglang/go-engine/internal/pool/typedef/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/uniqsym:Convert.*
// goverter:extend orglang/go-engine/internal/adt/seqnum/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/contkey/core:Convert.*
var (
	// goverter:map ProgId ProgID
	// goverter:map ProgRn ProgRN
	ProgRootRefToRootRef func(webapi.AnyProgRootRef) (progroot.RootRef, error)
	// goverter:map ProgID ProgId
	// goverter:map ProgRN ProgRn
	RootRefToProgRootRef func(progroot.RootRef) webapi.AnyProgRootRef

	// goverter:map . ProgRef
	// goverter:ignore TypeExpr
	DataToDefRec    func(DefRec) (typedef.DefRec, error)
	DataToDefRecs   func([]DefRec) ([]typedef.DefRec, error)
	DataToDefRecMap func(map[uniqsym.ADT]DefRec) (map[uniqsym.ADT]typedef.DefRec, error)
	// goverter:autoMap ProgRef
	DataFromDefRec  func(typedef.DefRec) (DefRec, error)
	DataFromDefRecs func([]typedef.DefRec) ([]DefRec, error)
)
