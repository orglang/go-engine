package handler

import (
	"context"
	"errors"

	"github.com/samber/do/v2"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"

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
}

// Handler composes the Ogen adapters for all bounded contexts into the single
// generated API handler expected by ogen.Server. Unimplemented operations are
// delegated to Ogen's standard 501 handler until their bounded contexts wire in.
type Handler struct {
	ogenapi.UnimplementedHandler
	program       proga.OgenHandler
	poolExec      poolexeca.PoolExecOgenHandler
	poolType      pooltypea.PoolTypeOgenHandler
	poolTerm      poolterma.PoolTermOgenHandler
	processExec   procexeca.ProcessExecOgenHandler
	processType   proctypea.ProcessTypeOgenHandler
	processTerm   procterma.ProcessTermOgenHandler

	poolDescription pooldescroot.API
	procDescription procdescroot.API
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
		program:         program,
		poolExec:        poolExec,
		poolType:        poolType,
		poolTerm:        poolTerm,
		processExec:     processExec,
		processType:     processType,
		processTerm:     processTerm,
		poolDescription: descriptions.Pool,
		procDescription: descriptions.Process,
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

	return New(
		program,
		poolExec,
		poolType,
		poolTerm,
		processExec,
		processType,
		processTerm,
		DescriptionServices{
			Pool:    poolDescription,
			Process: procDescription,
		},
	), nil
}

// CreateAgency delegates to the standard unimplemented response until the
// AgcyRoot service is wired into the HTTP handler.
func (h *Handler) CreateAgency(ctx context.Context, req *ogenapi.AgcyEditReq) (*ogenapi.AgcyEditResp, error) {
	return h.UnimplementedHandler.CreateAgency(ctx, req)
}

// EditAgency delegates to the standard unimplemented response until the
// AgcyRoot service is wired into the HTTP handler.
func (h *Handler) EditAgency(ctx context.Context, req *ogenapi.AgcyEditReq, params ogenapi.EditAgencyParams) (*ogenapi.AgcyEditResp, error) {
	return h.UnimplementedHandler.EditAgency(ctx, req, params)
}

// RetrieveAgency delegates to the standard unimplemented response until the
// AgcyRoot service is wired into the HTTP handler.
func (h *Handler) RetrieveAgency(ctx context.Context, params ogenapi.RetrieveAgencyParams) (*ogenapi.AgcyRetrieveResp, error) {
	return h.UnimplementedHandler.RetrieveAgency(ctx, params)
}

// AuthenticateAgency delegates to the standard unimplemented response until
// the AgcyRoot service is wired into the HTTP handler.
func (h *Handler) AuthenticateAgency(ctx context.Context, req *ogenapi.AgcyAuthReq, params ogenapi.AuthenticateAgencyParams) (*ogenapi.AgcyAuthResp, error) {
	return h.UnimplementedHandler.AuthenticateAgency(ctx, req, params)
}

// CreateDescription forwards to the Program adapter.
func (h *Handler) CreateDescription(ctx context.Context, req ogenapi.CreateDescriptionReq) error {
	return h.program.CreateDescription(ctx, req)
}

// CreatePoolEvaluation forwards to the Pool execution adapter.
func (h *Handler) CreatePoolEvaluation(ctx context.Context, req *ogenapi.AnyEvalSpec) (*ogenapi.AnyExecEvalPtr, error) {
	return h.poolExec.CreatePoolEvaluation(ctx, req)
}

// CreatePoolExecution forwards to the Pool execution adapter.
func (h *Handler) CreatePoolExecution(ctx context.Context, req *ogenapi.PoolExecDriveExecReq) (*ogenapi.PoolExecDriveExecRes, error) {
	return h.poolExec.CreatePoolExecution(ctx, req)
}

// DrivePoolExecution forwards to the Pool execution adapter.
func (h *Handler) DrivePoolExecution(ctx context.Context, req *ogenapi.PoolExecDriveExecReq, params ogenapi.DrivePoolExecutionParams) (*ogenapi.PoolExecDriveExecRes, error) {
	return h.poolExec.DrivePoolExecution(ctx, req, params)
}

