package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/seqnum"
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

func (dao *daoEnt) AddRef(ctx context.Context, conn tx.Conn, ref progroot.RootRef) error {
	err := dao.client.ProgRoot.Create().
		SetID(ref.ProgID.String()).
		SetProgRn(int64(ref.ProgRN)).
		Exec(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		dao.log.Error("query execution failed", slog.Any("ref", ref))
		return err
	}
	return nil
}

func (dao *daoEnt) AddProviderBinding(ctx context.Context, conn tx.Conn, qn uniqsym.ADT, ref progroot.RootRef) error {
	const query = `
INSERT INTO proc_prog_binds (prog_qn, prog_id, kind)
VALUES ($1, $2, 0)
`
	_, err := conn.Pgx.Exec(ctx, query, uniqsym.ConvertToString(qn), ref.ProgID.String())
	if err != nil {
		dao.log.Error("provider binding insertion failed", slog.Any("qn", qn), slog.Any("ref", ref), slog.Any("error", err))
	}
	return err
}


func (dao *daoEnt) AdvanceRef(ctx context.Context, conn tx.Conn, id identity.ADT) (progroot.RootRef, error) {
	const query = `
UPDATE proc_prog_roots
SET prog_rn = prog_rn + 1
WHERE prog_id = $1
RETURNING prog_rn
`
	var revision int64
	if err := conn.Pgx.QueryRow(ctx, query, id.String()).Scan(&revision); err != nil {
		dao.log.Error("program revision advance failed", slog.Any("progID", id), slog.Any("error", err))
		return progroot.RootRef{}, err
	}
	return progroot.RootRef{ProgID: id, ProgRN: seqnum.ADT(revision)}, nil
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
		return fmt.Errorf("concurrent modification: %v", ref)
	}
	return nil
}
