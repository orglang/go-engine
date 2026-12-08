package handler

import (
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
	poolexeca.PoolExecutionOgenHandler
	pooltypea.PoolTypeOgenHandler
	poolterma.PoolTermOgenHandler
	procexeca.ProcessExecutionOgenHandler
	proctypea.ProcessTypeOgenHandler
	procterma.ProcessTermOgenHandler
}

var _ ogenapi.Handler = (*Handler)(nil)

// New combines the independently wired bounded-context handlers. Operations
// without an implementation continue to use ogen's explicit 501 fallback.
func New(
	program proga.OgenHandler,
	poolExecution poolexeca.PoolExecutionOgenHandler,
	poolType pooltypea.PoolTypeOgenHandler,
	poolTerm poolterma.PoolTermOgenHandler,
	processExecution procexeca.ProcessExecutionOgenHandler,
	processType proctypea.ProcessTypeOgenHandler,
	processTerm procterma.ProcessTermOgenHandler,
) *Handler {
	return &Handler{
		fallback:                    fallback{},
		OgenHandler:                 program,
		PoolExecutionOgenHandler:    poolExecution,
		PoolTypeOgenHandler:         poolType,
		PoolTermOgenHandler:         poolTerm,
		ProcessExecutionOgenHandler: processExecution,
		ProcessTypeOgenHandler:      processType,
		ProcessTermOgenHandler:      processTerm,
	}
}

// NewFromInjector resolves the bounded-context adapters from the application
// container and composes them into the single Ogen handler.
func NewFromInjector(i do.Injector) (*Handler, error) {
	program, err := do.Invoke[proga.OgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolExecution, err := do.Invoke[poolexeca.PoolExecutionOgenHandler](i)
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
	processExecution, err := do.Invoke[procexeca.ProcessExecutionOgenHandler](i)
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
	return New(program, poolExecution, poolType, poolTerm, processExecution, processType, processTerm), nil
}
