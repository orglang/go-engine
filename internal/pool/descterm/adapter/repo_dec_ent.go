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
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func (r *repoEnt) SaveDec(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DecRec) error {
	tag, err := conn.Pgx.Exec(ctx, "UPDATE pool_desc_terms SET sig_ck = $1 WHERE term_id = $2 AND desc_id = $3 AND sig_ck IS NULL", int64(rec.SigCK), ref.TermID.String(), ref.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("term %s was not available for Declaration save", ref.TermID)
	}
	return nil
}

func (r *repoEnt) GetDecByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.DecRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.DecRec{}, identity.ErrEmpty
	}
	rec, hasSig, err := scanDecRec(conn.Pgx.QueryRow(ctx, selectDecByID, ref.TermID.String()))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DecRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.DecRec{}, err
	}
	if !ref.DescID.IsEmpty() && rec.DescID != ref.DescID {
		return descterm.DecRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	if !hasSig {
		return descterm.DecRec{}, fmt.Errorf("%w: %s", descterm.ErrDecMissing, ref.TermID)
	}
	return rec, nil
}

func (r *repoEnt) GetDecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.DecRec, error) {
	rec, hasSig, err := scanDecRec(conn.Pgx.QueryRow(ctx, selectDecByQN, uniqsym.ConvertToString(qn)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DecRec{}, descterm.ErrTermMissing
		}
		return descterm.DecRec{}, err
	}
	if !hasSig {
		return descterm.DecRec{}, fmt.Errorf("%w: %s", descterm.ErrDecMissing, rec.TermID)
	}
	return rec, nil
}

func (r *repoEnt) GetDecsByIDs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]descterm.DecRec, error) {
	if len(ids) == 0 {
		return []descterm.DecRec{}, nil
	}
	termIDs := make([]string, len(ids))
	for i, id := range ids {
		if id.IsEmpty() {
			return nil, identity.ErrEmpty
		}
		termIDs[i] = id.String()
	}

	rows, err := conn.Pgx.Query(ctx, selectDecsByIDs, termIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recordsByID := make(map[string]descterm.DecRec, len(ids))
	for rows.Next() {
		rec, hasSig, err := scanDecRec(rows)
		if err != nil {
			return nil, err
		}
		if hasSig {
			recordsByID[rec.TermID.String()] = rec
		} else {
			recordsByID[rec.TermID.String()] = descterm.DecRec{TermRef: rec.TermRef, TermQN: rec.TermQN}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]descterm.DecRec, 0, len(ids))
	for _, id := range ids {
		rec, found := recordsByID[id.String()]
		if !found {
			// A term without a Declaration is returned by the query with a zero SigCK.
			// Missing terms are distinguished by checking the full result set below.
			return nil, descterm.ErrTermMissingByID(id)
		}
		if rec.SigCK == 0 {
			continue
		}
		result = append(result, rec)
	}
	return result, nil
}

func scanDecRec(row pgx.Row) (descterm.DecRec, bool, error) {
	var termIDRaw string
	var descIDRaw string
	var descRN int64
	var qnRaw string
	var sigCK *int64
	if err := row.Scan(&termIDRaw, &descIDRaw, &descRN, &qnRaw, &sigCK); err != nil {
		return descterm.DecRec{}, false, err
	}
	termID, err := identity.ConvertFromString(termIDRaw)
	if err != nil {
		return descterm.DecRec{}, false, err
	}
	descID, err := identity.ConvertFromString(descIDRaw)
	if err != nil {
		return descterm.DecRec{}, false, err
	}
	qn, err := uniqsym.ConvertFromString(qnRaw)
	if err != nil {
		return descterm.DecRec{}, false, err
	}
	rec := descterm.DecRec{
		TermRef: descterm.TermRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(descRN)},
			TermID: termID,
		},
		TermQN: qn,
	}
	if sigCK != nil {
		rec.SigCK = contkey.ADT(*sigCK)
	}
	return rec, sigCK != nil, nil
}

const selectDecByID = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text,
    term.sig_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.desc_id = term.term_id
    AND bind.kind = 2
WHERE term.term_id = $1
`

const selectDecByQN = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text,
    term.sig_ck
FROM pool_desc_binds AS bind
JOIN pool_desc_terms AS term ON term.term_id = bind.desc_id
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
WHERE bind.desc_qn = $1::ltree
    AND bind.kind = 2
`

const selectDecsByIDs = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text,
    term.sig_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.desc_id = term.term_id
    AND bind.kind = 2
WHERE term.term_id = ANY($1::text[])
`

var _ descterm.DecRepo = (*repoEnt)(nil)