// SpawnPoolExecution forwards to the Pool execution adapter.
func (h *Handler) SpawnPoolExecution(ctx context.Context, req *ogenapi.PoolExecOldStepSpec) (*ogenapi.AnyExecEvalPtr, error) {
	return h.poolExec.SpawnPoolExecution(ctx, req)
}

// StepPoolExecution forwards to the Pool execution adapter.
func (h *Handler) StepPoolExecution(ctx context.Context, req *ogenapi.PoolExecOldStepSpec) error {
	return h.poolExec.StepPoolExecution(ctx, req)
}

// CreatePoolTermDeclaration forwards to the Pool term adapter.
func (h *Handler) CreatePoolTermDeclaration(ctx context.Context, req *ogenapi.CreatePoolTermDeclReq, params ogenapi.CreatePoolTermDeclarationParams) (*ogenapi.CreatePoolTermDeclResp, error) {
	return h.poolTerm.CreatePoolTermDeclaration(ctx, req, params)
}

// CreatePoolTermDefinition forwards to the Pool term adapter.
func (h *Handler) CreatePoolTermDefinition(ctx context.Context, req *ogenapi.CreatePoolTermDefReq, params ogenapi.CreatePoolTermDefinitionParams) (*ogenapi.CreatePoolTermDefResp, error) {
	return h.poolTerm.CreatePoolTermDefinition(ctx, req, params)
}

// GetPoolAssociatedDeclaration forwards to the Pool term adapter.
func (h *Handler) GetPoolAssociatedDeclaration(ctx context.Context, params ogenapi.GetPoolAssociatedDeclarationParams) (*ogenapi.PoolTermDeclSnap, error) {
	return h.poolTerm.GetPoolAssociatedDeclaration(ctx, params)
}

// CreatePoolTypeDeclaration forwards to the Pool type adapter.
func (h *Handler) CreatePoolTypeDeclaration(ctx context.Context, req *ogenapi.CreatePoolTypeDeclReq, params ogenapi.CreatePoolTypeDeclarationParams) (*ogenapi.CreatePoolTypeDeclResp, error) {
	return h.poolType.CreatePoolTypeDeclaration(ctx, req, params)
}

// CreatePoolTypeDefinition forwards to the Pool type adapter.
func (h *Handler) CreatePoolTypeDefinition(ctx context.Context, req *ogenapi.CreatePoolTypeDefReq, params ogenapi.CreatePoolTypeDefinitionParams) (*ogenapi.CreatePoolTypeDefResp, error) {
	return h.poolType.CreatePoolTypeDefinition(ctx, req, params)
}

// GetPoolTypeDeclaration forwards to the Pool type adapter.
func (h *Handler) GetPoolTypeDeclaration(ctx context.Context, params ogenapi.GetPoolTypeDeclarationParams) (*ogenapi.PoolTypeDeclSnap, error) {
	return h.poolType.GetPoolTypeDeclaration(ctx, params)
}

// GetPoolTypeDefinition forwards to the Pool type adapter.
func (h *Handler) GetPoolTypeDefinition(ctx context.Context, params ogenapi.GetPoolTypeDefinitionParams) (*ogenapi.PoolTypeDefSnap, error) {
	return h.poolType.GetPoolTypeDefinition(ctx, params)
}

// ModifyPoolTypeDefinition forwards to the Pool type adapter.
func (h *Handler) ModifyPoolTypeDefinition(ctx context.Context, req *ogenapi.ModifyPoolTypeDefReq, params ogenapi.ModifyPoolTypeDefinitionParams) (*ogenapi.ModifyPoolTypeDefResp, error) {
	return h.poolType.ModifyPoolTypeDefinition(ctx, req, params)
}

// CreateProcessExecution forwards to the Process execution adapter.
func (h *Handler) CreateProcessExecution(ctx context.Context, req *ogenapi.ProcExecDriveExecReq) (*ogenapi.ProcExecDriveExecRes, error) {
	return h.processExec.CreateProcessExecution(ctx, req)
}

