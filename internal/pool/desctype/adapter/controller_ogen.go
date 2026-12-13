package adapter

import (
	"context"
	"errors"
	"log/slog"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type PoolTypeOgenHandler interface {
	CreatePoolTypeDeclaration(context.Context, *ogenapi.PoolCreateTypeDecReq, ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.PoolCreateTypeDecResp, error)
	CreatePoolTypeDefinition(context.Context, *ogenapi.PoolCreateTypeDefReq, ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.PoolCreateTypeDefResp, error)
	GetPoolTypeDeclaration(context.Context, ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDeclSnap, error)
	GetPoolTypeDefinition(context.Context, ogenapi.GetPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error)
	ModifyPoolTypeDefinition(context.Context, *ogenapi.PoolTypeModifyTypeDefReq, ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error)
}

var _ PoolTypeOgenHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api desctype.API
	log *slog.Logger
}

func newControllerOgen(api desctype.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolTypeDeclaration(ctx context.Context, req *ogenapi.PoolCreateTypeDecReq, params ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.PoolCreateTypeDecResp, error) {
	if req == nil {
		return nil, errors.New("pool type declaration request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sig, err := OgenTypeSigToCore(req.Spec)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTypeDecResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: descPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) CreatePoolTypeDefinition(ctx context.Context, req *ogenapi.PoolCreateTypeDefReq, params ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.PoolCreateTypeDefResp, error) {
	if req == nil {
		return nil, errors.New("pool type definition request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	name, err := symbol.ConvertFromString(string(req.Spec.TypeName))
	if err != nil {
		return nil, err
	}
	expr, err := poolTypeExprFromOgen(req.Spec.Expr)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTypeDefResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: descPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) ModifyPoolTypeDefinition(ctx context.Context, req *ogenapi.PoolTypeModifyTypeDefReq, params ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error) {
	if req == nil {
		return nil, errors.New("pool type definition modification request is required")
	}
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	expr, err := poolTypeExprFromOgen(req.Expr)
	if err != nil {
		return nil, err
	}
	current, err := h.api.RetrieveDefByID(ctx, id)
	if err != nil {
		return nil, err
	}
	snap, err := h.api.ModifyDef(ctx, descroot.RootPtr{DescID: current.DescID, DescRN: seqnum.ADT(params.Rn)}, id, expr)
	if err != nil {
		return nil, err
	}
	return poolTypeDefSnapToOgen(snap)
}

func (h *controllerOgen) GetPoolTypeDeclaration(ctx context.Context, params ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDeclSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDecSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolTypeDeclSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr: descPtrToOgen(snap.RootPtr),
		SigCk:   ogenapi.AnyContkey(contkey.ConvertToInt(snap.SigCK)),
		Spec:    poolSigSpecToOgen(snap.Sig),
	}, nil
}

func (h *controllerOgen) GetPoolTypeDefinition(ctx context.Context, params ogenapi.GetPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDefSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return poolTypeDefSnapToOgen(snap)
}

func poolTypeDefSnapToOgen(snap desctype.DefSnap) (*ogenapi.PoolTypeDefSnap, error) {
	expr, err := poolTypeExprToOgen(snap.TypeExpr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolTypeDefSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr: descPtrToOgen(snap.RootPtr),
		Expr:    expr,
	}, nil
}
