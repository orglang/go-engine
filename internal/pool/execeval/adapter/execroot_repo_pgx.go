package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	execeval "orglang/go-engine/internal/pool/execeval/core"
)

type execRootDaoPgx struct{ log *slog.Logger }

func NewExecRootDaoPgx(log *slog.Logger) execroot.Repo {
	name := slog.String("name", reflect.TypeFor[execRootDaoPgx]().Name())
	return &execRootDaoPgx{log: log.With(name)}
}

func (dao *execRootDaoPgx) AddRec(ctx context.Context, conn tx.Conn, rec execroot.RootRec) error {
	_, err := conn.Pgx.Exec(ctx, insertExecRoot, rec.ExecID.String(), int64(rec.ExecRN))
	if err != nil {
		dao.log.Error("execution root creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *execRootDaoPgx) GetRecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (execroot.RootRec, error) {
	row, err := db.QueryOne[struct{ ExecRN int64 }](ctx, conn, selectExecRootByID, id.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return execroot.RootRec{}, execeval.ErrExecutionMissing
		}
		return execroot.RootRec{}, err
	}
	return execroot.RootRec{RootPtr: execroot.RootPtr{ExecID: id, ExecRN: seqnum.ADT(row.ExecRN)}}, nil
}

func (dao *execRootDaoPgx) TouchRec(ctx context.Context, conn tx.Conn, ptr execroot.RootPtr) error {
	tag, err := conn.Pgx.Exec(ctx, touchExecRootRec, ptr.ExecID.String(), int64(ptr.ExecRN))
	if err != nil {
		dao.log.Error("execution root revision update failed", slog.Any("rootPtr", ptr), slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %v", execeval.ErrConcurrentModification, ptr)
	}
	dao.log.Log(ctx, lf.LevelTrace, "execution root revision updated", slog.Any("rootPtr", ptr))
	return nil
}

// TouchRootPtr preserves the previous Evaluation-backed OCC path until callers migrate.
func (dao *execRootDaoPgx) TouchRootPtr(ctx context.Context, conn tx.Conn, ptr execroot.RootPtr) error {
	tag, err := conn.Pgx.Exec(ctx, touchExecRoot, ptr.ExecID.String(), int64(ptr.ExecRN))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %v", execeval.ErrConcurrentModification, ptr)
	}
	return nil
}
