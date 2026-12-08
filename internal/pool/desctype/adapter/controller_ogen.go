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
	"orglang/go-engine/internal/adt/uniqsym"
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
	if req == nil {
		return nil, errors.New("pool description request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns, err := uniqsym.ConvertFromString(string(req.DescNs))
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDesc(ctx, ns)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateDescriptionResponse{DescRef: descRefToOgen(ref)}, nil
}

func (h *controllerOgen) CreatePoolTypeDeclaration(ctx context.Context, req *ogenapi.PoolCreateTypeDeclarationRequest, params ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.PoolCreateTypeDeclarationResponse, error) {
	if req == nil {
		return nil, errors.New("pool type declaration request is required")
	}
	if err := validatePoolTypeRevision(params.Rn); err != nil {
		return nil, err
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
	ref, err := h.api.CreateDec(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTypeDeclarationResponse{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescRef: descRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) CreatePoolTypeDefinition(ctx context.Context, req *ogenapi.PoolCreateTypeDefinitionRequest, params ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.PoolCreateTypeDefinitionResponse, error) {
	if req == nil {
		return nil, errors.New("pool type definition request is required")
	}
	if err := validatePoolTypeRevision(params.Rn); err != nil {
		return nil, err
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
	ref, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTypeDefinitionResponse{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescRef: descRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) ModifyPoolTypeDefinition(ctx context.Context, req *ogenapi.PoolTypeModifyTypeDefinitionRequest, params ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error) {
	if req == nil {
		return nil, errors.New("pool type definition modification request is required")
	}
	if err := validatePoolTypeRevision(params.Rn); err != nil {
		return nil, err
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
	snap, err := h.api.ModifyDef(ctx, descroot.RootRef{DescID: current.DescID, DescRN: seqnum.ADT(params.Rn)}, id, expr)
	if err != nil {
		return nil, err
	}
	return poolTypeDefSnapToOgen(snap)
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
	return &ogenapi.PoolTypeDecSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescRef: descRefToOgen(snap.RootRef),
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
		DescRef: descRefToOgen(snap.RootRef),
		Expr:    expr,
	}, nil
}

func validatePoolTypeRevision(rn ogenapi.AnySeqnum) error {
	if rn < 1 {
		return errors.New("revision must be positive")
	}
	return nil
}