// DriveProcessExecution forwards to the Process execution adapter.
func (h *Handler) DriveProcessExecution(ctx context.Context, req *ogenapi.ProcExecDriveExecReq, params ogenapi.DriveProcessExecutionParams) (*ogenapi.ProcExecDriveExecRes, error) {
	return h.processExec.DriveProcessExecution(ctx, req, params)
}

// GetProcessExecution forwards to the Process execution adapter.
func (h *Handler) GetProcessExecution(ctx context.Context, params ogenapi.GetProcessExecutionParams) (*ogenapi.ProcExecExecSnap, error) {
	return h.processExec.GetProcessExecution(ctx, params)
}

// StepProcessExecution forwards to the Process execution adapter.
func (h *Handler) StepProcessExecution(ctx context.Context, req *ogenapi.ProcExecOldStepSpec, params ogenapi.StepProcessExecutionParams) error {
	return h.processExec.StepProcessExecution(ctx, req, params)
}

// CreateProcessTermDeclaration forwards to the Process term adapter.
func (h *Handler) CreateProcessTermDeclaration(ctx context.Context, req *ogenapi.CreateProcTermDeclReq, params ogenapi.CreateProcessTermDeclarationParams) (*ogenapi.CreateProcTermDeclResp, error) {
	return h.processTerm.CreateProcessTermDeclaration(ctx, req, params)
}

// CreateProcessTermDefinition forwards to the Process term adapter.
func (h *Handler) CreateProcessTermDefinition(ctx context.Context, req *ogenapi.CreateProcTermDefReq, params ogenapi.CreateProcessTermDefinitionParams) (*ogenapi.CreateProcTermDefResp, error) {
	return h.processTerm.CreateProcessTermDefinition(ctx, req, params)
}

// GetProcessAssociatedDeclaration forwards to the Process term adapter.
func (h *Handler) GetProcessAssociatedDeclaration(ctx context.Context, params ogenapi.GetProcessAssociatedDeclarationParams) (*ogenapi.ProcTermDeclSnap, error) {
	return h.processTerm.GetProcessAssociatedDeclaration(ctx, params)
}

// GetProcessDeclaration forwards to the Process term adapter.
func (h *Handler) GetProcessDeclaration(ctx context.Context, params ogenapi.GetProcessDeclarationParams) (*ogenapi.ProcTermDeclSnap, error) {
	return h.processTerm.GetProcessDeclaration(ctx, params)
}

// CreateProcessTypeDeclaration forwards to the Process type adapter.
func (h *Handler) CreateProcessTypeDeclaration(ctx context.Context, req *ogenapi.CreateProcTypeDeclReq, params ogenapi.CreateProcessTypeDeclarationParams) (*ogenapi.CreateProcTypeDeclResp, error) {
	return h.processType.CreateProcessTypeDeclaration(ctx, req, params)
}

// CreateProcessTypeDefinition forwards to the Process type adapter.
func (h *Handler) CreateProcessTypeDefinition(ctx context.Context, req *ogenapi.CreateProcTypeDefReq, params ogenapi.CreateProcessTypeDefinitionParams) (*ogenapi.CreateProcTypeDefResp, error) {
	return h.processType.CreateProcessTypeDefinition(ctx, req, params)
}

// GetProcessTypeDeclaration forwards to the Process type adapter.
func (h *Handler) GetProcessTypeDeclaration(ctx context.Context, params ogenapi.GetProcessTypeDeclarationParams) (*ogenapi.ProcTypeDeclSnap, error) {
	return h.processType.GetProcessTypeDeclaration(ctx, params)
}

// GetProcessTypeDefinition forwards to the Process type adapter.
func (h *Handler) GetProcessTypeDefinition(ctx context.Context, params ogenapi.GetProcessTypeDefinitionParams) (*ogenapi.ProcTypeDefSnap, error) {
	return h.processType.GetProcessTypeDefinition(ctx, params)
}

// ModifyProcessTypeDefinition forwards to the Process type adapter.
func (h *Handler) ModifyProcessTypeDefinition(ctx context.Context, req *ogenapi.ModifyProcTypeDefReq, params ogenapi.ModifyProcessTypeDefinitionParams) (*ogenapi.ModifyProcTypeDefResp, error) {
	return h.processType.ModifyProcessTypeDefinition(ctx, req, params)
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
