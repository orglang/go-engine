package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termsigadapter "orglang/go-engine/internal/adt/termsig/adapter"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/ent"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func NewDaoEnt(client *ent.Client, log *slog.Logger) termdec.Repo {
	return &daoEnt{client: client, log: log}
}

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec termdec.DecRec, sig termsig.SigRec) error {
	key, _, err := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
	if err != nil {
		return err
	}
	if rec.SigCK != key {
		return errors.New("declaration signature key mismatch")
	}
	if err := termsigadapter.Insert(ctx, conn, termsigadapter.ProcTable, rec.SigCK, sig); err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO proc_desc_terms (term_id,desc_id,sig_ck) VALUES ($1,$2,$3)`, rec.TermID.String(), rec.DescRef.DescID.String(), int64(rec.SigCK))
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO proc_desc_binds (desc_qn,desc_id,kind) VALUES ($1,$2,2)`, uniqsym.ConvertToString(rec.TermQN), rec.TermID.String())
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "term declaration insertion succeeded", slog.Any("termID", rec.TermID), slog.Any("sigCK", rec.SigCK))
	return nil
}
func (dao *daoEnt) GetSnap(ctx context.Context, conn tx.Conn, id identity.ADT) (termdec.DecSnap, error) {
	rows, err := conn.Pgx.Query(ctx, selectByID, id.String())
	if err != nil {
		return termdec.DecSnap{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DecRec])
	if err != nil {
		return termdec.DecSnap{}, err
	}
	sig, err := dao.GetSigByCK(ctx, conn, contkey.ADT(dto.SigCK))
	if err != nil {
		return termdec.DecSnap{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return termdec.DecSnap{}, err
	}
	termID, err := identity.ConvertFromString(dto.TermID)
	if err != nil {
		return termdec.DecSnap{}, err
	}
	return termdec.DecSnap{TermID: termID, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, LiabVar: sig.ContExpr, AssetVars: sig.ValExprs}, nil
}
func (dao *daoEnt) SelectEnv(ctx context.Context, conn tx.Conn, ids []identity.ADT) (map[identity.ADT]termdec.DecRec, error) {
	recs, err := dao.GetRecs(ctx, conn, ids)
	if err != nil {
		return nil, err
	}
	env := make(map[identity.ADT]termdec.DecRec, len(recs))
	for _, rec := range recs {
		env[rec.TermID] = rec
	}
	return env, nil
}
func (dao *daoEnt) GetRecs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]termdec.DecRec, error) {
	recs := make([]termdec.DecRec, 0, len(ids))
	for _, id := range ids {
		if id.IsEmpty() {
			return nil, identity.ErrEmpty
		}
		rows, err := conn.Pgx.Query(ctx, selectByID, id.String())
		if err != nil {
			return nil, err
		}
		dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DecRec])
		rows.Close()
		if err != nil {
			return nil, err
		}
		termID, err := identity.ConvertFromString(dto.TermID)
		if err != nil {
			return nil, err
		}
		descID, err := identity.ConvertFromString(dto.DescID)
		if err != nil {
			return nil, err
		}
		recs = append(recs, termdec.DecRec{TermID: termID, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, SigCK: contkey.ADT(dto.SigCK)})
	}
	return recs, nil
}
func (dao *daoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	return termsigadapter.Select(ctx, conn, termsigadapter.ProcTable, key)
}
func (dao *daoEnt) GetQNByID(ctx context.Context, conn tx.Conn, id identity.ADT) (uniqsym.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT desc_qn FROM proc_desc_binds WHERE desc_id=$1`, id.String())
	if err != nil {
		return uniqsym.ADT{}, err
	}
	defer rows.Close()
	qn, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[string])
	if err != nil {
		return uniqsym.ADT{}, err
	}
	return uniqsym.ConvertFromString(qn)
}
func (dao *daoEnt) GetIDs(ctx context.Context, conn tx.Conn) ([]identity.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT term_id FROM proc_desc_terms`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	ids := make([]identity.ADT, len(values))
	for i, v := range values {
		ids[i], err = identity.ConvertFromString(v)
		if err != nil {
			return nil, err
		}
	}
	return ids, nil
}

const selectByID = `SELECT d.term_id,d.desc_id,r.desc_rn,d.sig_ck FROM proc_desc_terms d JOIN proc_desc_roots r ON r.desc_id=d.desc_id WHERE d.term_id=$1`

func classifyPGError(err error, alreadyExists error) (bool, error) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false, err
	}
	if pgErr.Code == "23505" {
		return true, fmt.Errorf("%w: %s", alreadyExists, pgErr.ConstraintName)
	}
	return false, err
}

var _ termdec.Repo = (*daoEnt)(nil)
