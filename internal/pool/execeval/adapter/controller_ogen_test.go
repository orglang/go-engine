package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
)

type poolExecutionAPISpy struct {
	runCalls   int
	takeCalls  int
	spawnCalls int
	runSpec    execeval.EvalSpec
}

func (s *poolExecutionAPISpy) Run(_ context.Context, spec execeval.EvalSpec) (execroot.RootRef, error) {
	s.runCalls++
	s.runSpec = spec
	return execroot.New(), nil
}

func (s *poolExecutionAPISpy) Take(_ context.Context, _ execstep.StepSpec) error {
	s.takeCalls++
	return nil
}

func (s *poolExecutionAPISpy) Spawn(_ context.Context, _ execstep.StepSpec) (execroot.RootRef, error) {
	s.spawnCalls++
	return execroot.New(), nil
}

func TestControllerOgenCreatePoolExecution(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	ref, err := handler.CreatePoolExecution(context.Background(), &ogenapi.AnyEvalSpec{
		TermQn:    "pool.term",
		LiabVar:   ogenapi.AnyEvalVarSpec{CommPh: "liab", TermQn: "pool.term"},
		AssetVars: []ogenapi.AnyEvalVarSpec{},
	})
	if err != nil {
		t.Fatalf("CreatePoolExecution() error = %v", err)
	}
	if ref == nil || ref.ExecID == "" || ref.ExecRn < 1 {
		t.Fatalf("CreatePoolExecution() returned invalid reference: %#v", ref)
	}
	if api.runCalls != 1 {
		t.Fatalf("Run() calls = %d, want 1", api.runCalls)
	}
	if got := len(api.runSpec.AssetVars); got != 0 {
		t.Fatalf("asset vars = %d, want 0", got)
	}
}

func TestControllerOgenCreatePoolExecutionRejectsInvalidRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	_, err := handler.CreatePoolExecution(context.Background(), &ogenapi.AnyEvalSpec{})
	if err == nil {
		t.Fatal("CreatePoolExecution() error = nil, want validation error")
	}
	if api.runCalls != 0 {
		t.Fatalf("Run() calls = %d, want 0", api.runCalls)
	}
}
