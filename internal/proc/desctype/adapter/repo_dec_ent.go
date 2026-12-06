package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type decRow struct {
	TypeID string
	DescID string
	DescRN int64
	TypeQN string
	SigCK  *int64
}

func (r *RepoEnt) SaveDec(ctx context.Context, conn tx.Conn, rec desctype.DecRec) error {
	tag, err := conn.Pgx.Exec(ctx, `UPDATE proc_desc_types SET sig_ck=$1 WHERE type_id=$2 AND desc_id=$3 AND sig_ck IS NULL`, int64(rec.SigCK), rec.TypeID.String(), rec.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("type %s was not available for Declaration save", rec.TypeID)
	}
	return nil
}

const selectDecBase = `
SELECT td.type_id, td.desc_id, dr.desc_rn, db.desc_qn::text AS type_qn, td.sig_ck
FROM proc_desc_types td
JOIN proc_desc_roots dr ON dr.desc_id=td.desc_id
JOIN proc_desc_binds db ON db.desc_id=td.type_id AND db.kind=1
`

func (r *RepoEnt) GetDecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (desctype.DecRec, error) {
	if id.IsEmpty() {
		return desctype.DecRec{}, identity.ErrEmpty
	}
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" WHERE td.type_id=$1", id.String())
	if err != nil {
		return desctype.DecRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[decRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return desctype.DecRec{}, desctype.ErrTypeMissingByID(id)
		}
		return desctype.DecRec{}, err
	}
	if row.SigCK == nil {
		return desctype.DecRec{}, fmt.Errorf("%w: %s", desctype.ErrDecMissing, id)
	}
	return decRowToRec(row)
}

func (r *RepoEnt) GetDecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (desctype.DecRec, error) {
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" WHERE db.desc_qn=$1::ltree", uniqsym.ConvertToString(qn))
	if err != nil {
		return desctype.DecRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[decRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return desctype.DecRec{}, desctype.ErrTypeMissing
		}
		return desctype.DecRec{}, err
	}
	if row.SigCK == nil {
		return desctype.DecRec{}, fmt.Errorf("%w: %s", desctype.ErrDecMissing, qn)
	}
	return decRowToRec(row)
}

func (r *RepoEnt) GetDecsByIDs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]desctype.DecRec, error) {
	if len(ids) == 0 {
		return []desctype.DecRec{}, nil
	}
	values := make([]string, len(ids))
	for i, id := range ids {
		if id.IsEmpty() {
			return nil, identity.ErrEmpty
		}
		values[i] = id.String()
	}
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" WHERE td.type_id=ANY($1::text[]) AND td.sig_ck IS NOT NULL", values)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]desctype.DecRec, 0, len(ids))
	for rows.Next() {
		var row decRow
		if err := rows.Scan(&row.TypeID, &row.DescID, &row.DescRN, &row.TypeQN, &row.SigCK); err != nil {
			return nil, err
		}
		rec, err := decRowToRec(row)
		if err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	return result, rows.Err()
}

func decRowToRec(row decRow) (desctype.DecRec, error) {
	id, err := identity.ConvertFromString(row.TypeID)
	if err != nil {
		return desctype.DecRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return desctype.DecRec{}, err
	}
	qn, err := uniqsym.ConvertFromString(row.TypeQN)
	if err != nil {
		return desctype.DecRec{}, err
	}
	if row.SigCK == nil {
		return desctype.DecRec{}, desctype.ErrDecMissing
	}
	return desctype.DecRec{
		TypeRef: desctype.TypeRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(row.DescRN)},
			TypeID:  id,
		},
		TypeQN: qn,
		SigCK:  contkey.ADT(*row.SigCK),
	}, nil
}

var _ desctype.DecRepo = (*RepoEnt)(nil)
