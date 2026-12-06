// Package spike contains an isolated Ogen adapter prototype. It is deliberately
// kept in a nested module so the experiment does not add Ogen to the application
// dependency graph.
package spike

import (
	"context"

	ogen "orglang/go-engine/internal/pool/descterm/adapter/ogen_spike/gen"
)

// PoolDescriptionHandler owns the three operations currently registered by
// the Pool Description Term adapter.
type PoolDescriptionHandler interface {
	CreatePoolTermDeclaration(context.Context, *ogen.PoolCreateTermDeclarationRequest, ogen.CreatePoolTermDeclarationParams) (*ogen.PoolCreateTermDeclarationResponse, error)
	CreatePoolTermDefinition(context.Context, *ogen.PoolCreateTermDefinitionRequest, ogen.CreatePoolTermDefinitionParams) (*ogen.PoolCreateTermDefinitionResponse, error)
	GetPoolDefinition(context.Context, ogen.GetPoolDefinitionParams) (*ogen.PoolTermDefinitionSpec, error)
}

// Handler composes one adapter slice over a fallback implementation of the
// complete API. The fallback can itself be another composed handler, allowing
// adapters to be migrated incrementally without separate HTTP routers.
type Handler struct {
	ogen.Handler
	pool PoolDescriptionHandler
}

var _ ogen.Handler = Handler{}

// NewHandler overlays the Pool Description Term operations on fallback.
func NewHandler(fallback ogen.Handler, pool PoolDescriptionHandler) Handler {
	return Handler{Handler: fallback, pool: pool}
}

func (h Handler) CreatePoolTermDeclaration(ctx context.Context, req *ogen.PoolCreateTermDeclarationRequest, params ogen.CreatePoolTermDeclarationParams) (*ogen.PoolCreateTermDeclarationResponse, error) {
	return h.pool.CreatePoolTermDeclaration(ctx, req, params)
}

func (h Handler) CreatePoolTermDefinition(ctx context.Context, req *ogen.PoolCreateTermDefinitionRequest, params ogen.CreatePoolTermDefinitionParams) (*ogen.PoolCreateTermDefinitionResponse, error) {
	return h.pool.CreatePoolTermDefinition(ctx, req, params)
}

func (h Handler) GetPoolDefinition(ctx context.Context, params ogen.GetPoolDefinitionParams) (*ogen.PoolTermDefinitionSpec, error) {
	return h.pool.GetPoolDefinition(ctx, params)
}

 // NewServer mounts the composed handler on Ogen's single generated router.
func NewServer(fallback ogen.Handler, pool PoolDescriptionHandler, opts ...ogen.ServerOption) (*ogen.Server, error) {
	return ogen.NewServer(NewHandler(fallback, pool), opts...)
}
