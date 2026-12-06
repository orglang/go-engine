package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/adt/descimp"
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

// NewImportDaoPgx creates a Description import repository backed directly by pgx.
func NewImportDaoPgx(log *slog.Logger) descimp.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec descroot.RootRec) error {
	_, err := conn.Pgx.Exec(ctx, insertRootRecQuery,
		rec.DescRef.DescID.String(),
		int64(rec.DescRef.DescRN),
	)
	if err == nil {
		_, err = conn.Pgx.Exec(ctx, insertRootBindQuery, uniqsym.ConvertToString(rec.DescNS), rec.DescRef.DescID.String())
	}
	if err != nil {
		dao.log.Error("description creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoPgx) GetRec(ctx context.Context, conn tx.Conn, descID identity.ADT) (descroot.RootRec, error) {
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
		DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(stored.DescRn)},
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
		DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(stored.DescRn)},
		DescNS:  descNS,
	}, nil
}

func (dao *daoPgx) AddImportRec(ctx context.Context, conn tx.Conn, rec descimp.Rec) error {
	_, err := conn.Pgx.Exec(ctx, insertImportBindQuery,
		uniqsym.ConvertToString(rec.AliasQN),
		rec.ImportID.String(),
	)
	if err == nil {
		_, err = conn.Pgx.Exec(ctx, insertImportRecQuery,
			rec.ImportID.String(),
			rec.RootRef.DescID.String(),
			rec.DescRef.DescID.String(),
			int64(rec.DescRef.DescRN),
		)
	}
	if err != nil {
		dao.log.Error("description import creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoPgx) GetImportRecByAliasQN(ctx context.Context, conn tx.Conn, aliasQN uniqsym.ADT) (descimp.Rec, error) {
	stored, err := db.QueryOne[struct {
		ImporterDescID string
		ImporterDescRn int64
		ImportID       string
		ImporteeDescID string
		ImporteeDescRn int64
	}](ctx, conn, selectImportRecByAliasQNQuery, uniqsym.ConvertToString(aliasQN))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descimp.Rec{}, fmt.Errorf("%w: %s", descimp.ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
		}
		return descimp.Rec{}, err
	}
	importID, err := identity.ConvertFromString(stored.ImportID)
	if err != nil {
		return descimp.Rec{}, fmt.Errorf("invalid stored import identity: %w", err)
	}
	importeeDescID, err := identity.ConvertFromString(stored.ImporteeDescID)
	if err != nil {
		return descimp.Rec{}, fmt.Errorf("invalid stored imported Description identity: %w", err)
	}
	importerDescID, err := identity.ConvertFromString(stored.ImporterDescID)
	if err != nil {
		return descimp.Rec{}, fmt.Errorf("invalid importing Description identity: %w", err)
	}
	return descimp.Rec{
		ImportRef: descimp.ImportRef{
			RootRef:  descroot.RootRef{DescID: importerDescID, DescRN: seqnum.ADT(stored.ImporterDescRn)},
			ImportID: importID,
		},
		DescRef: descroot.RootRef{DescID: importeeDescID, DescRN: seqnum.ADT(stored.ImporteeDescRn)},
		AliasQN: aliasQN,
	}, nil
}

func (dao *daoPgx) TouchRef(ctx context.Context, conn tx.Conn, ref descroot.RootRef) error {
	tag, err := conn.Pgx.Exec(ctx, touchRootRefQuery, ref.DescID.String(), int64(ref.DescRN))
	if err != nil {
		dao.log.Error("query execution failed", slog.Any("ref", ref), slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %v", descroot.ErrConcurrentModification, ref)
	}
	return nil
}
