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
	execeval "orglang/go-engine/internal/pool/execeval/core"
)

// controllerOgen adapts the generated Ogen Pool execution contract to the
// existing execution service. Description and type operations are implemented
// by their respective Pool adapters.
type controllerOgen struct {
	api execeval.API
	log *slog.Logger
}

type PoolExecOgenHandler interface {
	CreatePoolExecution(context.Context, *ogenapi.PoolExecDriveExecReq) (*ogenapi.PoolExecDriveExecRes, error)
	DrivePoolExecution(context.Context, *ogenapi.PoolExecDriveExecReq, ogenapi.DrivePoolExecutionParams) (*ogenapi.PoolExecDriveExecRes, error)
	CreatePoolEvaluation(context.Context, *ogenapi.AnyEvalSpec) (*ogenapi.AnyExecEvalPtr, error)
	StepPoolExecution(context.Context, *ogenapi.PoolExecOldStepSpec) error
	SpawnPoolExecution(context.Context, *ogenapi.PoolExecOldStepSpec) (*ogenapi.AnyExecEvalPtr, error)
	ListPoolExecutions(context.Context, ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecEvalPtr, error)
}

var _ PoolExecOgenHandler = (*controllerOgen)(nil)

func newControllerOgen(api execeval.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolEvaluation(ctx context.Context, req *ogenapi.AnyEvalSpec) (result *ogenapi.AnyExecEvalPtr, err error) {
	ctx, end := diagnostic.StartSpan(ctx, "pool.execution.create")
	defer func() { end(err) }()
	if req == nil {
		return nil, errors.New("pool execution request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	spec, err := OgenEvalSpecToCore(*req)
	if err != nil {
		return nil, err
	}
	evalPtr, err := h.api.Run(ctx, spec)
	if err != nil {
		return nil, err
	}
	return evalPtrToOgen(evalPtr), nil
}

// CreatePoolExecution supplies a zero-valued RootPtr for the create branch.
func (h *controllerOgen) CreatePoolExecution(ctx context.Context, req *ogenapi.PoolExecDriveExecReq) (*ogenapi.PoolExecDriveExecRes, error) {
	if req == nil {
		return nil, errors.New("pool execution drive request is required")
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

// DrivePoolExecution builds the aggregate pointer from the path ID and expected revision.
func (h *controllerOgen) DrivePoolExecution(ctx context.Context, req *ogenapi.PoolExecDriveExecReq, params ogenapi.DrivePoolExecutionParams) (*ogenapi.PoolExecDriveExecRes, error) {
	if req == nil {
		return nil, errors.New("pool execution drive request is required")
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

func driveExecResToOgen(ptr execroot.RootPtr, evalIDs []identity.ADT) *ogenapi.PoolExecDriveExecRes {
	result := &ogenapi.PoolExecDriveExecRes{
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

func (h *controllerOgen) StepPoolExecution(ctx context.Context, req *ogenapi.PoolExecOldStepSpec) (err error) {
	ctx, end := diagnostic.StartSpan(ctx, "pool.execution.step")
	defer func() { end(err) }()
	if req == nil {
		return errors.New("pool execution step request is required")
	}
	spec, err := poolStepSpecFromOgen(req)
	if err != nil {
		return err
	}
	return h.api.Take(ctx, spec)
}

func (h *controllerOgen) SpawnPoolExecution(ctx context.Context, req *ogenapi.PoolExecOldStepSpec) (result *ogenapi.AnyExecEvalPtr, err error) {
	ctx, end := diagnostic.StartSpan(ctx, "pool.execution.spawn")
	defer func() { end(err) }()
	if req == nil {
		return nil, errors.New("pool execution spawn request is required")
	}
	spec, err := poolStepSpecFromOgen(req)
	if err != nil {
		return nil, err
	}
	evalPtr, err := h.api.Spawn(ctx, spec)
	if err != nil {
		return nil, err
	}
	return evalPtrToOgen(evalPtr), nil
}

func evalPtrToOgen(evalPtr execroot.EvalPtr) *ogenapi.AnyExecEvalPtr {
	return &ogenapi.AnyExecEvalPtr{
		EvalID: ogenapi.AnyIdentity(identity.ConvertToString(evalPtr.EvalID)),
		ExecPtr: ogenapi.AnyExecRootPtr{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(evalPtr.ExecID)),
			ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(evalPtr.ExecRN)),
		},
	}
}

func (h *controllerOgen) ListPoolExecutions(ctx context.Context, params ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecEvalPtr, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	evalPtrs, err := h.api.ListExecutions(ctx, termID)
	if err != nil {
		h.log.ErrorContext(ctx, "pool execution listing failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	result := make([]ogenapi.AnyExecEvalPtr, len(evalPtrs))
	for i, evalPtr := range evalPtrs {
		result[i] = *evalPtrToOgen(evalPtr)
	}
	return result, nil
}
