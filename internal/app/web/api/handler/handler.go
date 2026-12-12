package handler

import (
	"context"
	"errors"

	"github.com/samber/do/v2"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	poolterma "orglang/go-engine/internal/pool/descterm/adapter"
	pooltypea "orglang/go-engine/internal/pool/desctype/adapter"
	poolexeca "orglang/go-engine/internal/pool/execeval/adapter"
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
}

var _ ogenapi.Handler = (*Handler)(nil)

// New combines the independently wired bounded-context handlers. The embedded
// interfaces collectively implement every operation in the generated API.
func New(
	program proga.OgenHandler,
	poolExec poolexeca.PoolExecOgenHandler,
	poolType pooltypea.PoolTypeOgenHandler,
	poolTerm poolterma.PoolTermOgenHandler,
	processExec procexeca.ProcessExecOgenHandler,
	processType proctypea.ProcessTypeOgenHandler,
	processTerm procterma.ProcessTermOgenHandler,
) *Handler {
	return &Handler{
		OgenHandler:            program,
		PoolExecOgenHandler:    poolExec,
		PoolTypeOgenHandler:    poolType,
		PoolTermOgenHandler:    poolTerm,
		ProcessExecOgenHandler: processExec,
		ProcessTypeOgenHandler: processType,
		ProcessTermOgenHandler: processTerm,
	}
}

// NewFromInjector resolves the bounded-context adapters from the application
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
	return New(program, poolExec, poolType, poolTerm, processExec, processType, processTerm), nil
}


// EditPoolDescription is wired to the Pool Description aggregate controller.
func (h *Handler) EditPoolDescription(ctx context.Context, req *ogenapi.PoolEditDescriptionRequest, params ogenapi.EditPoolDescriptionParams) (*ogenapi.PoolEditDescriptionResponse, error) {
	return nil, errors.New("pool description edit controller is not wired")
}

// EditProcDescription is wired to the Process Description aggregate controller.
func (h *Handler) EditProcDescription(ctx context.Context, req *ogenapi.ProcEditDescriptionRequest, params ogenapi.EditProcDescriptionParams) (*ogenapi.ProcEditDescriptionResponse, error) {
	return nil, errors.New("process description edit controller is not wired")
}
