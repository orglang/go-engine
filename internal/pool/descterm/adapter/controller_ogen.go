package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

type PoolTermOgenHandler interface {
	GetPoolAssociatedDeclaration(context.Context, ogenapi.GetPoolAssociatedDeclarationParams) (*ogenapi.PoolTermDecSnap, error)
	CreatePoolTermDeclaration(context.Context, *ogenapi.PoolCreateTermDeclarationRequest, ogenapi.CreatePoolTermDeclarationParams) (*ogenapi.PoolCreateTermDeclarationResponse, error)
	CreatePoolTermDefinition(context.Context, *ogenapi.PoolCreateTermDefinitionRequest, ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.PoolCreateTermDefinitionResponse, error)
	GetPoolDefinition(context.Context, ogenapi.GetPoolDefinitionParams) (*ogenapi.PoolTermDefinitionSpec, error)
	ExtendPoolDefinition(context.Context, *ogenapi.PoolTermDefinitionSpec, ogenapi.ExtendPoolDefinitionParams) (*ogenapi.AnyDescRootPtr, error)
}

var _ PoolTermOgenHandler = (*controllerOgen)(nil)

type controllerOgen struct {
	api descterm.API
	log *slog.Logger
}

func newControllerOgen(api descterm.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) GetPoolAssociatedDeclaration(ctx context.Context, params ogenapi.GetPoolAssociatedDeclarationParams) (*ogenapi.PoolTermDecSnap, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	snap, err := h.api.RetrieveDecSnapByID(ctx, termID)
	if err != nil {
		return nil, err
	}
	return poolDecSnapToOgen(snap), nil
}

func (h *controllerOgen) CreatePoolTermDeclaration(ctx context.Context, req *ogenapi.PoolCreateTermDeclarationRequest, params ogenapi.CreatePoolTermDeclarationParams) (*ogenapi.PoolCreateTermDeclarationResponse, error) {
	if req == nil {
		return nil, errors.New("pool term declaration request is required")
	}
	descID, err := identity.ConvertFromString(string(params.DescId))
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	name, err := symbol.ConvertFromString(string(req.TermName))
	if err != nil {
		return nil, err
	}
	liability, err := OgenTermVarToCore(req.LiabVar)
	if err != nil {
		return nil, err
	}
	assets := make([]termvar.VarSpec, len(req.AssetVars))
	for i, asset := range req.AssetVars {
		assets[i], err = OgenTermVarToCore(asset)
		if err != nil {
			return nil, fmt.Errorf("asset_vars[%d]: %w", i, err)
		}
	}

	rootPtr := descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}
	termPtr, err := h.api.CreateDec(ctx, rootPtr, termsig.SigSpec{TermName: name, LiabVar: liability, AssetVars: assets})
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTermDeclarationResponse{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(termPtr.TermID)),
		DescPtr: ogenapi.AnyDescRootPtr{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(termPtr.DescID)),
			DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(termPtr.DescRN)),
		},
	}, nil
}

func (h *controllerOgen) CreatePoolTermDefinition(ctx context.Context, req *ogenapi.PoolCreateTermDefinitionRequest, params ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.PoolCreateTermDefinitionResponse, error) {
	if req == nil {
		return nil, errors.New("pool term definition request is required")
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
	termPtr, err := h.api.CreateDef(ctx, descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, descterm.DefSpec{TermName: name, TermExpr: spec})
	if err != nil {
		return nil, err
	}
	return &ogenapi.PoolCreateTermDefinitionResponse{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(termPtr.TermID)),
		DescPtr: ogenapi.AnyDescRootPtr{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(termPtr.DescID)),
			DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(termPtr.DescRN)),
		},
	}, nil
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
	dto, err := DefinitionToOgen(spec)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

// ExtendPoolDefinition replaces a term Definition using the caller's expected Description revision.
func (h *controllerOgen) ExtendPoolDefinition(ctx context.Context, req *ogenapi.PoolTermDefinitionSpec, params ogenapi.ExtendPoolDefinitionParams) (*ogenapi.AnyDescRootPtr, error) {
	if req == nil {
		return nil, errors.New("pool term definition extension is required")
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
	return &ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(ptr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ptr.DescRN)),
	}, nil
}
