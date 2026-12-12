package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
)

type daoPgx struct {
	log *slog.Logger
}

// NewDaoPgx creates a process Description root repository backed directly by pgx.
func NewDaoPgx(log *slog.Logger) descroot.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec descroot.RootRec) error {
	_, err := conn.Pgx.Exec(ctx, insertRootRecQuery,
		rec.RootPtr.DescID.String(),
		int64(rec.RootPtr.DescRN),
	)
	if err == nil {
		_, err = conn.Pgx.Exec(ctx, insertRootBindQuery, uniqsym.ConvertToString(rec.DescNS), rec.RootPtr.DescID.String())
	}
	if err != nil {
		dao.log.Error("description creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoPgx) GetRecByID(ctx context.Context, conn tx.Conn, descID identity.ADT) (descroot.RootRec, error) {
	stored, err := db.QueryOne[struct {
		DescRn int64
		DescNs string
	}](ctx, conn, selectRootRecQuery, descID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descroot.RootRec{}, descroot.DoesNotExist(descID)
		}
		return descroot.RootRec{}, err
	}
	descNS, err := uniqsym.ConvertFromString(stored.DescNs)
	if err != nil {
		return descroot.RootRec{}, fmt.Errorf("invalid stored description namespace: %w", err)
	}
	return descroot.RootRec{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(stored.DescRn)},
		DescNS:  descNS,
	}, nil
}

func (dao *daoPgx) GetRecByNS(ctx context.Context, conn tx.Conn, descNS uniqsym.ADT) (descroot.RootRec, error) {
	stored, err := db.QueryOne[struct {
		DescID string
		DescRn int64
	}](ctx, conn, selectRootRecByNSQuery, uniqsym.ConvertToString(descNS))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descroot.RootRec{}, fmt.Errorf("%w: namespace %s", descroot.ErrDoesNotExist, uniqsym.ConvertToString(descNS))
		}
		return descroot.RootRec{}, err
	}
	descID, err := identity.ConvertFromString(stored.DescID)
	if err != nil {
		return descroot.RootRec{}, fmt.Errorf("invalid stored description identity: %w", err)
	}
	return descroot.RootRec{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(stored.DescRn)},
		DescNS:  descNS,
	}, nil
}

func (dao *daoPgx) TouchRec(ctx context.Context, conn tx.Conn, rootPtr descroot.RootPtr) error {
	tag, err := conn.Pgx.Exec(ctx, touchRootRefQuery, rootPtr.DescID.String(), int64(rootPtr.DescRN))
	if err != nil {
		dao.log.Error("query execution failed", slog.Any("rootPtr", rootPtr), slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %v", descroot.ErrConcurrentModification, rootPtr)
	}
	return nil
}
