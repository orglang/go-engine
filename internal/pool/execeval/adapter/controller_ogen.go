package adapter

import (
	"context"
	"encoding/json"
	"log/slog"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	webapi "orglang/go-engine/internal/app/web/api"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/pool/execeval/core"
)

// controllerOgen adapts the generated Ogen Pool execution contract to the
// existing execution service. Description and type operations are implemented
// by their respective Pool adapters.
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
	dto, err := decodeOgenRequest[webapi.AnyEvalSpec](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	spec, err := poolExecSpecToCore(dto)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.Run(ctx, spec)
	if err != nil {
		return nil, err
	}
	return rootRefToOgen(ref), nil
}

func (h *controllerOgen) StepPoolExecution(ctx context.Context, req *ogenapi.PoolStepSpec) error {
	dto, err := decodeOgenRequest[webapi.PoolStepSpec](req)
	if err != nil {
		return err
	}
	if err := dto.Validate(); err != nil {
		return err
	}
	spec, err := poolStepSpecToCore(dto)
	if err != nil {
		return err
	}
	return h.api.Take(ctx, spec)
}

func (h *controllerOgen) SpawnPoolExecution(ctx context.Context, req *ogenapi.PoolStepSpec) (*ogenapi.AnyExecRootRef, error) {
	dto, err := decodeOgenRequest[webapi.PoolStepSpec](req)
	if err != nil {
		return nil, err
	}
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	spec, err := poolStepSpecToCore(dto)
	if err != nil {
		return nil, err
	}
	ref, err := h.api.Spawn(ctx, spec)
	if err != nil {
		return nil, err
	}
	return rootRefToOgen(ref), nil
}

// decodeOgenRequest reuses the established API validation DTOs and domain
// conversion functions while keeping the generated Ogen contract at the edge.
func decodeOgenRequest[T any](req any) (T, error) {
	var dto T
	data, err := json.Marshal(req)
	if err != nil {
		return dto, err
	}
	err = json.Unmarshal(data, &dto)
	return dto, err
}

func rootRefToOgen(ref execroot.RootRef) *ogenapi.AnyExecRootRef {
	return &ogenapi.AnyExecRootRef{
		ExecID: ogenapi.AnyIdentity(identity.ConvertToString(ref.ExecID)),
		ExecRn: ogenapi.AnySeqnum(seqnum.ConvertToInt(ref.ExecRN)),
	}
}
