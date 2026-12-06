package adapter

import (
	"context"
	"encoding/json"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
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
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	legacyParams := webapi.CreatePoolTermDeclarationParams{Rn: int64(params.Rn)}
	if err := legacyParams.Validate(); err != nil {
		return nil, err
	}
	dto, err := decodePoolTermRequest[webapi.PoolCreateTermDeclarationRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	name, err := symbol.ConvertFromString(dto.TermName)
	if err != nil {
		return nil, err
	}
	liability, err := termVarFromGenerated(dto.LiabVar)
	if err != nil {
		return nil, err
	}
	assets := make([]termvar.VarSpec, len(dto.AssetVars))
	for i, asset := range dto.AssetVars {
		assets[i], err = termVarFromGenerated(asset)
		if err != nil {
			return nil, err
		}
	}
	ref := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}
	termRef, err := h.api.CreateDec(ctx, ref, termsig.SigSpec{TermName: name, LiabVar: liability, AssetVars: assets})
	if err != nil {
		return nil, err
	}
	return encodePoolTermResponse[ogenapi.PoolCreateTermDeclarationResponse](webapi.PoolCreateTermDeclarationResponse{
		TermId: identity.ConvertToString(termRef.TermID),
		DescRef: webapi.AnyDescRootRef{DescId: identity.ConvertToString(termRef.DescID), DescRn: seqnum.ConvertToInt(termRef.DescRN)},
	})
}

func (h *controllerOgen) CreatePoolTermDefinition(ctx context.Context, req *ogenapi.PoolCreateTermDefinitionRequest, params ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.PoolCreateTermDefinitionResponse, error) {
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	legacyParams := webapi.CreatePoolTermDefinitionParams{Rn: int64(params.Rn)}
	if err := legacyParams.Validate(); err != nil {
		return nil, err
	}
	dto, err := decodePoolTermRequest[webapi.PoolCreateTermDefinitionRequest](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	name, err := symbol.ConvertFromString(dto.TermName)
	if err != nil {
		return nil, err
	}
	spec, err := DefinitionSpecFromGenerated(dto.Spec)
	if err != nil {
		return nil, err
	}
	termRef, err := h.api.CreateDef(ctx, descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, name, spec)
	if err != nil {
		return nil, err
	}
	return encodePoolTermResponse[ogenapi.PoolCreateTermDefinitionResponse](webapi.PoolCreateTermDefinitionResponse{
		TermId: identity.ConvertToString(termRef.TermID),
		DescRef: webapi.AnyDescRootRef{DescId: identity.ConvertToString(termRef.DescID), DescRn: seqnum.ConvertToInt(termRef.DescRN)},
	})
}

func (h *controllerOgen) GetPoolDefinition(ctx context.Context, params ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolTermDefinitionSpec, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	spec, err := h.api.RetrieveDefSpecByID(ctx, termID)
	if err != nil {
		return nil, err
	}
	dto, err := DefinitionToGenerated(spec)
	if err != nil {
		return nil, err
	}
	return encodePoolTermResponse[ogenapi.PoolTermDefinitionSpec](dto)
}

func decodePoolTermRequest[T any](req any) (T, error) {
	var dto T
	data, err := json.Marshal(req)
	if err != nil {
		return dto, err
	}
	err = json.Unmarshal(data, &dto)
	return dto, err
}

func encodePoolTermResponse[T any](dto any) (*T, error) {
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

func termVarFromGenerated(dto webapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	channel, err := symbol.ConvertFromString(dto.CommPh)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	typeQN, err := uniqsym.ConvertFromString(dto.TypeQn)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	return termvar.VarSpec{ChnlPH: channel, TypeQN: typeQN}, nil
}
