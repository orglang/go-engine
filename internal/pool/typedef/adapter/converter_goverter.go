package adapter

import (
	"orglang/go-engine/internal/adt/descroot"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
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
	// goverter:map DescId DescID
	// goverter:map DescRn DescRN
	DescRootRefToRootRef func(webapi.AnyDescRootRef) (descroot.RootRef, error)
	// goverter:map DescID DescId
	// goverter:map DescRN DescRn
	RootRefToDescRootRef func(descroot.RootRef) webapi.AnyDescRootRef

	// goverter:map . DescRef
	// goverter:ignore TypeExpr
	DataToDefRec    func(DefRec) (typedef.DefRec, error)
	DataToDefRecs   func([]DefRec) ([]typedef.DefRec, error)
	DataToDefRecMap func(map[uniqsym.ADT]DefRec) (map[uniqsym.ADT]typedef.DefRec, error)
	// goverter:autoMap DescRef
	DataFromDefRec  func(typedef.DefRec) (DefRec, error)
	DataFromDefRecs func([]typedef.DefRec) ([]DefRec, error)
)
