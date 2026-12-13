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
	CreatePoolExecution(context.Context, *ogenapi.AnyEvalSpec) (*ogenapi.AnyExecRootRef, error)
	StepPoolExecution(context.Context, *ogenapi.PoolExecStepSpec) error
	SpawnPoolExecution(context.Context, *ogenapi.PoolExecStepSpec) (*ogenapi.AnyExecRootRef, error)
	ListPoolExecutions(context.Context, ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecRootRef, error)
}

var _ PoolExecOgenHandler = (*controllerOgen)(nil)

func newControllerOgen(api execeval.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolExecution(ctx context.Context, req *ogenapi.AnyEvalSpec) (result *ogenapi.AnyExecRootRef, err error) {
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
	ref, err := h.api.Run(ctx, spec)
	if err != nil {
		return nil, err
	}
	return rootRefToOgen(ref), nil
}

func (h *controllerOgen) StepPoolExecution(ctx context.Context, req *ogenapi.PoolExecStepSpec) (err error) {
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

func (h *controllerOgen) SpawnPoolExecution(ctx context.Context, req *ogenapi.PoolExecStepSpec) (result *ogenapi.AnyExecRootRef, err error) {
	ctx, end := diagnostic.StartSpan(ctx, "pool.execution.spawn")
	defer func() { end(err) }()
	if req == nil {
		return nil, errors.New("pool execution spawn request is required")
	}
	spec, err := poolStepSpecFromOgen(req)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.Spawn(ctx, spec)
	if err != nil {
		return nil, err
	}
	return rootRefToOgen(ref), nil
}

func rootRefToOgen(ref execroot.RootRef) *ogenapi.AnyExecRootRef {
	return &ogenapi.AnyExecRootRef{
		ExecID: ogenapi.AnyIdentity(identity.ConvertToString(ref.ExecID)),
		ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(ref.ExecRN)),
	}
}

func (h *controllerOgen) ListPoolExecutions(ctx context.Context, params ogenapi.ListPoolExecutionsParams) ([]ogenapi.AnyExecRootRef, error) {
	termID, err := identity.ConvertFromString(string(params.ID))
	if err != nil {
		return nil, err
	}
	refs, err := h.api.ListExecutions(ctx, termID)
	if err != nil {
		h.log.ErrorContext(ctx, "pool execution listing failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	result := make([]ogenapi.AnyExecRootRef, len(refs))
	for i, ref := range refs {
		result[i] = *rootRefToOgen(ref)
	}
	return result, nil
}
