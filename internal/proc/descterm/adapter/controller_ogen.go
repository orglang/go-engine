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

type processTermHandler interface {
	CreateProcessTermDeclaration(context.Context, *ogenapi.ProcCreateTermDeclarationRequest, ogenapi.CreateProcessTermDeclarationParams) (*ogenapi.ProcCreateTermDeclarationResponse, error)
	CreateProcessTermDefinition(context.Context, *ogenapi.ProcCreateTermDefinitionRequest, ogenapi.CreateProcessTermDefinitionParams) (*ogenapi.ProcCreateTermDefinitionResponse, error)
	GetProcessDeclaration(context.Context, ogenapi.GetProcessDeclarationParams) (*ogenapi.ProcDecSnap, error)
	GetProcessAssociatedDeclaration(context.Context, ogenapi.GetProcessAssociatedDeclarationParams) (*ogenapi.ProcDecSnap, error)
	GetProcessDefinition(context.Context, ogenapi.GetProcessDefinitionParams) (*ogenapi.ProcTermDefinitionSpec, error)
}

var _ processTermHandler = (*controllerOgen)(nil)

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
	if err := validateProcessTermRevision(params.Rn); err != nil {
		return nil, err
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
	ref, err := h.api.CreateDec(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTermDeclarationResponse{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TermID)),
		DescRef: processDescRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) CreateProcessTermDefinition(ctx context.Context, req *ogenapi.ProcCreateTermDefinitionRequest, params ogenapi.CreateProcessTermDefinitionParams) (*ogenapi.ProcCreateTermDefinitionResponse, error) {
	if req == nil {
		return nil, errors.New("process term definition request is required")
	}
	if err := validateProcessTermRevision(params.Rn); err != nil {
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
	ref, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, name, spec)
	if err != nil {
		return nil, err
	}
	return &ogenapi.ProcCreateTermDefinitionResponse{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(ref.TermID)),
		DescRef: processDescRefToOgen(ref.RootRef),
	}, nil
}

func (h *controllerOgen) GetProcessDeclaration(ctx context.Context, params ogenapi.GetProcessDeclarationParams) (*ogenapi.ProcDecSnap, error) {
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

func (h *controllerOgen) GetProcessAssociatedDeclaration(ctx context.Context, params ogenapi.GetProcessAssociatedDeclarationParams) (*ogenapi.ProcDecSnap, error) {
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

func validateProcessTermRevision(rn ogenapi.AnySeqnum) error {
	if rn < 1 {
		return errors.New("revision must be positive")
	}
	return nil
}
