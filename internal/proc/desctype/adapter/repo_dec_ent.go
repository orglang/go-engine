package adapter

import (
	"context"
	"errors"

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
	TypeID string `db:"type_id"`
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	TypeQN string `db:"type_qn"`
	SigCK  int64  `db:"sig_ck"`
}

func (r *repoEnt) SaveDec(ctx context.Context, conn tx.Conn, rec desctype.DecRec) error {
	_, err := conn.Pgx.Exec(ctx, `
INSERT INTO proc_type_defs (type_id, desc_id, sig_ck)
VALUES ($1, $2, $3)
`, rec.TypeID.String(), rec.DescID.String(), int64(rec.SigCK))
	if err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `
INSERT INTO proc_desc_binds (desc_qn, desc_id, kind)
VALUES ($1, $2, 1)
`, uniqsym.ConvertToString(rec.TypeQN), rec.TypeID.String())
	return err
}

const selectDecBase = `
SELECT td.type_id, td.desc_id, dr.desc_rn, db.desc_qn::text AS type_qn, td.sig_ck
FROM proc_type_defs td
JOIN proc_desc_roots dr ON dr.desc_id = td.desc_id
JOIN proc_desc_binds db ON db.desc_id = td.type_id AND db.kind = 1
WHERE td.sig_ck IS NOT NULL
`

func (r *repoEnt) GetDecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (desctype.DecRec, error) {
	if id.IsEmpty() {
		return desctype.DecRec{}, identity.ErrEmpty
	}
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" AND td.type_id = $1", id.String())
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
	return decRowToRec(row)
}

func (r *repoEnt) GetDecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (desctype.DecRec, error) {
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" AND db.desc_qn = $1::ltree", uniqsym.ConvertToString(qn))
	if err != nil {
		return desctype.DecRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[decRow])
	if err != nil {
		return desctype.DecRec{}, err
	}
	return decRowToRec(row)
}

func (r *repoEnt) GetDecsByIDs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]desctype.DecRec, error) {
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
	rows, err := conn.Pgx.Query(ctx, selectDecBase+" AND td.type_id = ANY($1::text[])", values)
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
	return desctype.DecRec{
		TypeRef: desctype.TypeRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(row.DescRN)},
			TypeID:  id,
		},
		TypeQN: qn,
		SigCK:  contkey.ADT(row.SigCK),
	}, nil
}

var _ desctype.DecRepo = (*repoEnt)(nil)
