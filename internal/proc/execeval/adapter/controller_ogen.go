package adapter

import (
	"context"
	"errors"
	"log/slog"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/proc/execeval/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type ProcessExecutionOgenHandler interface {
	StepProcessExecution(context.Context, *ogenapi.ProcStepSpec, ogenapi.StepProcessExecutionParams) error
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

func (h *controllerOgen) StepProcessExecution(ctx context.Context, req *ogenapi.ProcStepSpec, params ogenapi.StepProcessExecutionParams) error {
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
