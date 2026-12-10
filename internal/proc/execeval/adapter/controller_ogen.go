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
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type ProcessExecOgenHandler interface {
	GetProcessExecution(context.Context, ogenapi.GetProcessExecutionParams) (*ogenapi.ProcExecSnap, error)
	StepProcessExecution(context.Context, *ogenapi.ProcStepSpec, ogenapi.StepProcessExecutionParams) error
	ListProcessExecutions(context.Context, ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootRef, error)
}

type controllerOgen struct {
	ogenapi.UnimplementedHandler
	api execeval.API
	log *slog.Logger
}

var _ ogenapi.ProcessHandler = (*controllerOgen)(nil)

func newControllerOgen(api execeval.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{
		api: api,
		log: log.With(slog.String("name", "controllerOgen")),
	}
}

func (h *controllerOgen) GetProcessExecution(ctx context.Context, params ogenapi.GetProcessExecutionParams) (result *ogenapi.ProcExecSnap, err error) {
	ctx, end := diagnostic.StartSpan(ctx, "process.execution.get")
	defer func() { end(err) }()
	diagnostic.SetAttribute(ctx, "execution.id", string(params.ID))
	execID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		h.log.Error("process execution identity conversion failed", slog.Any("id", params.ID), slog.Any("error", err))
		return nil, err
	}
	ref := execroot.RootRef{ExecID: execID}
	if params.Rn.Set {
		ref.ExecRN = seqnum.ConvertFromInt(int64(params.Rn.Value))
	}
	snap, err := h.api.RetrieveSnap(ctx, ref)
	if err != nil {
		h.log.Error("process execution retrieval failed", slog.Any("ref", ref), slog.Any("error", err))
		return nil, err
	}
	return EvalSnapToOgen(snap), nil
}

func (h *controllerOgen) StepProcessExecution(ctx context.Context, req *ogenapi.ProcStepSpec, params ogenapi.StepProcessExecutionParams) (err error) {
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
	spec := execstep.StepSpec{
		RootRef:  execroot.RootRef{ExecID: execID},
		ProcExpr: expr,
	}
	if err := h.api.Take(ctx, spec); err != nil {
		h.log.ErrorContext(ctx, "process execution step failed", slog.Any("exec_id", params.ID), slog.Any("error", err))
		return err
	}
	return nil
}

func (h *controllerOgen) ListProcessExecutions(ctx context.Context, params ogenapi.ListProcessExecutionsParams) ([]ogenapi.AnyExecRootRef, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	refs, err := h.api.ListExecutions(ctx, termID)
	if err != nil {
		h.log.ErrorContext(ctx, "process execution listing failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	result := make([]ogenapi.AnyExecRootRef, len(refs))
	for i, ref := range refs {
		result[i] = ogenapi.AnyExecRootRef{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(ref.ExecID)),
			ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ref.ExecRN)),
		}
	}
	return result, nil
}
