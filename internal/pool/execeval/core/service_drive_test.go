package core

import (
	"context"
	"errors"
	"testing"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type driveExecTestTransactor struct{}

func (driveExecTestTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}
func (driveExecTestTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type driveExecTestRootRepo struct {
	rec       execroot.RootRec
	added     int
	touched   int
	getErr    error
}

func (r *driveExecTestRootRepo) AddRec(_ context.Context, _ tx.Conn, rec execroot.RootRec) error {
	r.rec = rec
	r.added++
	return nil
}
func (r *driveExecTestRootRepo) GetRecByID(context.Context, tx.Conn, identity.ADT) (execroot.RootRec, error) {
	return r.rec, r.getErr
}
func (r *driveExecTestRootRepo) TouchRec(context.Context, tx.Conn, execroot.RootPtr) error {
	r.touched++
	return nil
}

func TestDriveExecCreatesRoot(t *testing.T) {
	repo := new(driveExecTestRootRepo)
	s := service{execRootRepo: repo, transactor: driveExecTestTransactor{}}

	ptr, evalIDs, err := s.DriveExec(t.Context(), execroot.RootPtr{}, ExecSpec{})
	if err != nil {
		t.Fatal(err)
	}
	if ptr.ExecID.IsEmpty() || ptr.ExecRN == 0 {
		t.Fatalf("created pointer is incomplete: %#v", ptr)
	}
	if repo.added != 1 || repo.rec.RootPtr != ptr {
		t.Fatalf("root was not persisted: %#v", repo)
	}
	if len(evalIDs) != 0 {
		t.Fatalf("unexpected Evaluation IDs: %v", evalIDs)
	}
}

func TestDriveExecEmptyCommandIsNoop(t *testing.T) {
	id := identity.New()
	current := execroot.RootPtr{ExecID: id, ExecRN: 3}
	repo := &driveExecTestRootRepo{rec: execroot.RootRec{ExecID: current.ExecID, ExecRN: current.ExecRN}}
	s := service{execRootRepo: repo, transactor: driveExecTestTransactor{}}

	got, evalIDs, err := s.DriveExec(t.Context(), current, ExecSpec{})
	if err != nil {
		t.Fatal(err)
	}
	if got != current || len(evalIDs) != 0 {
		t.Fatalf("unexpected no-op result: %#v, %v", got, evalIDs)
	}
	if repo.touched != 0 {
		t.Fatalf("no-op advanced the root revision: %d", repo.touched)
	}
}

func TestDriveExecRejectsStaleRevision(t *testing.T) {
	id := identity.New()
	repo := &driveExecTestRootRepo{rec: execroot.RootRec{ExecID: id, ExecRN: 4}}
	s := service{execRootRepo: repo, transactor: driveExecTestTransactor{}}

	_, _, err := s.DriveExec(t.Context(), execroot.RootPtr{ExecID: id, ExecRN: 3}, ExecSpec{})
	if !errors.Is(err, ErrConcurrentModification) {
		t.Fatalf("expected concurrent modification, got %v", err)
	}
	if repo.touched != 0 {
		t.Fatalf("stale command touched the root: %d", repo.touched)
	}
}

func TestDriveExecRejectsUnimplementedAggregateSections(t *testing.T) {
	repo := new(driveExecTestRootRepo)
	s := service{execRootRepo: repo, transactor: driveExecTestTransactor{}}

	_, _, err := s.DriveExec(t.Context(), execroot.RootPtr{}, ExecSpec{
		Evals: []EvalSpec{{EvalID: identity.New()}},
	})
	if !errors.Is(err, ErrDriveExecSectionsNotImplemented) {
		t.Fatalf("expected unimplemented section error, got %v", err)
	}
	if repo.added != 0 {
		t.Fatalf("unsupported request created an Execution root: %d", repo.added)
	}
}

func TestDriveExecRejectsMalformedCreatePointer(t *testing.T) {
	repo := new(driveExecTestRootRepo)
	s := service{execRootRepo: repo, transactor: driveExecTestTransactor{}}

	_, _, err := s.DriveExec(t.Context(), execroot.RootPtr{ExecRN: 1}, ExecSpec{})
	if !errors.Is(err, ErrInvalidExecutionPointer) {
		t.Fatalf("expected invalid execution pointer error, got %v", err)
	}
	if repo.added != 0 {
		t.Fatalf("malformed pointer created an Execution root: %d", repo.added)
	}
}
