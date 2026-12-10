package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type typeRow struct {
	TypeID string
	DescID string
	DescRN int64
	TypeQN string
	SigCK  *int64
	ExprCK *int64
}

func (r *repoPgx) GetTypeByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (desctype.TypeRec, error) {
	rows, err := conn.Pgx.Query(ctx, `
SELECT t.type_id, t.desc_id, root.desc_rn, bind.bind_qn::text AS type_qn, t.sig_ck, t.expr_ck
FROM pool_desc_types t
JOIN pool_desc_roots root ON root.desc_id=t.desc_id
JOIN pool_desc_binds bind ON bind.bind_id=t.type_id AND bind.kind=1
WHERE bind.bind_qn=$1::ltree
`, uniqsym.ConvertToString(qn))
	if err != nil {
		return desctype.TypeRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[typeRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return desctype.TypeRec{}, desctype.ErrTypeMissing
		}
		return desctype.TypeRec{}, err
	}
	id, err := identity.ConvertFromString(row.TypeID)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	typeQN, err := uniqsym.ConvertFromString(row.TypeQN)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	rec := desctype.TypeRec{RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(row.DescRN)}, TypeID: id, TypeQN: typeQN}
	if row.SigCK != nil {
		rec.SigCK = option.Some(contkey.ADT(*row.SigCK))
	} else {
		rec.SigCK = option.None[contkey.ADT]()
	}
	if row.ExprCK != nil {
		rec.ExprCK = option.Some(contkey.ADT(*row.ExprCK))
	} else {
		rec.ExprCK = option.None[contkey.ADT]()
	}
	return rec, nil
}

func (r *repoPgx) GetTypeByID(ctx context.Context, conn tx.Conn, id identity.ADT) (desctype.TypeRec, error) {
	rows, err := conn.Pgx.Query(ctx, `
SELECT t.type_id, t.desc_id, root.desc_rn, bind.bind_qn::text AS type_qn, t.sig_ck, t.expr_ck
FROM pool_desc_types t
JOIN pool_desc_roots root ON root.desc_id=t.desc_id
JOIN pool_desc_binds bind ON bind.bind_id=t.type_id AND bind.kind=1
WHERE t.type_id=$1
`, id.String())
	if err != nil {
		return desctype.TypeRec{}, err
	}
	defer rows.Close()
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[typeRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return desctype.TypeRec{}, desctype.ErrTypeMissing
		}
		return desctype.TypeRec{}, err
	}
	typeID, err := identity.ConvertFromString(row.TypeID)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	typeQN, err := uniqsym.ConvertFromString(row.TypeQN)
	if err != nil {
		return desctype.TypeRec{}, err
	}
	rec := desctype.TypeRec{RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ADT(row.DescRN)}, TypeID: typeID, TypeQN: typeQN}
	if row.SigCK != nil {
		rec.SigCK = option.Some(contkey.ADT(*row.SigCK))
	} else {
		rec.SigCK = option.None[contkey.ADT]()
	}
	if row.ExprCK != nil {
		rec.ExprCK = option.Some(contkey.ADT(*row.ExprCK))
	} else {
		rec.ExprCK = option.None[contkey.ADT]()
	}
	return rec, nil
}

func (r *repoPgx) GetTypesByQNs(ctx context.Context, conn tx.Conn, qns []uniqsym.ADT) (map[uniqsym.ADT]desctype.TypeRec, error) {
	result := make(map[uniqsym.ADT]desctype.TypeRec, len(qns))
	for _, qn := range qns {
		rec, err := r.GetTypeByQN(ctx, conn, qn)
		if err != nil {
			if errors.Is(err, desctype.ErrTypeMissing) {
				continue
			}
			return nil, err
		}
		result[qn] = rec
	}
	return result, nil
}

func (r *repoPgx) AddType(ctx context.Context, conn tx.Conn, rec desctype.TypeRec) error {
	_, err := conn.Pgx.Exec(ctx, `INSERT INTO pool_desc_types (type_id, desc_id) VALUES ($1,$2)`, rec.TypeID.String(), rec.DescID.String())
	if err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1,$2,1)`, uniqsym.ConvertToString(rec.TypeQN), rec.TypeID.String())
	if err != nil {
		return fmt.Errorf("bind type name: %w", err)
	}
	return nil
}

func (r *repoPgx) GetTypeIDs(ctx context.Context, conn tx.Conn) ([]identity.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT type_id FROM pool_desc_types WHERE expr_ck IS NOT NULL`)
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

var _ desctype.TypeRepo = (*repoPgx)(nil)
