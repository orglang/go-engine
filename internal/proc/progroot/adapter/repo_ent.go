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


func (dao *daoEnt) AdvanceRef(ctx context.Context, conn tx.Conn, id identity.ADT) (progroot.RootRef, error) {
	const query = `
UPDATE proc_prog_roots
SET prog_rn = prog_rn + 1
WHERE prog_id = $1
RETURNING prog_rn
`
	rows, err := conn.Pgx.Query(ctx, query, id.String())
	if err != nil {
		dao.log.Error("program revision advance failed", slog.Any("progID", id), slog.Any("error", err))
		return progroot.RootRef{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			dao.log.Error("program revision advance failed", slog.Any("progID", id), slog.Any("error", err))
			return progroot.RootRef{}, err
		}
		return progroot.RootRef{}, progroot.DoesNotExist(id)
	}

	var revision int64
	if err := rows.Scan(&revision); err != nil {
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
