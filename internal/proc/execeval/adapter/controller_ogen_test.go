package adapter

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/proc/execeval/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type processExecAPIStub struct {
	ref  execroot.RootRef
	snap execeval.EvalSnap
	err  error
}

func (s *processExecAPIStub) Take(context.Context, execstep.StepSpec) error { return nil }

func (s *processExecAPIStub) RetrieveSnap(_ context.Context, ref execroot.RootRef) (execeval.EvalSnap, error) {
	s.ref = ref
	return s.snap, s.err
}

func TestGetProcessExecution(t *testing.T) {
	id := identity.New()
	api := &processExecAPIStub{
		snap: execeval.EvalSnap{RootRef: execroot.RootRef{ExecID: id}},
	}
	h := newControllerOgen(api, testLogger())

	got, err := h.GetProcessExecution(context.Background(), ogenapi.GetProcessExecutionParams{
		ID: ogenapi.AnyIdentity(identity.ConvertToString(id)),
	})
	if err != nil {
		t.Fatalf("GetProcessExecution() error = %v", err)
	}
	if api.ref.ExecID != id {
		t.Fatalf("retrieved ref ID = %v, want %v", api.ref.ExecID, id)
	}
	if got.RootRef.ExecID != ogenapi.AnyIdentity(identity.ConvertToString(id)) {
		t.Fatalf("response root ID = %q, want %q", got.RootRef.ExecID, identity.ConvertToString(id))
	}
}

func TestGetProcessExecutionPassesRevision(t *testing.T) {
	id := identity.New()
	api := &processExecAPIStub{}
	h := newControllerOgen(api, testLogger())

	_, err := h.GetProcessExecution(context.Background(), ogenapi.GetProcessExecutionParams{
		ID: idString(id),
		Rn: ogenapi.OptAnyRevnum{Set: true, Value: ogenapi.AnyRevnum(7)},
	})
	if err != nil {
		t.Fatalf("GetProcessExecution() error = %v", err)
	}
	if got, want := int64(api.ref.ExecRN), int64(7); got != want {
		t.Fatalf("retrieved revision = %d, want %d", got, want)
	}
}

func TestGetProcessExecutionReturnsRetrievalError(t *testing.T) {
	wantErr := errors.New("retrieve failed")
	h := newControllerOgen(&processExecAPIStub{err: wantErr}, testLogger())

	_, err := h.GetProcessExecution(context.Background(), ogenapi.GetProcessExecutionParams{ID: idString(identity.New())})
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetProcessExecution() error = %v, want %v", err, wantErr)
	}
}

func idString(id identity.ADT) ogenapi.AnyIdentity {
	return ogenapi.AnyIdentity(identity.ConvertToString(id))
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
