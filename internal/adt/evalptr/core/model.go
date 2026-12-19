package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
)

type Ptr struct {
	EvalID identity.ADT
	execroot.RootPtr
}
