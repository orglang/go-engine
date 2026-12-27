package handler

import (
	"context"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

// ListPoolExecutions forwards to the Pool execution adapter.
func (h *Handler) ListPoolExecutions(ctx context.Context, params ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecEvalPtr, error) {
	return h.poolExec.ListPoolExecutions(ctx, params)
}

// GetPoolDefinition forwards to the Pool term adapter.
func (h *Handler) GetPoolDefinition(ctx context.Context, params ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolDescTermExprSpec, error) {
	return h.poolTerm.GetPoolDefinition(ctx, params)
}

// ExtendPoolDefinition forwards to the Pool term adapter.
func (h *Handler) ExtendPoolDefinition(ctx context.Context, req *ogenapi.PoolDescTermExprSpec, params ogenapi.ExtendPoolDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	return h.poolTerm.ExtendPoolDefinition(ctx, req, params)
}

// ListProcessExecutions forwards to the Process execution adapter.
func (h *Handler) ListProcessExecutions(ctx context.Context, params ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootPtr, error) {
	return h.processExec.ListProcessExecutions(ctx, params)
}

// GetProcessDefinition forwards to the Process term adapter.
func (h *Handler) GetProcessDefinition(ctx context.Context, params ogenapi.GetProcessDefinitionParams) (*ogenapi.ProcDescTermExprSpec, error) {
	return h.processTerm.GetProcessDefinition(ctx, params)
}

// ExtendProcessDefinition forwards to the Process term adapter.
func (h *Handler) ExtendProcessDefinition(ctx context.Context, req *ogenapi.ProcDescTermExprSpec, params ogenapi.ExtendProcessDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	return h.processTerm.ExtendProcessDefinition(ctx, req, params)
}
