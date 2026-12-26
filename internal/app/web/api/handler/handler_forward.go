package handler

import (
	"context"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func (h *Handler) ListPoolExecutions(ctx context.Context, params ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecEvalPtr, error) {
	return h.poolExec.ListPoolExecutions(ctx, params)
}

func (h *Handler) GetPoolDefinition(ctx context.Context, params ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolDescTermExprSpec, error) {
	return h.poolTerm.GetPoolDefinition(ctx, params)
}

func (h *Handler) ExtendPoolDefinition(ctx context.Context, req *ogenapi.PoolDescTermExprSpec, params ogenapi.ExtendPoolDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	return h.poolTerm.ExtendPoolDefinition(ctx, req, params)
}

func (h *Handler) ListProcessExecutions(ctx context.Context, params ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootPtr, error) {
	return h.processExec.ListProcessExecutions(ctx, params)
}

func (h *Handler) ExtendProcessDefinition(ctx context.Context, req *ogenapi.ProcDescTermExprSpec, params ogenapi.ExtendProcessDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	return h.processTerm.ExtendProcessDefinition(ctx, req, params)
}
