package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

type immediateTransactor struct{}

func (immediateTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

func (immediateTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type missingDescriptionRepo struct {
	descroot.Repo
	touchCalled bool
}

func (r *missingDescriptionRepo) GetRec(_ context.Context, _ tx.Conn, id identity.ADT) (descroot.RootRec, error) {
	return descroot.RootRec{}, descroot.DoesNotExist(id)
}

func (r *missingDescriptionRepo) TouchRef(context.Context, tx.Conn, descroot.RootRef) error {
	r.touchCalled = true
	return nil
}

func TestCreateRejectsUnknownDescriptionBeforeAdvancingRevision(t *testing.T) {
	descRepo := &missingDescriptionRepo{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := NewService(nil, descRepo, nil, immediateTransactor{}, logger)

	_, _, err := api.Create(context.Background(), descroot.RootRef{DescID: identity.New(), DescRN: 1}, termsig.SigSpec{})
	if !errors.Is(err, descroot.ErrDoesNotExist) {
		t.Fatalf("Create() error = %v, want %v", err, descroot.ErrDoesNotExist)
	}
	if descRepo.touchCalled {
		t.Fatal("TouchRef was called for an unknown Description")
	}
}
