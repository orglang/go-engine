package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/lib/tx"
)

type immediateTransactor struct{}

func (immediateTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

func (immediateTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type missingProgramRepo struct {
	progroot.Repo
	touchCalled bool
}

func (r *missingProgramRepo) GetRec(_ context.Context, _ tx.Conn, id identity.ADT) (progroot.RootRec, error) {
	return progroot.RootRec{}, progroot.DoesNotExist(id)
}

func (r *missingProgramRepo) TouchRef(context.Context, tx.Conn, progroot.RootRef) error {
	r.touchCalled = true
	return nil
}

func TestCreateRejectsUnknownProgramBeforeAdvancingRevision(t *testing.T) {
	progRepo := &missingProgramRepo{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := NewService(nil, progRepo, nil, immediateTransactor{}, logger)

	_, _, err := api.Create(context.Background(), progroot.RootRef{ProgID: identity.New(), ProgRN: 1}, DecSpec{})
	if !errors.Is(err, progroot.ErrDoesNotExist) {
		t.Fatalf("Create() error = %v, want %v", err, progroot.ErrDoesNotExist)
	}
	if progRepo.touchCalled {
		t.Fatal("TouchRef was called for an unknown Program")
	}
}
