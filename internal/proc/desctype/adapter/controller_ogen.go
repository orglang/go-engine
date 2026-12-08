package adapter

import (
	"context"
	"errors"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type processTypeHandler interface {
	CreateProcDescription(context.Context, *ogenapi.ProcCreateDescriptionRequest) (*ogenapi.ProcCreateDescriptionResponse, error)
	CreateProcessTypeDeclaration(context.Context, *ogenapi.ProcCreateTypeDeclarationRequest, ogenapi.CreateProcessTypeDeclarationParams) (*ogenapi.ProcCreateTypeDeclarationResponse, error)
	CreateProcessTypeDefinition(context.Context, *ogenapi.ProcCreateTypeDefinitionRequest, ogenapi.CreateProcessTypeDefinitionParams) (*ogenapi.ProcCreateTypeDefinitionResponse, error)
	GetProcessTypeDeclaration(context.Context, ogenapi.GetProcessTypeDeclarationParams) (*ogenapi.ProcTypeDecSnap, error)
	GetProcessTypeDefinition(context.Context, ogenapi.GetProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error)
	ModifyProcessTypeDefinition(context.Context, *ogenapi.ProcTypeModifyTypeDefinitionRequest, ogenapi.ModifyProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error)
}

var _ processTypeHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api desctype.API
	log *slog.Logger
}

func newControllerOgen(api desctype.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreateProcDescription(ctx context.Context, req *ogenapi.ProcCreateDescriptionRequest) (*ogenapi.ProcCreateDescriptionResponse, error) {
	if req == nil {
		return nil, errors.New("process description request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns, err := uniqsym.ConvertFromString(string(req.DescNs))
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDescription(ctx, ns)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateDescriptionResponse{DescRef: procDescRefToOgen(ref)}, nil
}

func (h *controllerOgen) CreateProcessTypeDeclaration(ctx context.Context, req *ogenapi.ProcCreateTypeDeclarationRequest, params ogenapi.CreateProcessTypeDeclarationParams) (*ogenapi.ProcCreateTypeDeclarationResponse, error) {
	if req == nil {
		return nil, errors.New("process type declaration request is required")
	}
	if err := validateProcessTypeRevision(params.Rn); err != nil {
		return nil, err
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sig, err := OgenProcTypeSigToCore(req.Spec)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTypeDeclarationResponse{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescRef: procDescRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) CreateProcessTypeDefinition(ctx context.Context, req *ogenapi.ProcCreateTypeDefinitionRequest, params ogenapi.CreateProcessTypeDefinitionParams) (*ogenapi.ProcCreateTypeDefinitionResponse, error) {
	if req == nil {
		return nil, errors.New("process type definition request is required")
	}
	if err := validateProcessTypeRevision(params.Rn); err != nil {
		return nil, err
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.Spec == nil {
		return nil, errors.New("type definition spec is required")
	}
	name, err := symbol.ConvertFromString(string(req.Spec.TypeName))
	if err != nil {
		return nil, err
	}
	expr, err := procTypeExprFromOgen(req.Spec.TypeExpr)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, name, expr)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTypeDefinitionResponse{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TypeID)),
		DescRef: procDescRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) GetProcessTypeDeclaration(ctx context.Context, params ogenapi.GetProcessTypeDeclarationParams) (*ogenapi.ProcTypeDecSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDecSnapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcTypeDecSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescRef: procDescRefToOgen(snap.RootRef),
		SigCk:   ogenapi.AnyContkey(snap.SigCK),
		Spec:    procTypeSigToOgen(snap.Sig),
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
		DescRef: procDescRefToOgen(snap.RootRef),
		Spec: &ogenapi.ProcTypeDefSpec{
			TypeName: ogenapi.AnySymbol(symbol.ConvertToString(snap.TypeQN.Sym())),
			TypeExpr: expr,
		},
	}, nil
}

func (h *controllerOgen) ModifyProcessTypeDefinition(ctx context.Context, req *ogenapi.ProcTypeModifyTypeDefinitionRequest, params ogenapi.ModifyProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error) {
	if req == nil {
		return nil, errors.New("process type definition modification request is required")
	}
	if err := validateProcessTypeRevision(params.Rn); err != nil {
		return nil, err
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
	snap, err := h.api.ModifyDef(ctx, descroot.RootRef{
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
	return &ogenapi.ProcTypeDefSnap{
		TypeID:  ogenapi.AnyIdentity(identity.ConvertToString(snap.TypeID)),
		DescRef: procDescRefToOgen(snap.RootRef),
		Spec: &ogenapi.ProcTypeDefSpec{
			TypeName: ogenapi.AnySymbol(symbol.ConvertToString(snap.TypeQN.Sym())),
			TypeExpr: ogenExpr,
		},
	}, nil
}

func validateProcessTypeRevision(rn ogenapi.AnySeqnum) error {
	if rn < 1 {
		return errors.New("revision must be positive")
	}
	return nil
}
