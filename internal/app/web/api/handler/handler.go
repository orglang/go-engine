package handler

import (
	"context"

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

// fallback keeps the generated default responses for operations that have not
// yet been migrated. Nesting it ensures implemented operation interfaces take
// precedence in Handler's promoted method set.
type fallback struct {
	ogenapi.UnimplementedHandler
}

// Handler composes the Ogen adapters for all bounded contexts into the single
// generated API handler expected by ogen.Server.
type Handler struct {
	fallback
	proga.OgenHandler
	poolexeca.PoolExecOgenHandler
	pooltypea.PoolTypeOgenHandler
	poolterma.PoolTermOgenHandler
	procexeca.ProcessExecOgenHandler
	proctypea.ProcessTypeOgenHandler
	procterma.ProcessTermOgenHandler
}

var _ ogenapi.Handler = (*Handler)(nil)

// New combines the independently wired bounded-context handlers. Operations
// without an implementation continue to use ogen's explicit 501 fallback.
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
		fallback:               fallback{},
		OgenHandler:            program,
		PoolExecOgenHandler:    poolExec,
		PoolTypeOgenHandler:    poolType,
		PoolTermOgenHandler:    poolTerm,
		ProcessExecOgenHandler: processExec,
		ProcessTypeOgenHandler: processType,
		ProcessTermOgenHandler: processTerm,
	}
}

// ListProcessExecutions explicitly resolves the method shared by the generated
// fallback and the Process execution adapter. A nil adapter must retain the
// generated 501 response rather than dispatching through a nil embedded
// interface.
func (h *Handler) ListProcessExecutions(ctx context.Context, params ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootRef, error) {
	if h.ProcessExecOgenHandler == nil {
		return h.fallback.ListProcessExecutions(ctx, params)
	}
	return h.ProcessExecOgenHandler.ListProcessExecutions(ctx, params)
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
