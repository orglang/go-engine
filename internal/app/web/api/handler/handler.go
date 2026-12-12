package handler

import (
	"context"
	"errors"

	"github.com/samber/do/v2"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	pooldescroot "orglang/go-engine/internal/pool/descroot/core"
	poolterma "orglang/go-engine/internal/pool/descterm/adapter"
	pooltypea "orglang/go-engine/internal/pool/desctype/adapter"
	poolexeca "orglang/go-engine/internal/pool/execeval/adapter"
	procdescroot "orglang/go-engine/internal/proc/descroot/core"
	procterma "orglang/go-engine/internal/proc/descterm/adapter"
	proctypea "orglang/go-engine/internal/proc/desctype/adapter"
	procexeca "orglang/go-engine/internal/proc/execeval/adapter"
	proga "orglang/go-engine/internal/prog/adapter"
)

// Handler composes the Ogen adapters for all bounded contexts into the single
// generated API handler expected by ogen.Server.
type Handler struct {
	proga.OgenHandler
	poolexeca.PoolExecOgenHandler
	pooltypea.PoolTypeOgenHandler
	poolterma.PoolTermOgenHandler
	procexeca.ProcessExecOgenHandler
	proctypea.ProcessTypeOgenHandler
	procterma.ProcessTermOgenHandler

	poolDescription pooldescroot.API
	procDescription procdescroot.API
}

var _ ogenapi.Handler = (*Handler)(nil)

// New combines the independently wired bounded-context handlers.
func New(
	program proga.OgenHandler,
	poolExec poolexeca.PoolExecOgenHandler,
	poolType pooltypea.PoolTypeOgenHandler,
	poolTerm poolterma.PoolTermOgenHandler,
	processExec procexeca.ProcessExecOgenHandler,
	processType proctypea.ProcessTypeOgenHandler,
	processTerm procterma.ProcessTermOgenHandler,
	poolDescription pooldescroot.API,
	procDescription procdescroot.API,
) *Handler {
	return &Handler{
		OgenHandler:            program,
		PoolExecOgenHandler:    poolExec,
		PoolTypeOgenHandler:    poolType,
		PoolTermOgenHandler:    poolTerm,
		ProcessExecOgenHandler: processExec,
		ProcessTypeOgenHandler: processType,
		ProcessTermOgenHandler: processTerm,
		poolDescription:        poolDescription,
		procDescription:        procDescription,
	}
}

// NewFromInjector resolves the bounded-context services from the application
// container and composes them into the single Ogen handler.
func NewFromInjector(i do.Injector) (*Handler, error) {
	program, err := do.Invoke[proga.OgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolExec, err := do.Invoke[poolexeca.PoolExecOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolType, err := do.Invoke[pooltypea.PoolTypeOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolTerm, err := do.Invoke[poolterma.PoolTermOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processExec, err := do.Invoke[procexeca.ProcessExecOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processType, err := do.Invoke[proctypea.ProcessTypeOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processTerm, err := do.Invoke[procterma.ProcessTermOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolDescription, err := do.Invoke[pooldescroot.API](i)
	if err != nil {
		return nil, err
	}
	procDescription, err := do.Invoke[procdescroot.API](i)
	if err != nil {
		return nil, err
	}
	return New(program, poolExec, poolType, poolTerm, processExec, processType, processTerm, poolDescription, procDescription), nil
}

// EditPoolDescription is implemented in the aggregate HTTP controller.
func (h *Handler) EditPoolDescription(ctx context.Context, req *ogenapi.PoolEditDescriptionRequest, params ogenapi.EditPoolDescriptionParams) (*ogenapi.PoolEditDescriptionResponse, error) {
	return nil, errors.New("pool description edit controller is not implemented")
}

// EditProcDescription is implemented in the aggregate HTTP controller.
func (h *Handler) EditProcDescription(ctx context.Context, req *ogenapi.ProcEditDescriptionRequest, params ogenapi.EditProcDescriptionParams) (*ogenapi.ProcEditDescriptionResponse, error) {
	return nil, errors.New("process description edit controller is not implemented")
}
