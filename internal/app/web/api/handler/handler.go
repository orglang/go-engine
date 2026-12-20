package handler

import (
	"context"
	"errors"
	identity agcyroot "orglang/go-engine/internal/adt/agcyroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"

	"github.com/samber/do/v2"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	pooldescroot "orglang/go-engine/internal/pool/descroot/core"
	poolterma "orglang/go-engine/internal/pool/descterm/adapter"
	pooltypea "orglang/go-engine/internal/pool/desctype/adapter"
	poolexeca "orglang/go-engine/internal/pool/execeval/adapter"
	procdescroot "orglang/go-engine/internal/proc/descroot/core"
	procterma "orglang/go-engine/internal/proc/descterm/adapter"
	proctypea "orglang/go-engine/internal/proc/desctype/adapter"
	procexeca "orglang/go-engine/internal/proc/execeval/adapter"
	proga "orglang/go-engine/internal/prog/adapter"
)

// DescriptionServices groups the aggregate APIs used by the PATCH endpoints.
type DescriptionServices struct {
	Pool    pooldescroot.API
	Process procdescroot.API
	Agency  agcyroot.API
}

// Handler composes the Ogen adapters for all bounded contexts into the single
// generated API handler expected by ogen.Server.
type Handler struct {
	proga.OgenHandler
	poolexeca.PoolExecOgenHandler
	pooltypea.PoolTypeOgenHandler
	poolterma.PoolTermOgenHandler
	procexeca.ProcessExecOgenHandler
	proctypea.ProcessTypeOgenHandler
	procterma.ProcessTermOgenHandler

	poolDescription pooldescroot.API
	procDescription procdescroot.API
	agency agcyroot.API
}

var _ ogenapi.Handler = (*Handler)(nil)

// New combines the independently wired bounded-context handlers.
func New(
	program proga.OgenHandler,
	poolExec poolexeca.PoolExecOgenHandler,
	poolType pooltypea.PoolTypeOgenHandler,
	poolTerm poolterma.PoolTermOgenHandler,
	processExec procexeca.ProcessExecOgenHandler,
	processType proctypea.ProcessTypeOgenHandler,
	processTerm procterma.ProcessTermOgenHandler,
	descriptions DescriptionServices,
) *Handler {
	return &Handler{
		OgenHandler:            program,
		PoolExecOgenHandler:    poolExec,
		PoolTypeOgenHandler:    poolType,
		PoolTermOgenHandler:    poolTerm,
		ProcessExecOgenHandler: processExec,
		ProcessTypeOgenHandler: processType,
		ProcessTermOgenHandler: processTerm,
		poolDescription:        descriptions.Pool,
		procDescription:        descriptions.Process,
		agency:                 descriptions.Agency,
	}
}

