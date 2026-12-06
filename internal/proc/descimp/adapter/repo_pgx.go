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

func (dao *importDaoPgx) AddImportRec(ctx context.Context, conn tx.Conn, rec descimp.ImportRec) error {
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

func (dao *importDaoPgx) GetImportRecByAliasQN(ctx context.Context, conn tx.Conn, aliasQN uniqsym.ADT) (descimp.ImportRec, error) {
	stored, err := db.QueryOne[struct {
		ImporterDescID string
		ImporterDescRn int64
		ImportID       string
		ImporteeDescID string
		ImporteeDescRn int64
	}](ctx, conn, selectImportRecByAliasQNQuery, uniqsym.ConvertToString(aliasQN))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descimp.ImportRec{}, fmt.Errorf("%w: %s", descimp.ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
		}
		return descimp.ImportRec{}, err
	}
	importID, err := identity.ConvertFromString(stored.ImportID)
	if err != nil {
		return descimp.ImportRec{}, fmt.Errorf("invalid stored import identity: %w", err)
	}
	importeeDescID, err := identity.ConvertFromString(stored.ImporteeDescID)
	if err != nil {
		return descimp.ImportRec{}, fmt.Errorf("invalid stored imported Description identity: %w", err)
	}
	importerDescID, err := identity.ConvertFromString(stored.ImporterDescID)
	if err != nil {
		return descimp.ImportRec{}, fmt.Errorf("invalid importing Description identity: %w", err)
	}
	return descimp.ImportRec{
		ImportRef: descimp.ImportRef{
			RootRef:  descroot.RootRef{DescID: importerDescID, DescRN: seqnum.ADT(stored.ImporterDescRn)},
			ImportID: importID,
		},
		DescRef: descroot.RootRef{DescID: importeeDescID, DescRN: seqnum.ADT(stored.ImporteeDescRn)},
		AliasQN: aliasQN,
	}, nil
}
