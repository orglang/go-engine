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

type defRow struct {
	TypeID string `db:"type_id"`
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	TypeQN string `db:"type_qn"`
	ExprCK int64  `db:"expr_ck"`
}

func (r *RepoEnt) SaveDef(ctx context.Context, conn tx.Conn, rec desctype.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, `UPDATE proc_desc_types SET expr_ck=$1 WHERE type_id=$2 AND desc_id=$3 AND expr_ck IS NULL`, int64(rec.ExprCK), rec.TypeID.String(), rec.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("%w: %s", desctype.ErrDefAlreadyExists, rec.TypeID)
	}
	return nil
}

func (r *RepoEnt) SetDef(ctx context.Context, conn tx.Conn, rec desctype.DefRec, expected contkey.ADT) error {
	tag, err := conn.Pgx.Exec(ctx, `UPDATE proc_desc_types SET expr_ck=$1 WHERE type_id=$2 AND desc_id=$3 AND expr_ck=$4`, int64(rec.ExprCK), rec.TypeID.String(), rec.DescID.String(), int64(expected))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return desctype.ErrDefConcurrentModification
	}
	return nil
}

func (r *RepoEnt) GetDefByRef(ctx context.Context, conn tx.Conn, ref desctype.TypeRef) (desctype.DefRec, error) {
	if ref.TypeID.IsEmpty() {
		return desctype.DefRec{}, identity.ErrEmpty
	}
	rows, err := conn.Pgx.Query(ctx, `
SELECT td.type_id, td.desc_id, dr.desc_rn, db.desc_qn::text AS type_qn, td.expr_ck
FROM proc_desc_types td
JOIN proc_desc_roots dr ON dr.desc_id=td.desc_id
JOIN proc_desc_binds db ON db.desc_id=td.type_id AND db.kind=1
WHERE td.type_id=$1 AND td.expr_ck IS NOT NULL
`, ref.TypeID.String())
	if err != nil {
		return desctype.DefRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[defRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return desctype.DefRec{}, fmt.Errorf("%w: %s", desctype.ErrDefMissing, ref.TypeID)
		}
		return desctype.DefRec{}, err
	}
	id, err := identity.ConvertFromString(row.TypeID)
	if err != nil {
		return desctype.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return desctype.DefRec{}, err
	}
	if !ref.DescID.IsEmpty() && descID != ref.DescID {
		return desctype.DefRec{}, fmt.Errorf("%w: %s", desctype.ErrDefMissing, ref.TypeID)
	}
	qn, err := uniqsym.ConvertFromString(row.TypeQN)
	if err != nil {
		return desctype.DefRec{}, err
	}
	return desctype.DefRec{TypeRef: desctype.TypeRef{RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(row.DescRN)}, TypeID: id}, TypeQN: qn, ExprCK: contkey.ADT(row.ExprCK)}, nil
}

var _ desctype.DefRepo = (*RepoEnt)(nil)
