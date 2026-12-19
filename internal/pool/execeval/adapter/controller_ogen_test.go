package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/pool/execeval/core"
)

type poolExecutionAPISpy struct {
	runCalls   int
	takeCalls  int
	spawnCalls int
	listCalls  int
	listRefs   []execroot.EvalPtr
	runSpec    execeval.OldEvalSpec
	takeSpec   execeval.OldStepSpec
	spawnSpec  execeval.OldStepSpec
}

func (s *poolExecutionAPISpy) DriveExec(_ context.Context, ptr execroot.RootPtr, _ execeval.ExecSpec) (execroot.RootPtr, []identity.ADT, error) { return ptr, nil, nil }\n\nfunc (s *poolExecutionAPISpy) Run(_ context.Context, spec execeval.OldEvalSpec) (execroot.EvalPtr, error) {
	s.runCalls++
	s.runSpec = spec
	return execroot.EvalPtr{EvalID: identity.New(), RootPtr: execroot.RootPtr{ExecID: identity.New(), ExecRN: seqnum.ADT(1)}}, nil
}

func (s *poolExecutionAPISpy) Take(_ context.Context, spec execeval.OldStepSpec) error {
	s.takeCalls++
	s.takeSpec = spec
	return nil
}

func (s *poolExecutionAPISpy) Spawn(_ context.Context, spec execeval.OldStepSpec) (execroot.EvalPtr, error) {
	s.spawnCalls++
	s.spawnSpec = spec
	return execroot.EvalPtr{EvalID: identity.New(), RootPtr: execroot.RootPtr{ExecID: identity.New(), ExecRN: seqnum.ADT(1)}}, nil
}

func (s *poolExecutionAPISpy) ListExecutions(_ context.Context, termID identity.ADT) ([]execroot.EvalPtr, error) {
	s.listCalls++
	return s.listRefs, nil
}

func newPoolStepRequest() (*ogenapi.PoolExecOldStepSpec, identity.ADT) {
	execID := identity.New()
	return &ogenapi.PoolExecOldStepSpec{
		EvalPtr: ogenapi.AnyExecEvalPtr{EvalID: ogenapi.AnyIdentity(identity.ConvertToString(identity.New())), ExecPtr: ogenapi.AnyExecRootPtr{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(execID)),
			ExecRn: 3,
		}},
		PoolExpr: &ogenapi.PoolExecTermExprSpec{
			OneOf: ogenapi.NewPoolExecTermReleaseSpecPoolExecTermExprSpecSum(
				ogenapi.PoolExecTermReleaseSpec{CommPh: "channel"},
			),
		},
	}, execID
}

func TestControllerOgenCreatePoolEvaluation(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	evalPtr, err := handler.CreatePoolEvaluation(context.Background(), &ogenapi.AnyEvalSpec{
		TermQn:    "pool.term",
		LiabVar:   ogenapi.AnyEvalVarSpec{CommPh: "liab", TermQn: "pool.term"},
		AssetVars: []ogenapi.AnyEvalVarSpec{},
	})
	if err != nil {
		t.Fatalf("CreatePoolEvaluation() error = %v", err)
	}
	if evalPtr == nil || evalPtr.EvalID == "" || evalPtr.ExecPtr.ExecID == "" || evalPtr.ExecPtr.ExecRn < 1 {
		t.Fatalf("CreatePoolEvaluation() returned invalid reference: %#v", evalPtr)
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

func TestControllerOgenCreatePoolEvaluationRejectsInvalidRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	_, err := handler.CreatePoolEvaluation(context.Background(), &ogenapi.AnyEvalSpec{})
	if err == nil {
		t.Fatal("CreatePoolEvaluation() error = nil, want validation error")
	}
	if api.runCalls != 0 {
		t.Fatalf("Run() calls = %d, want 0", api.runCalls)
	}
}

func TestControllerOgenCreatePoolEvaluationRejectsNilRequest(t *testing.T) {
	api := &poolExecutionAPISpy{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	if _, err := handler.CreatePoolEvaluation(context.Background(), nil); err == nil {
		t.Fatal("CreatePoolEvaluation(nil) error = nil, want error")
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
	if api.takeSpec.EvalID.IsEmpty() || api.takeSpec.ExecPtr.ExecID != execID || api.takeSpec.ExecPtr.ExecRN != 3 {
		t.Fatalf("Take() received unexpected root rootPtr: %#v", api.takeSpec.ExecPtr)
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

	evalPtr, err := handler.SpawnPoolExecution(context.Background(), req)
	if err != nil {
		t.Fatalf("SpawnPoolExecution() error = %v", err)
	}
	if evalPtr == nil || evalPtr.EvalID == "" || evalPtr.ExecPtr.ExecID == "" || evalPtr.ExecPtr.ExecRn < 1 {
		t.Fatalf("SpawnPoolExecution() returned invalid reference: %#v", evalPtr)
	}
	if api.spawnCalls != 1 {
		t.Fatalf("Spawn() calls = %d, want 1", api.spawnCalls)
	}
	if api.spawnSpec.EvalID.IsEmpty() || api.spawnSpec.ExecPtr.ExecID != execID || api.spawnSpec.ExecPtr.ExecRN != 3 {
		t.Fatalf("Spawn() received unexpected root rootPtr: %#v", api.spawnSpec.ExecPtr)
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
		listRefs: []execroot.EvalPtr{{EvalID: identity.New(), RootPtr: execroot.RootPtr{ExecID: execID, ExecRN: 7}}},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, logger)

	evalPtrs, err := handler.ListPoolExecutions(context.Background(), ogenapi.ListPoolExecutionsParams{
		ID: ogenapi.AnyIdentity(identity.ConvertToString(termID)),
	})
	if err != nil {
		t.Fatalf("ListPoolExecutions() error = %v", err)
	}
	if api.listCalls != 1 {
		t.Fatalf("ListExecutions() calls = %d, want 1", api.listCalls)
	}
	if len(evalPtrs) != 1 || string(evalPtrs[0].ExecPtr.ExecID) != identity.ConvertToString(execID) || int64(evalPtrs[0].ExecPtr.ExecRn) != 7 {
		t.Fatalf("ListPoolExecutions() = %#v, want execution %q at revision 7", evalPtrs, execID)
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
