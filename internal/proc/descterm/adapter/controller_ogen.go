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
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type ProcessTermOgenHandler interface {
	CreateProcessTermDeclaration(context.Context, *ogenapi.ProcCreateTermDeclarationRequest, ogenapi.CreateProcessTermDeclarationParams) (*ogenapi.ProcCreateTermDeclarationResponse, error)
	CreateProcessTermDefinition(context.Context, *ogenapi.ProcCreateTermDefinitionRequest, ogenapi.CreateProcessTermDefinitionParams) (*ogenapi.ProcCreateTermDefinitionResponse, error)
	GetProcessDeclaration(context.Context, ogenapi.GetProcessDeclarationParams) (*ogenapi.ProcTermDecSnap, error)
	GetProcessAssociatedDeclaration(context.Context, ogenapi.GetProcessAssociatedDeclarationParams) (*ogenapi.ProcTermDecSnap, error)
	GetProcessDefinition(context.Context, ogenapi.GetProcessDefinitionParams) (*ogenapi.ProcTermDefinitionSpec, error)
	ExtendProcessDefinition(context.Context, *ogenapi.ProcTermDefinitionSpec, ogenapi.ExtendProcessDefinitionParams) (*ogenapi.AnyDescRootPtr, error)
}

var _ ProcessTermOgenHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api descterm.API
	log *slog.Logger
}

func newControllerOgen(api descterm.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreateProcessTermDeclaration(ctx context.Context, req *ogenapi.ProcCreateTermDeclarationRequest, params ogenapi.CreateProcessTermDeclarationParams) (*ogenapi.ProcCreateTermDeclarationResponse, error) {
	if req == nil {
		return nil, errors.New("process term declaration request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	sig, err := OgenProcTermSigToCore(*req)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDec(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTermDeclarationResponse{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TermID)),
		DescPtr: processDescPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) CreateProcessTermDefinition(ctx context.Context, req *ogenapi.ProcCreateTermDefinitionRequest, params ogenapi.CreateProcessTermDefinitionParams) (*ogenapi.ProcCreateTermDefinitionResponse, error) {
	if req == nil {
		return nil, errors.New("process term definition request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.Spec == nil {
		return nil, errors.New("term definition spec is required")
	}

	name, err := symbol.ConvertFromString(string(req.TermName))
	if err != nil {
		return nil, err
	}
	spec, err := DefinitionSpecFromOgen(*req.Spec)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.CreateDef(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, descterm.DefSpec{TermName: name, TermExpr: spec})
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTermDefinitionResponse{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TermID)),
		DescPtr: processDescPtrToOgen(ref.RootPtr),
	}, nil
}

func (h *controllerOgen) GetProcessDeclaration(ctx context.Context, params ogenapi.GetProcessDeclarationParams) (*ogenapi.ProcTermDecSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	rec, err := h.api.RetrieveDecByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return processDecRecToOgen(rec), nil
}

func (h *controllerOgen) GetProcessAssociatedDeclaration(ctx context.Context, params ogenapi.GetProcessAssociatedDeclarationParams) (*ogenapi.ProcTermDecSnap, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	rec, err := h.api.RetrieveDecByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return processDecRecToOgen(rec), nil
}

func (h *controllerOgen) GetProcessDefinition(ctx context.Context, params ogenapi.GetProcessDefinitionParams) (*ogenapi.ProcTermDefinitionSpec, error) {
	id, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	spec, err := h.api.RetrieveDefSpecByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dto, err := DefinitionToOgen(spec)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

// ExtendProcessDefinition replaces a term Definition using the caller's expected Description revision.
func (h *controllerOgen) ExtendProcessDefinition(ctx context.Context, req *ogenapi.ProcTermDefinitionSpec, params ogenapi.ExtendProcessDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	if req == nil {
		return nil, errors.New("process term definition extension is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	defRec, err := h.api.RetrieveDefByID(ctx, termID)
	if err != nil {
		return nil, err
	}
	expr, err := DefinitionSpecFromOgen(*req)
	if err != nil {
		return nil, err
	}
	ptr, err := h.api.CreateDef(ctx, descroot.RootPtr{
		DescID: defRec.DescID,
		DescRN: seqnum.ADT(params.Rn),
	}, descterm.DefSpec{TermName: defRec.TermQN.Sym(), TermExpr: expr})
	if err != nil {
		return nil, err
	}
	result := processDescPtrToOgen(ptr.RootPtr)
	return &result, nil
}
