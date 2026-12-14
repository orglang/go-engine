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
	DataFromRef  func(execroot.RootPtr) RootRef
	DataFromRefs func([]execroot.RootPtr) ([]RootRef, error)
	DataToRef    func(RootRef) (execroot.RootPtr, error)
	DataToRefs   func([]RootRef) ([]execroot.RootPtr, error)
	DataToRefMap func(map[uniqsym.ADT]RootRef) (map[uniqsym.ADT]execroot.RootPtr, error)
)
