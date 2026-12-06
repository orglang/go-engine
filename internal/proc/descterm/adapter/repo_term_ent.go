package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

const termBindKind int16 = 2

func (r *repoEnt) GetTermByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.TermRec, error) {
	row, err := db.QueryOne[termRow](ctx, conn, selectTermByQN, uniqsym.ConvertToString(qn))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.TermRec{}, descterm.ErrTermMissing
		}
		return descterm.TermRec{}, err
	}
	return DataToTermRec(row)
}

func (r *repoEnt) GetTermByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.TermRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.TermRec{}, identity.ErrEmpty
	}
	row, err := db.QueryOne[termRow](ctx, conn, selectTermByID, ref.TermID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.TermRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.TermRec{}, err
	}
	rec, err := DataToTermRec(row)
	if err != nil {
		return descterm.TermRec{}, err
	}
	if !ref.DescID.IsEmpty() && rec.DescID != ref.DescID {
		return descterm.TermRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	return rec, nil
}

func (r *repoEnt) AddTerm(ctx context.Context, conn tx.Conn, rec descterm.TermRec) error {
	_, err := conn.Pgx.Exec(ctx, insertTermRec, rec.TermID.String(), rec.DescID.String())
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
		}
		return err
	}
	_, err = conn.Pgx.Exec(ctx, insertTermBind, uniqsym.ConvertToString(rec.TermQN), rec.TermID.String(), termBindKind)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
		}
	}
	return err
}

var _ descterm.TermRepo = (*repoEnt)(nil)
var _ descterm.DefRepo = (*repoEnt)(nil)
var _ descterm.DecRepo = (*repoEnt)(nil)
