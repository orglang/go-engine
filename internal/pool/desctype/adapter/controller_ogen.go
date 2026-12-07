package adapter

import (
	"context"
	"encoding/json"
	"log/slog"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type poolTypeHandler interface {
	CreatePoolDescription(context.Context, *ogenapi.PoolCreateDescriptionRequest) (*ogenapi.PoolCreateDescriptionResponse, error)
	CreatePoolTypeDeclaration(context.Context, *ogenapi.PoolCreateTypeDeclarationRequest, ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.PoolCreateTypeDeclarationResponse, error)
	CreatePoolTypeDefinition(context.Context, *ogenapi.PoolCreateTypeDefinitionRequest, ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.PoolCreateTypeDefinitionResponse, error)
	GetPoolTypeDeclaration(context.Context, ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDecSnap, error)
	GetPoolTypeDefinition(context.Context, ogenapi.GetPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error)
	ModifyPoolTypeDefinition(context.Context, *ogenapi.PoolTypeModifyTypeDefinitionRequest, ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error)
}

var _ poolTypeHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api desctype.API
	log *slog.Logger
}

func newControllerOgen(api desctype.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolDescription(ctx context.Context, req *ogenapi.PoolCreateDescriptionRequest) (*ogenapi.PoolCreateDescriptionResponse, error) {
	dto, err := decodeOgenRequest[webapi.PoolCreateDescriptionRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	ns, err := uniqsym.ConvertFromString(dto.DescNs)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDesc(ctx, ns)
	if err != nil {
		return nil, err
	}
	return encodeOgenResponse[ogenapi.PoolCreateDescriptionResponse](webapi.PoolCreateDescriptionResponse{
		DescRef: descRefToGenerated(ref),
	})
}

func (h *controllerOgen) CreatePoolTypeDeclaration(ctx context.Context, req *ogenapi.PoolCreateTypeDeclarationRequest, params ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.PoolCreateTypeDeclarationResponse, error) {
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	legacyParams := webapi.CreatePoolTypeDeclarationParams{Rn: int64(params.Rn)}
	if err := legacyParams.Validate(); err != nil {
		return nil, err
	}
	dto, err := decodeOgenRequest[webapi.PoolCreateTypeDeclarationRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Spec.Validate(); err != nil {
		return nil, err
	}
	sig, err := poolSigSpecFromGenerated(dto.Spec)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return encodeOgenResponse[ogenapi.PoolCreateTypeDeclarationResponse](webapi.PoolCreateTypeDeclarationResponse{
		TypeId:  identity.ConvertToString(ref.TypeID),
		DescRef: descRefToGenerated(ref.RootRef),
	})
}

func (h *controllerOgen) CreatePoolTypeDefinition(ctx context.Context, req *ogenapi.PoolCreateTypeDefinitionRequest, params ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.PoolCreateTypeDefinitionResponse, error) {
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	legacyParams := webapi.CreatePoolTypeDefinitionParams{Rn: int64(params.Rn)}
	if err := legacyParams.Validate(); err != nil {
		return nil, err
	}
	dto, err := decodeOgenRequest[webapi.PoolCreateTypeDefinitionRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Spec.Validate(); err != nil {
		return nil, err
	}
	name, err := symbol.ConvertFromString(dto.Spec.TypeName)
	if err != nil {
		return nil, err
	}
	expr, err := poolTypeExprFromGenerated(dto.Spec.Expr)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, name, expr)
	if err != nil {
		return nil, err
	}
	return encodeOgenResponse[ogenapi.PoolCreateTypeDefinitionResponse](webapi.PoolCreateTypeDefinitionResponse{
		TypeId:  identity.ConvertToString(ref.TypeID),
		DescRef: descRefToGenerated(ref.RootRef),
	})
}

func (h *controllerOgen) ModifyPoolTypeDefinition(ctx context.Context, req *ogenapi.PoolTypeModifyTypeDefinitionRequest, params ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	legacyParams := webapi.ModifyPoolTypeDefinitionParams{Rn: int64(params.Rn)}
	if err := legacyParams.Validate(); err != nil {
		return nil, err
	}
	dto, err := decodeOgenRequest[webapi.PoolTypeModifyTypeDefinitionRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	expr, err := poolTypeExprFromGenerated(dto.Expr)
	if err != nil {
		return nil, err
	}
	current, err := h.api.RetrieveDefByID(ctx, id)
	if err != nil {
		return nil, err
	}
	snap, err := h.api.ModifyDef(ctx, descroot.RootRef{DescID: current.DescID, DescRN: seqnum.ADT(params.Rn)}, id, expr)
	if err != nil {
		return nil, err
	}
	return encodeOgenResponse[ogenapi.PoolTypeDefSnap](webapi.PoolTypeDefSnap{
		TypeId:  identity.ConvertToString(snap.TypeID),
		DescRef: descRefToGenerated(snap.RootRef),
		Expr:    poolTypeExprToGenerated(snap.TypeExpr),
	})
}

func (h *controllerOgen) GetPoolTypeDeclaration(ctx context.Context, params ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDecSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDecSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return encodeOgenResponse[ogenapi.PoolTypeDecSnap](webapi.PoolTypeDecSnap{
		TypeId:  identity.ConvertToString(snap.TypeID),
		DescRef: descRefToGenerated(snap.RootRef),
		SigCk:   contkey.ConvertToInt(snap.SigCK),
		Spec:    poolSigSpecToGenerated(snap.Sig),
	})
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
	return encodeOgenResponse[ogenapi.PoolTypeDefSnap](webapi.PoolTypeDefSnap{
		TypeId:  identity.ConvertToString(snap.TypeID),
		DescRef: descRefToGenerated(snap.RootRef),
		Expr:    poolTypeExprToGenerated(snap.TypeExpr),
	})
}

func decodeOgenRequest[T any](req any) (T, error) {
	var dto T
	data, err := json.Marshal(req)
	if err != nil {
		return dto, err
	}
	err = json.Unmarshal(data, &dto)
	return dto, err
}

func encodeOgenResponse[T any](dto any) (*T, error) {
	data, err := json.Marshal(dto)
	if err != nil {
		return nil, err
	}
	var response T
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}
	return &response, nil
}
