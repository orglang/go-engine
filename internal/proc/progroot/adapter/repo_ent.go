package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/ent"
	progrootent "orglang/go-engine/internal/proc/ent/progroot"
)

type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

// NewDaoEnt creates a process Program root repository backed by Ent.
func NewDaoEnt(client *ent.Client, log *slog.Logger) progroot.Repo {
	name := slog.String("name", reflect.TypeFor[daoEnt]().Name())
	return &daoEnt{client: client, log: log.With(name)}
}

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, ref progroot.RootRef, progNS string) error {
	const query = `
INSERT INTO proc_prog_roots (prog_id, prog_rn, prog_ns)
VALUES ($1, $2, $3)
`
	_, err := conn.Pgx.Exec(ctx, query, ref.ProgID.String(), int64(ref.ProgRN), progNS)
	if err != nil {
		dao.log.Error("program creation failed", slog.Any("ref", ref), slog.String("progNS", progNS), slog.Any("error", err))
	}
	return err
}

func (dao *daoEnt) GetRec(ctx context.Context, conn tx.Conn, progID identity.ADT) (progroot.RootRec, error) {
	const query = `
SELECT prog_rn, prog_ns
FROM proc_prog_roots
WHERE prog_id = $1
`
	var rec progroot.RootRec
	rec.ProgRef.ProgID = progID
	var progRN int64
	var progNS string
	if err := conn.Pgx.QueryRow(ctx, query, progID.String()).Scan(&progRN, &progNS); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return progroot.RootRec{}, progroot.DoesNotExist(progID)
		}
		return progroot.RootRec{}, err
	}
	rec.ProgRef.ProgRN = seqnum.ADT(progRN)
	if progNS != "" {
		ns, err := uniqsym.ConvertFromString(progNS)
		if err != nil {
			return progroot.RootRec{}, fmt.Errorf("invalid stored program namespace: %w", err)
		}
		rec.ProgNS = ns
	}
	return rec, nil
}

func (dao *daoEnt) TouchRef(ctx context.Context, conn tx.Conn, ref progroot.RootRef) error {
	updated, err := dao.client.ProgRoot.Update().
		AddProgRn(1).
		Where(
			progrootent.ID(ref.ProgID.String()),
			progrootent.ProgRn(int64(ref.ProgRN)),
		).
		Save(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		dao.log.Error("query execution failed", slog.Any("ref", ref))
		return err
	}
	if updated == 0 {
		return fmt.Errorf("%w: %v", progroot.ErrConcurrentModification, ref)
	}
	return nil
}
