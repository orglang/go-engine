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

// TouchRec advances the aggregate root revision.
func (dao *execRootDaoPgx) TouchRec(ctx context.Context, conn tx.Conn, ptr execroot.RootPtr) error {
	tag, err := conn.Pgx.Exec(ctx, touchExecRoot, ptr.ExecID.String(), int64(ptr.ExecRN))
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

func (dao *execRootDaoPgx) ReplaceImports(ctx context.Context, conn tx.Conn, ptr execroot.RootPtr, specs []execroot.VarSpec) (bool, error) {
	type importRow struct {
		AliasName string
		ImporteeExecID string
	}
	rows, err := conn.Pgx.Query(ctx, selectExecImports, ptr.ExecID.String())
	if err != nil {
		return false, err
	}
	currentRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[importRow])
	if err != nil {
		return false, err
	}
	current := make(map[string]string, len(currentRows))
	for _, row := range currentRows {
		current[row.AliasName] = row.ImporteeExecID
	}

	next := make(map[string]string, len(specs))
	for _, spec := range specs {
		alias := string(spec.AliasName)
		target := spec.ExecID.String()
		if alias == "" || spec.ExecID.IsEmpty() || spec.ExecID == ptr.ExecID {
			return false, execroot.ErrInvalidImportSpec
		}
		if _, exists := next[alias]; exists {
			return false, execroot.ErrInvalidImportSpec
		}
		var targetExists struct{ Exists bool }
		if err := conn.Pgx.QueryRow(ctx, selectImportTargetExists, target).Scan(&targetExists.Exists); err != nil {
			return false, err
		}
		if !targetExists.Exists {
			return false, execroot.ErrImportTargetMissing
		}
		if existing, exists := current[alias]; exists && existing != target {
			return false, execroot.ErrImportAliasConflict
		}
		next[alias] = target
	}

	changed := len(current) != len(next)
	if !changed {
		for alias, target := range next {
			if current[alias] != target {
				changed = true
				break
			}
		}
	}
	if !changed {
		return false, nil
	}

	if _, err := conn.Pgx.Exec(ctx, deleteExecImports, ptr.ExecID.String()); err != nil {
		return false, err
	}
	for alias, target := range next {
		if _, err := conn.Pgx.Exec(ctx, insertExecImport, ptr.ExecID.String(), alias, target); err != nil {
			return false, err
		}
	}
	return true, nil
}

var _ = symbol.Zero
