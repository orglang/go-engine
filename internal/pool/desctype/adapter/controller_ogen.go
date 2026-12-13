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
	CreatePoolTypeDeclaration(context.Context, *ogenapi.CreatePoolTypeDeclReq, ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.CreatePoolTypeDeclResp, error)
	CreatePoolTypeDefinition(context.Context, *ogenapi.CreatePoolTypeDefReq, ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.CreatePoolTypeDefResp, error)
	GetPoolTypeDeclaration(context.Context, ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDeclSnap, error)
	GetPoolTypeDefinition(context.Context, ogenapi.GetPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error)
	ModifyPoolTypeDefinition(context.Context, *ogenapi.ModifyPoolTypeDefReq, ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.ModifyPoolTypeDefResp, error)
}

var _ PoolTypeOgenHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api desctype.API
	log *slog.Logger
}

func newControllerOgen(api desctype.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolTypeDeclaration(ctx context.Context, req *ogenapi.CreatePoolTypeDeclReq, params ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.CreatePoolTypeDeclResp, error) {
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
	sig, err := OgenTypeSigToCore(req.TypeDecl)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.CreatePoolTypeDeclResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: descPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) CreatePoolTypeDefinition(ctx context.Context, req *ogenapi.CreatePoolTypeDefReq, params ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.CreatePoolTypeDefResp, error) {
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
	name, err := symbol.ConvertFromString(string(req.TypeDef.TypeName))
	if err != nil {
		return nil, err
	}
	expr, err := poolTypeExprFromOgen(&req.TypeDef.TypeExpr)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return nil, err
	}
	return &ogenapi.CreatePoolTypeDefResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: descPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) ModifyPoolTypeDefinition(ctx context.Context, req *ogenapi.ModifyPoolTypeDefReq, params ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.ModifyPoolTypeDefResp, error) {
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
	expr, err := poolTypeExprFromOgen(req.TypeExpr)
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
	return poolTypeDefToModifyResp(snap)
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
		TypeID:   ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr:  descPtrToOgen(snap.RootPtr),
		SigCk:    ogenapi.AnyContkey(contkey.ConvertToInt(snap.SigCK)),
		TypeDecl: poolSigSpecToOgen(snap.Sig),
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

func poolTypeDefToModifyResp(snap desctype.DefSnap) (*ogenapi.ModifyPoolTypeDefResp, error) {
	expr, err := poolTypeExprToOgen(snap.TypeExpr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ModifyPoolTypeDefResp{
		TypeID:   ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr:  descPtrToOgen(snap.RootPtr),
		TypeExpr: expr,
	}, nil
}

func poolTypeDefSnapToOgen(snap desctype.DefSnap) (*ogenapi.PoolTypeDefSnap, error) {
	expr, err := poolTypeExprToOgen(snap.TypeExpr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolTypeDefSnap{
		TypeID:   ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr:  descPtrToOgen(snap.RootPtr),
		TypeExpr: *expr,
	}, nil
}
