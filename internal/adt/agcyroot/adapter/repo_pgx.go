package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	agcyroot "orglang/go-engine/internal/adt/agcyroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
)

const agencyNameIndex = "agcy_roots_agcy_sn_lower_idx"

type daoPgx struct {
	log *slog.Logger
}

// NewDaoPgx creates an Agency repository backed directly by pgx.
func NewDaoPgx(log *slog.Logger) agcyroot.Repo {
	if log == nil {
		log = slog.Default()
	}
	return &daoPgx{log: log.With(slog.String("name", "daoPgx"))}
}

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec agcyroot.RootRec) error {
	_, err := conn.Pgx.Exec(ctx, insertRootRecQuery,
		rec.AgcyPtr.AgcyID.String(),
		int64(rec.AgcyPtr.AgcyRN),
		symbol.ConvertToString(rec.AgcySN),
	)
	if err != nil {
		if isAgencyNameConflict(err) {
			return agcyroot.AlreadyExists(rec.AgcySN)
		}
		dao.log.Error("Agency creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoPgx) GetRecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (agcyroot.RootRec, error) {
	row, err := db.QueryOne[rootRow](ctx, conn, selectRootRecQuery, id.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return agcyroot.RootRec{}, agcyroot.DoesNotExist(id.String())
		}
		return agcyroot.RootRec{}, err
	}
	return row.ToRec()
}

func (dao *daoPgx) GetRecBySN(ctx context.Context, conn tx.Conn, name symbol.ADT) (agcyroot.RootRec, error) {
	row, err := db.QueryOne[rootRow](ctx, conn, selectRootRecBySNQuery, symbol.ConvertToString(name))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return agcyroot.RootRec{}, agcyroot.DoesNotExist(symbol.ConvertToString(name))
		}
		return agcyroot.RootRec{}, err
	}
	return row.ToRec()
}

func (dao *daoPgx) TouchRec(ctx context.Context, conn tx.Conn, ptr agcyroot.RootPtr) error {
	tag, err := conn.Pgx.Exec(ctx, touchRootRecQuery, ptr.AgcyID.String(), int64(ptr.AgcyRN))
	if err != nil {
		dao.log.Error("Agency revision update failed", slog.Any("rootPtr", ptr), slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %v", agcyroot.ErrConcurrentModification, ptr)
	}
	return nil
}

func (dao *daoPgx) UpdateSN(ctx context.Context, conn tx.Conn, id identity.ADT, name symbol.ADT) error {
	tag, err := conn.Pgx.Exec(ctx, updateRootSNQuery, id.String(), symbol.ConvertToString(name))
	if err != nil {
		if isAgencyNameConflict(err) {
			return agcyroot.AlreadyExists(name)
		}
		dao.log.Error("Agency symbolic name update failed", slog.Any("agencyID", id), slog.Any("name", name), slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", agcyroot.ErrDoesNotExist, id.String())
	}
	return nil
}

func isAgencyNameConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == agencyNameIndex
}
