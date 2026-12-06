package adapter

import (
	"context"
	"log/slog"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
)

// controllerOgen adapts the generated Ogen Pool execution contract to the execution service.
type controllerOgen struct {
	api execeval.API
	log *slog.Logger
}

type poolExecutionHandler interface {
	CreatePoolExecution(context.Context, *ogenapi.AnyEvalSpec) (*ogenapi.AnyExecRootRef, error)
	StepPoolExecution(context.Context, *ogenapi.PoolStepSpec) error
	SpawnPoolExecution(context.Context, *ogenapi.PoolStepSpec) (*ogenapi.AnyExecRootRef, error)
}

var _ poolExecutionHandler = (*controllerOgen)(nil)

func newControllerOgen(api execeval.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log.With(slog.String("name", "controllerOgen"))}
}

func (h *controllerOgen) CreatePoolExecution(ctx context.Context, req *ogenapi.AnyEvalSpec) (*ogenapi.AnyExecRootRef, error) {
	if err := req.Validate(); err != nil { return nil, err }
	if err := req.ValidateOzzo(); err != nil { return nil, err }
	spec, err := OgenEvalSpecToCore(*req)
	if err != nil { return nil, err }
	ref, err := h.api.Run(ctx, spec)
	if err != nil { return nil, err }
	return rootRefToOgen(ref), nil
}

func (h *controllerOgen) StepPoolExecution(ctx context.Context, req *ogenapi.PoolStepSpec) error {
	spec, err := poolStepSpecFromOgen(req)
	if err != nil { return err }
	return h.api.Take(ctx, spec)
}

func (h *controllerOgen) SpawnPoolExecution(ctx context.Context, req *ogenapi.PoolStepSpec) (*ogenapi.AnyExecRootRef, error) {
	spec, err := poolStepSpecFromOgen(req)
	if err != nil { return nil, err }
	ref, err := h.api.Spawn(ctx, spec)
	if err != nil { return nil, err }
	return rootRefToOgen(ref), nil
}

func rootRefToOgen(ref execroot.RootRef) *ogenapi.AnyExecRootRef {
	return &ogenapi.AnyExecRootRef{
		ExecID: ogenapi.AnyIdentity(identity.ConvertToString(ref.ExecID)),
		ExecRn: ogenapi.AnySeqnum(seqnum.ConvertToInt(ref.ExecRN)),
	}
}
