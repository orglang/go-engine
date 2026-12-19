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
)

type processExecAPIStub struct {
	rootPtr   execroot.RootPtr
	snap      execeval.EvalVarsSnap
	err       error
	listRefs  []execroot.RootPtr
	listCalls int
}

func (s *processExecAPIStub) DriveExec(_ context.Context, ptr execroot.RootPtr, _ execeval.ExecSpec) (execroot.RootPtr, []identity.ADT, error) {
	return ptr, nil, nil
}

func (s *processExecAPIStub) Take(context.Context, execeval.OldStepSpec) error { return nil }

func (s *processExecAPIStub) ListExecutions(context.Context, identity.ADT) ([]execroot.RootPtr, error) {
	s.listCalls++
	return s.listRefs, nil
}

func (s *processExecAPIStub) RetrieveSnap(_ context.Context, rootPtr execroot.RootPtr) (execeval.EvalVarsSnap, error) {
	s.rootPtr = rootPtr
	return s.snap, s.err
}

func TestListProcessExecutions(t *testing.T) {
	termID, execID := identity.New(), identity.New()
	api := &processExecAPIStub{listRefs: []execroot.RootPtr{{ExecID: execID, ExecRN: 9}}}
	h := newControllerOgen(api, testLogger())

	got, err := h.ListProcessExecutions(context.Background(), ogenapi.ListProcessExecutionsParams{ID: idString(termID)})
	if err != nil {
		t.Fatalf("ListProcessExecutions() error = %v", err)
	}
	if api.listCalls != 1 {
		t.Fatalf("ListExecutions() calls = %d, want 1", api.listCalls)
	}
	if len(got) != 1 || string(got[0].ExecID) != identity.ConvertToString(execID) || int64(got[0].ExecRn) != 9 {
		t.Fatalf("ListProcessExecutions() = %#v, want execution %q at revision 9", got, execID)
	}
}

func TestListProcessExecutionsRejectsInvalidIdentity(t *testing.T) {
	api := &processExecAPIStub{}
	h := newControllerOgen(api, testLogger())
	if _, err := h.ListProcessExecutions(context.Background(), ogenapi.ListProcessExecutionsParams{ID: "invalid"}); err == nil {
		t.Fatal("ListProcessExecutions() error = nil, want identity conversion error")
	}
	if api.listCalls != 0 {
		t.Fatalf("ListExecutions() calls = %d, want 0", api.listCalls)
	}
}

func TestGetProcessExecution(t *testing.T) {
	id := identity.New()
	api := &processExecAPIStub{
		snap: execeval.EvalVarsSnap{EvalPtr: execroot.EvalPtr{RootPtr: execroot.RootPtr{ExecID: id}}},
	}
	h := newControllerOgen(api, testLogger())

	got, err := h.GetProcessExecution(context.Background(), ogenapi.GetProcessExecutionParams{
		ID: ogenapi.AnyIdentity(identity.ConvertToString(id)),
	})
	if err != nil {
		t.Fatalf("GetProcessExecution() error = %v", err)
	}
	if api.rootPtr.ExecID != id {
		t.Fatalf("retrieved rootPtr ID = %v, want %v", api.rootPtr.ExecID, id)
	}
	if got.ExecPtr.ExecID != ogenapi.AnyIdentity(identity.ConvertToString(id)) {
		t.Fatalf("response root ID = %q, want %q", got.ExecPtr.ExecID, identity.ConvertToString(id))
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
	if got, want := int64(api.rootPtr.ExecRN), int64(7); got != want {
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
