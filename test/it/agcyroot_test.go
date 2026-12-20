package it

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	agcyadapter "orglang/go-engine/internal/adt/agcyroot/adapter"
	agcyroot "orglang/go-engine/internal/adt/agcyroot/core"
	"orglang/go-engine/internal/adt/symbol"
	txlib "orglang/go-engine/internal/lib/tx"
)

type agencyTestTransactor struct {
	pool *pgxpool.Pool
}

func (transactor agencyTestTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, txlib.Conn) error) error {
	tx, err := transactor.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(ctx, txlib.Conn{Pgx: tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (transactor agencyTestTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, txlib.Conn) error) error {
	return fn(ctx, txlib.Conn{Pgx: transactor.pool})
}

var _ txlib.Transactor = agencyTestTransactor{}

func TestIntegrationAgencyAggregate(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	pool, err := openPool(t.Context(), h.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	repo := agcyadapter.NewDaoPgx(nil)
	service := agcyroot.NewService(agcyroot.ServiceDeps{
		RootRepo:   repo,
		Transactor: agencyTestTransactor{pool: pool},
	})
	name := symbol.ADT("agency_" + xid.New().String())

	created, err := service.EditAgcy(t.Context(),
		agcyroot.RootRef{AgcySN: name},
		agcyroot.RootSpec{AgcySN: name},
	)
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(created.AgcyRN))

	loaded, err := service.RetrieveAgcy(t.Context(), agcyroot.RootRef{
		AgcySN: symbol.ADT(strings.ToUpper(string(name))),
		AgcyRN: created.AgcyRN,
	})
	require.NoError(t, err)
	require.Equal(t, name, loaded.AgcySN)

	renamedName := symbol.ADT(strings.ToUpper(string(name)))
	renamed, err := service.EditAgcy(t.Context(),
		agcyroot.RootRef{AgcySN: name, AgcyRN: created.AgcyRN},
		agcyroot.RootSpec{AgcySN: renamedName},
	)
	require.NoError(t, err)
	require.Equal(t, int64(2), int64(renamed.AgcyRN))

	_, err = service.RetrieveAgcy(t.Context(), agcyroot.RootRef{
		AgcySN: renamedName,
		AgcyRN: created.AgcyRN,
	})
	require.ErrorIs(t, err, agcyroot.ErrConcurrentModification)

	_, err = service.EditAgcy(t.Context(),
		agcyroot.RootRef{AgcySN: symbol.ADT(strings.ToLower(string(name)))},
		agcyroot.RootSpec{AgcySN: symbol.ADT(strings.ToLower(string(name)))},
	)
	require.ErrorIs(t, err, agcyroot.ErrAlreadyExists)

	// Verify that the PostgreSQL expression index, not only the service's
	// preflight lookup, rejects a case-insensitive duplicate.
	err = agencyTestTransactor{pool: pool}.ExplicitTx(t.Context(), func(ctx context.Context, conn txlib.Conn) error {
		return repo.AddRec(ctx, conn, agcyroot.RootRec{
			AgcyPtr: agcyroot.New(),
			AgcySN:  symbol.ADT(strings.ToLower(string(name))),
		})
	})
	require.True(t, errors.Is(err, agcyroot.ErrAlreadyExists), "expected duplicate-name error, got %v", err)
}
