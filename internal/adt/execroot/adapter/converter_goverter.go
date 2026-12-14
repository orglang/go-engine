package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/seqnum/core:Convert.*
var (
	DataFromRootPtr  func(execroot.RootPtr) RootPtr
	DataFromRootPtrs func([]execroot.RootPtr) ([]RootPtr, error)
	DataToRootPtr    func(RootPtr) (execroot.RootPtr, error)
	DataToRootPtrs   func([]RootPtr) ([]execroot.RootPtr, error)
	DataToRootPtrMap func(map[uniqsym.ADT]RootPtr) (map[uniqsym.ADT]execroot.RootPtr, error)
)
