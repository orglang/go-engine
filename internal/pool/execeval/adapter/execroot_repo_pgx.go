package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	execeval "orglang/go-engine/internal/pool/execeval/core"
)

type execRootDaoPgx struct{ log *slog.Logger }

func NewExecRootDaoPgx(log *slog.Logger) execroot.Repo {
	name := slog.String("name", reflect.TypeFor[execRootDaoPgx]().Name())
	return &execRootDaoPgx{log: log.With(name)}
}

func (dao *execRootDaoPgx) TouchRootPtr(ctx context.Context, conn tx.Conn, ref execroot.RootPtr) error {
	dto := execrootadapter.DataFromRootPtr(ref)
	rootPtrAttr := slog.Any("ref", ref)
	tag, err := conn.Pgx.Exec(ctx, touchExecRoot, dto.ExecID, dto.ExecRN)
	if err != nil {
		dao.log.Error("query execution failed", rootPtrAttr, slog.Any("error", err))
		return err
	}
	if tag.RowsAffected() == 0 {
		dao.log.Error("touching failed", rootPtrAttr)
		return fmt.Errorf("%w: %v", execeval.ErrConcurrentModification, ref)
	}
	dao.log.Log(ctx, lf.LevelTrace, "touching succeed", rootPtrAttr)
	return nil
}
