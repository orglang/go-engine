package adapter

import (
	"context"
	"errors"
	"log/slog"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/lib/diagnostic"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

type ProcessExecOgenHandler interface {
	CreateProcessExecution(context.Context, *ogenapi.ProcExecDriveExecReq) (*ogenapi.ProcExecDriveExecRes, error)
	DriveProcessExecution(context.Context, *ogenapi.ProcExecDriveExecReq, ogenapi.DriveProcessExecutionParams) (*ogenapi.ProcExecDriveExecRes, error)
	GetProcessExecution(context.Context, ogenapi.GetProcessExecutionParams) (*ogenapi.ProcExecExecSnap, error)
	StepProcessExecution(context.Context, *ogenapi.ProcExecOldStepSpec, ogenapi.StepProcessExecutionParams) error
	ListProcessExecutions(context.Context, ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootPtr, error)
}

type controllerOgen struct {
	api execeval.API
	log *slog.Logger
}

var _ ProcessExecOgenHandler = (*controllerOgen)(nil)

func newControllerOgen(api execeval.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{
		api: api,
		log: log.With(slog.String("name", "controllerOgen")),
	}
}

func (h *controllerOgen) CreateProcessExecution(ctx context.Context, req *ogenapi.ProcExecDriveExecReq) (*ogenapi.ProcExecDriveExecRes, error) {
	if req == nil {
		return nil, errors.New("process execution drive request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := rejectUnsupportedDriveExecSections(req.Decl, len(req.Evals), len(req.Exchs)); err != nil {
		return nil, err
	}
	ptr, evalIDs, err := h.api.DriveExec(ctx, execroot.RootPtr{}, execeval.ExecSpec{})
	if err != nil {
		return nil, err
	}
	return driveExecResToOgen(ptr, evalIDs), nil
}

func (h *controllerOgen) DriveProcessExecution(ctx context.Context, req *ogenapi.ProcExecDriveExecReq, params ogenapi.DriveProcessExecutionParams) (*ogenapi.ProcExecDriveExecRes, error) {
	if req == nil {
		return nil, errors.New("process execution drive request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	execID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	rootPtr := execroot.RootPtr{ExecID: execID, ExecRN: seqnum.ConvertFromInt(int64(params.Rn))}
	if err := rejectUnsupportedDriveExecSections(req.Decl, len(req.Evals), len(req.Exchs)); err != nil {
		return nil, err
	}
	ptr, evalIDs, err := h.api.DriveExec(ctx, rootPtr, execeval.ExecSpec{})
	if err != nil {
		return nil, err
	}
	return driveExecResToOgen(ptr, evalIDs), nil
}

func rejectUnsupportedDriveExecSections(decl ogenapi.OptAnyExecDeclSpec, evalCount, exchCount int) error {
	if value, ok := decl.Get(); ok && value.ImpVars != nil || evalCount != 0 || exchCount != 0 {
		return execeval.ErrDriveExecSectionsNotImplemented
	}
	return nil
}

func driveExecResToOgen(ptr execroot.RootPtr, evalIDs []identity.ADT) *ogenapi.ProcExecDriveExecRes {
	result := &ogenapi.ProcExecDriveExecRes{
		ExecPtr: ogenapi.AnyExecRootPtr{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(ptr.ExecID)),
			ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ptr.ExecRN)),
		},
		EvalIds: make([]ogenapi.AnyIdentity, len(evalIDs)),
	}
	for i, id := range evalIDs {
		result.EvalIds[i] = ogenapi.AnyIdentity(identity.ConvertToString(id))
	}
	return result
}

func (h *controllerOgen) GetProcessExecution(ctx context.Context, params ogenapi.GetProcessExecutionParams) (result *ogenapi.ProcExecExecSnap, err error) {
	ctx, end := diagnostic.StartSpan(ctx, "process.execution.get")
	defer func() { end(err) }()
	diagnostic.SetAttribute(ctx, "execution.id", string(params.ID))
	execID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		h.log.Error("process execution identity conversion failed", slog.Any("id", params.ID), slog.Any("error", err))
		return nil, err
	}
	rootPtr := execroot.RootPtr{ExecID: execID}
	if params.Rn.Set {
		rootPtr.ExecRN = seqnum.ConvertFromInt(int64(params.Rn.Value))
	}
	snap, err := h.api.RetrieveSnap(ctx, rootPtr)
	if err != nil {
		h.log.Error("process execution retrieval failed", slog.Any("rootPtr", rootPtr), slog.Any("error", err))
		return nil, err
	}
	return EvalSnapToOgen(snap), nil
}

func (h *controllerOgen) StepProcessExecution(ctx context.Context, req *ogenapi.ProcExecOldStepSpec, params ogenapi.StepProcessExecutionParams) (err error) {
	ctx, end := diagnostic.StartSpan(ctx, "process.execution.step")
	defer func() { end(err) }()
	diagnostic.SetAttribute(ctx, "execution.id", string(params.ID))
	if req == nil {
		return errors.New("process execution step request is required")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	execID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return err
	}
	expr, err := processExprFromOgen(req.ProcExpr)
	if err != nil {
		return err
	}
	spec := execeval.OldStepSpec{
		ExecPtr:  execroot.RootPtr{ExecID: execID},
		ProcExpr: expr,
	}
	if err := h.api.Take(ctx, spec); err != nil {
		h.log.ErrorContext(ctx, "process execution step failed", slog.Any("exec_id", params.ID), slog.Any("error", err))
		return err
	}
	return nil
}

func (h *controllerOgen) ListProcessExecutions(ctx context.Context, params ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootPtr, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	rootPtrs, err := h.api.ListExecutions(ctx, termID)
	if err != nil {
		h.log.ErrorContext(ctx, "process execution listing failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	result := make([]ogenapi.AnyExecRootPtr, len(rootPtrs))
	for i, rootPtr := range rootPtrs {
		result[i] = ogenapi.AnyExecRootPtr{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(rootPtr.ExecID)),
			ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(rootPtr.ExecRN)),
		}
	}
	return result, nil
}
