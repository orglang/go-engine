package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/descroot"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/ent"
	descriptionrootent "orglang/go-engine/internal/proc/ent/descriptionroot"
)

type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

// NewDaoEnt creates a process Description root repository backed by Ent.
func NewDaoEnt(client *ent.Client, log *slog.Logger) descroot.Repo {
	name := slog.String("name", reflect.TypeFor[daoEnt]().Name())
	return &daoEnt{client: client, log: log.With(name)}
}

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec descroot.RootRec) error {
	_, err := dao.client.DescRoot.Create().
		SetID(rec.DescRef.DescID.String()).
		SetDescRn(int64(rec.DescRef.DescRN)).
		SetDescNs(uniqsym.ConvertToString(rec.DescNS)).
		Save(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		dao.log.Error("description creation failed", slog.Any("rec", rec), slog.Any("error", err))
	}
	return err
}

func (dao *daoEnt) GetRec(ctx context.Context, conn tx.Conn, descID identity.ADT) (descroot.RootRec, error) {
	entity, err := dao.client.DescRoot.Query().
		Where(descriptionrootent.ID(descID.String())).
		Only(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		if ent.IsNotFound(err) {
			return descroot.RootRec{}, descroot.DoesNotExist(descID)
		}
		return descroot.RootRec{}, err
	}
	descNS, err := uniqsym.ConvertFromString(entity.DescNs)
	if err != nil {
		return descroot.RootRec{}, fmt.Errorf("invalid stored description namespace: %w", err)
	}
	return descroot.RootRec{
		DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(entity.DescRn)},
		DescNS:  descNS,
	}, nil
}

func (dao *daoEnt) TouchRef(ctx context.Context, conn tx.Conn, ref descroot.RootRef) error {
	updated, err := dao.client.DescRoot.Update().
		AddDescRn(1).
		Where(
			descriptionrootent.ID(ref.DescID.String()),
			descriptionrootent.DescRn(int64(ref.DescRN)),
		).
		Save(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		dao.log.Error("query execution failed", slog.Any("ref", ref))
		return err
	}
	if updated == 0 {
		return fmt.Errorf("%w: %v", descroot.ErrConcurrentModification, ref)
	}
	return nil
}
