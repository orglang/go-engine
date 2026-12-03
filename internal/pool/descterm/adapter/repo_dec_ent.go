package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

type decDTO struct {
	TermID string `db:"term_id"`
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	SigCK  int64  `db:"sig_ck"`
}

func (r *repoEnt) AddDec(ctx context.Context, conn tx.Conn, rec descterm.DecRec) error {
	_, err := conn.Pgx.Exec(ctx, `INSERT INTO pool_desc_terms (term_id, desc_id, sig_ck) VALUES ($1, $2, $3)`, rec.TermID.String(), rec.DescRef.DescID.String(), int64(rec.SigCK))
	if err != nil {
		return classifyPGError(err, descterm.ErrAlreadyExists)
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO pool_desc_binds (desc_qn, desc_id, kind) VALUES ($1, $2, 2)`, uniqsym.ConvertToString(rec.TermQN), rec.TermID.String())
	if err != nil {
		return classifyPGError(err, descterm.ErrAlreadyExists)
	}
	return nil
}

func (r *repoEnt) GetDecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (descterm.DecRec, error) {
	if id.IsEmpty() {
		return descterm.DecRec{}, identity.ErrEmpty
	}
	const query = `SELECT d.term_id, d.desc_id, r.desc_rn, d.sig_ck
FROM pool_desc_terms AS d
JOIN pool_desc_roots AS r ON r.desc_id = d.desc_id
WHERE d.term_id = $1`
	rows, err := conn.Pgx.Query(ctx, query, id.String())
	if err != nil {
		return descterm.DecRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[decDTO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DecRec{}, descterm.ErrTermMissing(id)
		}
		return descterm.DecRec{}, err
	}
	return decFromDTO(dto)
}

func (r *repoEnt) GetDecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.DecRec, error) {
	const query = `SELECT d.term_id, d.desc_id, r.desc_rn, d.sig_ck
FROM pool_desc_binds AS b
JOIN pool_desc_terms AS d ON d.term_id = b.desc_id
JOIN pool_desc_roots AS r ON r.desc_id = d.desc_id
WHERE b.desc_qn = $1 AND b.kind = 2`
	rows, err := conn.Pgx.Query(ctx, query, uniqsym.ConvertToString(qn))
	if err != nil {
		return descterm.DecRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[decDTO])
	if err != nil {
		return descterm.DecRec{}, err
	}
	rec, err := decFromDTO(dto)
	rec.TermQN = qn
	return rec, err
}

func (r *repoEnt) GetDecsByIDs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]descterm.DecRec, error) {
	recs := make([]descterm.DecRec, 0, len(ids))
	for _, id := range ids {
		rec, err := r.GetDecByID(ctx, conn, id)
		if err != nil {
			return nil, err
		}
		qn, err := r.GetTermQNByID(ctx, conn, id)
		if err != nil {
			return nil, err
		}
		rec.TermQN = qn
		recs = append(recs, rec)
	}
	return recs, nil
}

func (r *repoEnt) GetDecIDs(ctx context.Context, conn tx.Conn) ([]identity.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT term_id FROM pool_desc_terms ORDER BY term_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	ids := make([]identity.ADT, len(values))
	for i, value := range values {
		ids[i], err = identity.ConvertFromString(value)
		if err != nil {
			return nil, err
		}
	}
	return ids, nil
}

func (r *repoEnt) GetTermQNByID(ctx context.Context, conn tx.Conn, id identity.ADT) (uniqsym.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT desc_qn FROM pool_desc_binds WHERE desc_id = $1 AND kind = 2`, id.String())
	if err != nil {
		return uniqsym.ADT{}, err
	}
	defer rows.Close()
	value, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[string])
	if err != nil {
		return uniqsym.ADT{}, err
	}
	return uniqsym.ConvertFromString(value)
}

func decFromDTO(dto decDTO) (descterm.DecRec, error) {
	id, err := identity.ConvertFromString(dto.TermID)
	if err != nil {
		return descterm.DecRec{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return descterm.DecRec{}, err
	}
	key, err := contkey.ConvertFromInt(dto.SigCK)
	if err != nil {
		return descterm.DecRec{}, err
	}
	return descterm.DecRec{TermID: id, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, SigCK: key}, nil
}

func classifyPGError(err error, target error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: %s", target, pgErr.ConstraintName)
	}
	return err
}

var _ descterm.DecRepo = (*repoEnt)(nil)
