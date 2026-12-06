package adapter

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

type poolTermHandler interface {
	CreatePoolTermDeclaration(context.Context, *ogenapi.PoolCreateTermDeclarationRequest, ogenapi.CreatePoolTermDeclarationParams) (*ogenapi.PoolCreateTermDeclarationResponse, error)
	CreatePoolTermDefinition(context.Context, *ogenapi.PoolCreateTermDefinitionRequest, ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.PoolCreateTermDefinitionResponse, error)
	GetPoolDefinition(context.Context, ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolTermDefinitionSpec, error)
}

var _ poolTermHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api descterm.API
	log *slog.Logger
}

func newControllerOgen(api descterm.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolTermDeclaration(ctx context.Context, req *ogenapi.PoolCreateTermDeclarationRequest, params ogenapi.CreatePoolTermDeclarationParams) (*ogenapi.PoolCreateTermDeclarationResponse, error) {
	if err := validateOgenRevision(params.Rn); err != nil { return nil, err }
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil { return nil, err }
	if err := req.Validate(); err != nil { return nil, err }

	name, err := symbol.ConvertFromString(string(req.TermName))
	if err != nil { return nil, err }
	liability, err := termVarFromOgen(req.LiabVar)
	if err != nil { return nil, err }
	assets := make([]termvar.VarSpec, len(req.AssetVars))
	for i, asset := range req.AssetVars {
		assets[i], err = termVarFromOgen(asset)
		if err != nil { return nil, fmt.Errorf("asset_vars[%d]: %w", i, err) }
	}

	ref := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}
	termRef, err := h.api.CreateDec(ctx, ref, termsig.SigSpec{TermName: name, LiabVar: liability, AssetVars: assets})
	if err != nil { return nil, err }
	return &ogenapi.PoolCreateTermDeclarationResponse{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(termRef.TermID)),
		DescRef: ogenapi.AnyDescRootRef{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(termRef.DescID)),
			DescRn: ogenapi.AnySeqnum(seqnum.ConvertToInt(termRef.DescRN)),
		},
	}, nil
}

func (h *controllerOgen) CreatePoolTermDefinition(ctx context.Context, req *ogenapi.PoolCreateTermDefinitionRequest, params ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.PoolCreateTermDefinitionResponse, error) {
	if err := validateOgenRevision(params.Rn); err != nil { return nil, err }
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil { return nil, err }
	if err := req.Validate(); err != nil { return nil, err }

	name, err := symbol.ConvertFromString(string(req.TermName))
	if err != nil { return nil, err }
	spec, err := DefinitionSpecFromOgen(*req.Spec)
	if err != nil { return nil, err }
	termRef, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, name, spec)
	if err != nil { return nil, err }
	return &ogenapi.PoolCreateTermDefinitionResponse{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(termRef.TermID)),
		DescRef: ogenapi.AnyDescRootRef{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(termRef.DescID)),
			DescRn: ogenapi.AnySeqnum(seqnum.ConvertToInt(termRef.DescRN)),
		},
	}, nil
}

func (h *controllerOgen) GetPoolDefinition(ctx context.Context, params ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolTermDefinitionSpec, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil { return nil, err }
	spec, err := h.api.RetrieveDefSpecByID(ctx, termID)
	if err != nil { return nil, err }
	dto, err := DefinitionToOgen(spec)
	if err != nil { return nil, err }
	return &dto, nil
}

func validateOgenRevision(rn int64) error {
	if rn < 1 { return fmt.Errorf("rn must be greater than or equal to 1") }
	return nil
}

func termVarFromOgen(dto ogenapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	channel, err := symbol.ConvertFromString(string(dto.CommPh))
	if err != nil { return termvar.VarSpec{}, err }
	typeQN, err := uniqsym.ConvertFromString(string(dto.TypeQn))
	if err != nil { return termvar.VarSpec{}, err }
	return termvar.VarSpec{ChnlPH: channel, TypeQN: typeQN}, nil
}
