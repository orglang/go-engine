package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/token"
)

// API provides operations on an AgcyRoot identity aggregate.
type API interface {
	EditAgcy(context.Context, execroot.RootPtr, AgcySpec) (execroot.RootPtr, error)
	AuthAgcy(context.Context, execroot.RootPtr, SessSpec) (token.ADT, error)
	RetrieveAgcy(context.Context, execroot.RootPtr) (AgcyRec, error)
}