// NewFromInjector resolves the bounded-context services from the application
// container and composes them into the single Ogen handler.
func NewFromInjector(i do.Injector) (*Handler, error) {
	program, err := do.Invoke[proga.OgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolExec, err := do.Invoke[poolexeca.PoolExecOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolType, err := do.Invoke[pooltypea.PoolTypeOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolTerm, err := do.Invoke[poolterma.PoolTermOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processExec, err := do.Invoke[procexeca.ProcessExecOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processType, err := do.Invoke[proctypea.ProcessTypeOgenHandler](i)
	if err != nil {
		return nil, err
	}
	processTerm, err := do.Invoke[procterma.ProcessTermOgenHandler](i)
	if err != nil {
		return nil, err
	}
	poolDescription, err := do.Invoke[pooldescroot.API](i)
	if err != nil {
		return nil, err
	}
	procDescription, err := do.Invoke[procdescroot.API](i)
	if err != nil {
		return nil, err
	}
	agency, err := do.Invoke[agcyroot.API](i)
	if err != nil {
		return nil, err
	}
	return New(program, poolExec, poolType, poolTerm, processExec, processType, processTerm, DescriptionServices{
		Pool: poolDescription, Process: procDescription, Agency: agency,
	}), nil
}

// EditPoolDescription applies the requested changes to a Pool Description aggregate.
func (h *Handler) EditPoolDescription(ctx context.Context, req *ogenapi.EditPoolDescReq, params ogenapi.EditPoolDescriptionParams) (*ogenapi.EditPoolDescResp, error) {
	return h.editPoolDescriptionAggregate(ctx, req, params)
}

func (h *Handler) editPoolDescriptionAggregate(ctx context.Context, req *ogenapi.EditPoolDescReq, params ogenapi.EditPoolDescriptionParams) (*ogenapi.EditPoolDescResp, error) {
	if req == nil {
		return nil, errors.New("pool description edit request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ref, spec, err := poolDescSpecFromOgen(req, params)
	if err != nil {
		return nil, err
	}
	ptr, err := h.poolDescription.EditDesc(ctx, ref, spec)
	if err != nil {
		return nil, err
	}
	return &ogenapi.EditPoolDescResp{DescPtr: ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(ptr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ptr.DescRN)),
	}}, nil
}

// EditProcDescription applies the requested changes to a Process Description aggregate.
func (h *Handler) EditProcDescription(ctx context.Context, req *ogenapi.EditProcDescReq, params ogenapi.EditProcDescriptionParams) (*ogenapi.EditProcDescResp, error) {
	return h.editProcDescriptionAggregate(ctx, req, params)
}

func (h *Handler) editProcDescriptionAggregate(ctx context.Context, req *ogenapi.EditProcDescReq, params ogenapi.EditProcDescriptionParams) (*ogenapi.EditProcDescResp, error) {
	if req == nil {
		return nil, errors.New("process description edit request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ref, spec, err := procDescSpecFromOgen(req, params)
	if err != nil {
		return nil, err
	}
	ptr, err := h.procDescription.EditDesc(ctx, ref, spec)
	if err != nil {
		return nil, err
	}
	return &ogenapi.EditProcDescResp{DescPtr: ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(ptr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ptr.DescRN)),
	}}, nil
}


// EditAgency creates or edits an Agency using its symbolic name and expected revision.
func (h *Handler) EditAgency(ctx context.Context, req *ogenapi.EditAgcyReq, params ogenapi.EditAgencyParams) (*ogenapi.EditAgcyResp, error) {
	if req == nil {
		return nil, errors.New("agency edit request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	name, err := symbol.ConvertFromString(string(params.AgcySn))
	if err != nil {
		return nil, err
	}
	specName, err := symbol.ConvertFromString(string(req.AgcySn))
	if err != nil {
		return nil, err
	}
	ref := agcyroot.RootRef{AgcySN: name}
	if params.Rn.IsSet() {
		ref.AgcyRN = seqnum.ADT(params.Rn.Value)
	}
	ptr, err := h.agency.EditAgcy(ctx, ref, agcyroot.RootSpec{AgcySN: specName})
	if err != nil {
		return nil, err
	}
	return &ogenapi.EditAgcyResp{AgcyPtr: ogenapi.AnyAgcyRootPtr{
		AgcyID: ogenapi.AnyIdentity(identity.ConvertToString(ptr.AgcyID)),
		AgcyRN: ogenapi.AnyRevnum(seqnum.ConvertToInt(ptr.AgcyRN)),
	}}, nil
}

// RetrieveAgency retrieves an Agency using its symbolic name and expected revision.
func (h *Handler) RetrieveAgency(ctx context.Context, params ogenapi.RetrieveAgencyParams) (*ogenapi.RetrieveAgcyResp, error) {
	name, err := symbol.ConvertFromString(string(params.AgcySn))
	if err != nil {
		return nil, err
	}
	ref := agcyroot.RootRef{AgcySN: name}
	if params.Rn.IsSet() {
		ref.AgcyRN = seqnum.ADT(params.Rn.Value)
	}
	rec, err := h.agency.RetrieveAgcy(ctx, ref)
	if err != nil {
		return nil, err
	}
	return &ogenapi.RetrieveAgcyResp{AgcyRec: ogenapi.AnyAgcyRootRec{
		AgcyPtr: ogenapi.AnyAgcyRootPtr{
			AgcyID: ogenapi.AnyIdentity(identity.ConvertToString(rec.AgcyPtr.AgcyID)),
			AgcyRN: ogenapi.AnyRevnum(seqnum.ConvertToInt(rec.AgcyPtr.AgcyRN)),
		},
		AgcySN: ogenapi.AnySymbol(symbol.ConvertToString(rec.AgcySN)),
	}}, nil
}
