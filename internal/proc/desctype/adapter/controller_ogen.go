package adapter

import (
	"context"
	"errors"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type ProcessTypeOgenHandler interface {
	CreateProcessTypeDeclaration(context.Context, *ogenapi.CreateProcTypeDeclReq, ogenapi.CreateProcessTypeDeclarationParams) (*ogenapi.CreateProcTypeDeclResp, error)
	CreateProcessTypeDefinition(context.Context, *ogenapi.CreateProcTypeDefReq, ogenapi.CreateProcessTypeDefinitionParams) (*ogenapi.CreateProcTypeDefResp, error)
	GetProcessTypeDeclaration(context.Context, ogenapi.GetProcessTypeDeclarationParams) (*ogenapi.ProcTypeDeclSnap, error)
	GetProcessTypeDefinition(context.Context, ogenapi.GetProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error)
	ModifyProcessTypeDefinition(context.Context, *ogenapi.ModifyProcTypeDefReq, ogenapi.ModifyProcessTypeDefinitionParams) (*ogenapi.ModifyProcTypeDefResp, error)
}

var _ ProcessTypeOgenHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api desctype.API
	log *slog.Logger
}

func newControllerOgen(api desctype.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreateProcessTypeDeclaration(ctx context.Context, req *ogenapi.CreateProcTypeDeclReq, params ogenapi.CreateProcessTypeDeclarationParams) (*ogenapi.CreateProcTypeDeclResp, error) {
	if req == nil {
		return nil, errors.New("process type declaration request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sig, err := OgenProcTypeSigToCore(req.TypeDecl)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.CreateProcTypeDeclResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: procDescPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) CreateProcessTypeDefinition(ctx context.Context, req *ogenapi.CreateProcTypeDefReq, params ogenapi.CreateProcessTypeDefinitionParams) (*ogenapi.CreateProcTypeDefResp, error) {
	if req == nil {
		return nil, errors.New("process type definition request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.TypeDef == nil {
		return nil, errors.New("type definition spec is required")
	}
	name, err := symbol.ConvertFromString(string(req.TypeDef.TypeName))
	if err != nil {
		return nil, err
	}
	expr, err := procTypeExprFromOgen(&req.TypeDef.TypeExpr)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return nil, err
	}
	return &ogenapi.CreateProcTypeDefResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescPtr: procDescPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) GetProcessTypeDeclaration(ctx context.Context, params ogenapi.GetProcessTypeDeclarationParams) (*ogenapi.ProcTypeDeclSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDecSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcTypeDeclSnap{
		TypeID:   ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr:  procDescPtrToOgen(snap.RootPtr),
		SigCk:    ogenapi.AnyContkey(snap.SigCK),
		TypeDecl: procTypeSigToOgen(snap.Sig),
	}, nil
}

func (h *controllerOgen) GetProcessTypeDefinition(ctx context.Context, params ogenapi.GetProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDefSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	expr, err := procTypeExprToOgen(snap.TypeExpr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcTypeDefSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr: procDescPtrToOgen(snap.RootPtr),
		TypeDef: ogenapi.ProcTypeDefSpec{
			TypeName: ogenapi.AnySymbol(symbol.ConvertToString(snap.TypeQN.Sym())),
			TypeExpr: *expr,
		},
	}, nil
}

func (h *controllerOgen) ModifyProcessTypeDefinition(ctx context.Context, req *ogenapi.ModifyProcTypeDefReq, params ogenapi.ModifyProcessTypeDefinitionParams) (*ogenapi.ModifyProcTypeDefResp, error) {
	if req == nil {
		return nil, errors.New("process type definition modification request is required")
	}
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	expr, err := procTypeExprFromOgen(req.TypeExpr)
	if err != nil {
		return nil, err
	}
	current, err := h.api.RetrieveDefByID(ctx, id)
	if err != nil {
		return nil, err
	}
	snap, err := h.api.ModifyDef(ctx, descroot.RootPtr{
		DescID: current.DescID,
		DescRN: seqnum.ADT(params.Rn),
	}, id, expr)
	if err != nil {
		return nil, err
	}
	ogenExpr, err := procTypeExprToOgen(snap.TypeExpr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ModifyProcTypeDefResp{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescPtr: procDescPtrToOgen(snap.RootPtr),
		TypeDef: &ogenapi.ProcTypeDefSpec{
			TypeName: ogenapi.AnySymbol(symbol.ConvertToString(snap.TypeQN.Sym())),
			TypeExpr: *ogenExpr,
		},
	}, nil
}
