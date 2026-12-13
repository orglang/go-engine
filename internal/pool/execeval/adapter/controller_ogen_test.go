package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
)

type poolExecutionAPISpy struct {
	runCalls   int
	takeCalls  int
	spawnCalls int
	listCalls  int
	listRefs   []execroot.RootRef
	runSpec    execeval.EvalSpec
	takeSpec   execstep.StepSpec
	spawnSpec  execstep.StepSpec
}

func (s *poolExecutionAPISpy) Run(_ context.Context, spec execeval.EvalSpec) (execroot.RootRef, error) {
	s.runCalls++
	s.runSpec = spec
	return execroot.New(), nil
}

func (s *poolExecutionAPISpy) Take(_ context.Context, spec execstep.StepSpec) error {
	s.takeCalls++
	s.takeSpec = spec
	return nil
}

func (s *poolExecutionAPISpy) Spawn(_ context.Context, spec execstep.StepSpec) (execroot.RootRef, error) {
	s.spawnCalls++
	s.spawnSpec = spec
	return execroot.New(), nil
}

func (s *poolExecutionAPISpy) ListExecutions(_ context.Context, termID identity.ADT) ([]execroot.RootRef, error) {
	s.listCalls++
	return s.listRefs, nil
}

func newPoolStepRequest() (*ogenapi.PoolExecStepSpec, identity.ADT) {
	execID := identity.New()
	return &ogenapi.PoolExecStepSpec{
		RootRef: ogenapi.AnyExecRootRef{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(execID)),
			ExecRn: 3,
		},
		PoolExpr: &ogenapi.PoolExecTermExprSpec{
			OneOf: ogenapi.NewPoolExecTermReleaseSpecPoolExecTermExprSpecSum(
				ogenapi.PoolExecTermReleaseSpec{CommPh: "channel"},
			),
		},
	}, execID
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
	if uniqsym.ConvertToString(api.runSpec.TermQN) != "pool.term" || api.runSpec.LiabVar.ChnlPH != "liab" {
		t.Fatalf("Run() received unexpected converted spec: %#v", api.runSpec)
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

func TestControllerOgenCreatePoolExecutionRejectsNilRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	if _, err := handler.CreatePoolExecution(context.Background(), nil); err == nil {
		t.Fatal("CreatePoolExecution(nil) error = nil, want error")
	}
	if api.runCalls != 0 {
		t.Fatalf("Run() calls = %d, want 0", api.runCalls)
	}
}

func TestControllerOgenStepPoolExecutionUsesDirectOgenConversion(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)
	req, execID := newPoolStepRequest()

	if err := handler.StepPoolExecution(context.Background(), req); err != nil {
		t.Fatalf("StepPoolExecution() error = %v", err)
	}
	if api.takeCalls != 1 {
		t.Fatalf("Take() calls = %d, want 1", api.takeCalls)
	}
	if api.takeSpec.RootRef.ExecID != execID || api.takeSpec.RootRef.ExecRN != 3 {
		t.Fatalf("Take() received unexpected root ref: %#v", api.takeSpec.RootRef)
	}
	if _, ok := api.takeSpec.PoolExpr.(execeval.ReleaseSpec); !ok {
		t.Fatalf("Take() expression type = %T, want ReleaseSpec", api.takeSpec.PoolExpr)
	}
}

func TestControllerOgenStepPoolExecutionRejectsNilRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	if err := handler.StepPoolExecution(context.Background(), nil); err == nil {
		t.Fatal("StepPoolExecution(nil) error = nil, want error")
	}
	if api.takeCalls != 0 {
		t.Fatalf("Take() calls = %d, want 0", api.takeCalls)
	}
}

func TestControllerOgenSpawnPoolExecutionUsesDirectOgenConversion(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)
	req, execID := newPoolStepRequest()

	ref, err := handler.SpawnPoolExecution(context.Background(), req)
	if err != nil {
		t.Fatalf("SpawnPoolExecution() error = %v", err)
	}
	if ref == nil || ref.ExecID == "" || ref.ExecRn < 1 {
		t.Fatalf("SpawnPoolExecution() returned invalid reference: %#v", ref)
	}
	if api.spawnCalls != 1 {
		t.Fatalf("Spawn() calls = %d, want 1", api.spawnCalls)
	}
	if api.spawnSpec.RootRef.ExecID != execID || api.spawnSpec.RootRef.ExecRN != 3 {
		t.Fatalf("Spawn() received unexpected root ref: %#v", api.spawnSpec.RootRef)
	}
	if _, ok := api.spawnSpec.PoolExpr.(execeval.ReleaseSpec); !ok {
		t.Fatalf("Spawn() expression type = %T, want ReleaseSpec", api.spawnSpec.PoolExpr)
	}
}

func TestControllerOgenSpawnPoolExecutionRejectsNilRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	if _, err := handler.SpawnPoolExecution(context.Background(), nil); err == nil {
		t.Fatal("SpawnPoolExecution(nil) error = nil, want error")
	}
	if api.spawnCalls != 0 {
		t.Fatalf("Spawn() calls = %d, want 0", api.spawnCalls)
	}
}

func TestControllerOgenListPoolExecutions(t *testing.T) {
	execID := identity.New()
	termID := identity.New()
	api := &poolExecutionAPISpy{
		listRefs: []execroot.RootRef{{ExecID: execID, ExecRN: 7}},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	refs, err := handler.ListPoolExecutions(context.Background(), ogenapi.ListPoolExecutionsParams{
		ID: ogenapi.AnyIdentity(identity.ConvertToString(termID)),
	})
	if err != nil {
		t.Fatalf("ListPoolExecutions() error = %v", err)
	}
	if api.listCalls != 1 {
		t.Fatalf("ListExecutions() calls = %d, want 1", api.listCalls)
	}
	if len(refs) != 1 || string(refs[0].ExecID) != identity.ConvertToString(execID) || int64(refs[0].ExecRn) != 7 {
		t.Fatalf("ListPoolExecutions() = %#v, want execution %q at revision 7", refs, execID)
	}
}

func TestControllerOgenListPoolExecutionsRejectsInvalidIdentity(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	if _, err := handler.ListPoolExecutions(context.Background(), ogenapi.ListPoolExecutionsParams{ID: "invalid"}); err == nil {
		t.Fatal("ListPoolExecutions() error = nil, want identity conversion error")
	}
	if api.listCalls != 0 {
		t.Fatalf("ListExecutions() calls = %d, want 0", api.listCalls)
	}
}
