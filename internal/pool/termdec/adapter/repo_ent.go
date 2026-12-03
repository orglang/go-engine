package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/pool/ent"
	termdec "orglang/go-engine/internal/pool/termdec/core"
)

type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func NewDaoEnt(client *ent.Client, log *slog.Logger) termdec.Repo {
	name := slog.String("name", reflect.TypeFor[daoEnt]().Name())
	return &daoEnt{client: client, log: log.With(name)}
}
func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec termdec.DecRec, sig termsig.SigRec) error {
	key, _, err := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
	if err != nil {
		return err
	}
	if rec.SigCK != key {
		return errors.New("declaration signature key mismatch")
	}
	if err := insertTermSig(ctx, conn, rec.SigCK, sig); err != nil {
		return err
	}
	_, err := conn.Pgx.Exec(ctx, `INSERT INTO pool_term_decs (term_id,desc_id,sig_ck) VALUES ($1,$2,$3)`, rec.TermID.String(), rec.DescRef.DescID.String(), int64(rec.SigCK))
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO pool_desc_binds (desc_qn,desc_id,kind) VALUES ($1,$2,2)`, uniqsym.ConvertToString(rec.TermQN), rec.TermID.String())
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "declaration insertion succeeded", slog.Any("termID", rec.TermID), slog.Any("sigCK", rec.SigCK))
	return nil
}
func (dao *daoEnt) GetRecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (termdec.DecRec, error) {
	const query = `SELECT d.term_id,d.desc_id,r.desc_rn,d.sig_ck FROM pool_term_decs d JOIN pool_desc_roots r ON r.desc_id=d.desc_id JOIN pool_desc_binds b ON b.desc_id=d.term_id WHERE b.desc_qn=$1`
	rows, err := conn.Pgx.Query(ctx, query, uniqsym.ConvertToString(qn))
	if err != nil {
		return termdec.DecRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DecRec])
	if err != nil {
		return termdec.DecRec{}, err
	}
	termID, err := identity.ConvertFromString(dto.TermID)
	if err != nil {
		return termdec.DecRec{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return termdec.DecRec{}, err
	}
	return termdec.DecRec{TermQN: qn, TermID: termID, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, SigCK: contkey.ADT(dto.SigCK)}, nil
}
func (dao *daoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	return selectTermSig(ctx, conn, int64(key))
}
func (dao *daoEnt) GetQNByID(ctx context.Context, conn tx.Conn, id identity.ADT) (uniqsym.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT desc_qn FROM pool_desc_binds WHERE desc_id=$1`, id.String())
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

var _ termdec.Repo = (*daoEnt)(nil)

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
