package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/progroot"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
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

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec progroot.RootRec) error {
	_, err := dao.client.ProgRoot.Create().
		SetID(rec.ProgRef.ProgID.String()).
		SetProgRn(int64(rec.ProgRef.ProgRN)).
		SetProgNs(uniqsym.ConvertToString(rec.ProgNS)).
		Save(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		dao.log.Error("program creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoEnt) GetRec(ctx context.Context, conn tx.Conn, progID identity.ADT) (progroot.RootRec, error) {
	entity, err := dao.client.ProgRoot.Query().
		Where(progrootent.ID(progID.String())).
		Only(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		if ent.IsNotFound(err) {
			return progroot.RootRec{}, progroot.DoesNotExist(progID)
		}
		return progroot.RootRec{}, err
	}
	progNS, err := uniqsym.ConvertFromString(entity.ProgNs)
	if err != nil {
		return progroot.RootRec{}, fmt.Errorf("invalid stored program namespace: %w", err)
	}
	return progroot.RootRec{
		ProgRef: progroot.RootRef{ProgID: progID, ProgRN: seqnum.ADT(entity.ProgRn)},
		ProgNS:  progNS,
	}, nil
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
