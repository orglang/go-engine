package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
)

type importDaoPgx struct {
	log *slog.Logger
}

// NewDaoPgx creates a process Description import repository backed directly by pgx.
func NewDaoPgx(log *slog.Logger) descimp.Repo {
	name := slog.String("name", reflect.TypeFor[importDaoPgx]().Name())
	return &importDaoPgx{log: log.With(name)}
}

func (dao *importDaoPgx) AddVarRec(ctx context.Context, conn tx.Conn, rec descimp.VarRec) error {
	if err := dao.insertVarRec(ctx, conn, rec); err != nil {
		dao.log.Error("description import creation failed", slog.Any("rec", rec), slog.Any("error", err))
		return err
	}
	return nil
}

func (dao *importDaoPgx) insertVarRec(ctx context.Context, conn tx.Conn, rec descimp.VarRec) error {
	_, err := conn.Pgx.Exec(ctx, insertImportBindQuery, uniqsym.ConvertToString(rec.AliasQN), rec.ImportID.String())
	if err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, insertVarRecQuery, rec.ImportID.String(), rec.ImporterPtr.DescID.String(), rec.ImporteePtr.DescID.String(), int64(0))
	return err
}

func (dao *importDaoPgx) GetVarRecByAliasQN(ctx context.Context, conn tx.Conn, aliasQN uniqsym.ADT) (descimp.VarRec, error) {
	stored, err := db.QueryOne[importRow](ctx, conn, selectVarRecByAliasQNQuery, uniqsym.ConvertToString(aliasQN))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descimp.VarRec{}, fmt.Errorf("%w: %s", descimp.ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
		}
		return descimp.VarRec{}, err
	}
	return convertVarRecRow(stored, aliasQN)
}

func convertVarRecRow(stored importRow, aliasQN uniqsym.ADT) (descimp.VarRec, error) {
	importID, err := identity.ConvertFromString(stored.ImportID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid stored import identity: %w", err)
	}
	importeeDescID, err := identity.ConvertFromString(stored.ImporteeDescID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid stored imported Description identity: %w", err)
	}
	importerDescID, err := identity.ConvertFromString(stored.ImporterDescID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid importing Description identity: %w", err)
	}
	importeeNS, err := uniqsym.ConvertFromString(stored.ImporteeDescNS)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid stored imported Description namespace: %w", err)
	}
	return descimp.VarRec{
		ImportID:    importID,
		ImporterPtr: descroot.RootPtr{DescID: importerDescID, DescRN: seqnum.ADT(stored.ImporterDescRN)},
		ImporteePtr: descroot.RootPtr{DescID: importeeDescID, DescRN: seqnum.ADT(stored.ImporteeDescRN)},
		DescNS:      importeeNS,
		AliasQN:     aliasQN,
	}, nil
}

func (dao *importDaoPgx) GetImporteeRootRecByAliasQN(ctx context.Context, conn tx.Conn, aliasQN uniqsym.ADT) (descroot.RootRec, error) {
	stored, err := db.QueryOne[importeeRootRow](ctx, conn, selectImporteeRootRecByAliasQNQuery, uniqsym.ConvertToString(aliasQN))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descroot.RootRec{}, fmt.Errorf("%w: %s", descimp.ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
		}
		return descroot.RootRec{}, err
	}
	descID, err := identity.ConvertFromString(stored.DescID)
	if err != nil {
		return descroot.RootRec{}, fmt.Errorf("invalid stored imported Description identity: %w", err)
	}
	descNS, err := uniqsym.ConvertFromString(stored.DescNS)
	if err != nil {
		return descroot.RootRec{}, fmt.Errorf("invalid stored imported Description namespace: %w", err)
	}
	return descroot.RootRec{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(stored.DescRN)},
		DescNS:  descNS,
	}, nil
}
