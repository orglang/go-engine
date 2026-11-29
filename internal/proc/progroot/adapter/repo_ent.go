package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	"orglang/go-engine/internal/adt/progroot"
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

func (dao *daoEnt) AddRef(ctx context.Context, conn tx.Conn, ref progroot.RootRef, providerTypeQN uniqsym.ADT) error {
	const query = `
INSERT INTO proc_prog_roots (prog_id, prog_rn, provider_type_qn)
VALUES ($1, $2, $3)
`
	_, err := conn.Pgx.Exec(ctx, query, ref.ProgID.String(), int64(ref.ProgRN), uniqsym.ConvertToString(providerTypeQN))
	if err != nil {
		dao.log.Error("program creation failed", slog.Any("ref", ref), slog.Any("providerTypeQN", providerTypeQN), slog.Any("error", err))
	}
	return err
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
