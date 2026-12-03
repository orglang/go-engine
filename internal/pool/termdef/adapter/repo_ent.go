package adapter

import (
	"context"
	"errors"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/pool/ent"
	termdef "orglang/go-engine/internal/pool/termdef/core"
)

type defRecDTO struct {
	TermID string `db:"term_id"`
	DescID string `db:"desc_id"`
	ExprCK int64  `db:"expr_ck"`
}

type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func NewDaoEnt(client *ent.Client, log *slog.Logger) termdef.Repo {
	name := slog.String("name", reflect.TypeFor[daoEnt]().Name())
	return &daoEnt{client: client, log: log.With(name)}
}

var _ termdef.Repo = (*daoEnt)(nil)

func (dao *daoEnt) GetByTermID(ctx context.Context, conn tx.Conn, termID identity.ADT) (termdef.DefRec, error) {
	if termID.IsEmpty() {
		return termdef.DefRec{}, identity.ErrEmpty
	}
	const query = `
SELECT def.term_id, def.desc_id, COALESCE(def.expr_ck, 0) AS expr_ck
FROM pool_desc_terms AS def
WHERE def.term_id = $1
`
	rows, err := conn.Pgx.Query(ctx, query, termID.String())
	if err != nil {
		return termdef.DefRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[defRecDTO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return termdef.DefRec{}, termdef.ErrTermMissing(termID)
		}
		return termdef.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return termdef.DefRec{}, err
	}
	exprCK, err := contkey.ConvertFromInt(dto.ExprCK)
	if err != nil {
		return termdef.DefRec{}, err
	}
	if exprCK == 0 {
		return termdef.DefRec{TermID: termID, DescID: descID}, nil
	}
	expr, err := dao.selectSpecByCK(ctx, conn, exprCK)
	if err != nil {
		return termdef.DefRec{}, err
	}
	return termdef.DefRec{TermID: termID, DescID: descID, Expr: expr, ExprCK: exprCK}, nil
}

func (dao *daoEnt) SetExprCK(ctx context.Context, conn tx.Conn, termID identity.ADT, exprCK contkey.ADT) error {
	const query = `
UPDATE pool_desc_terms
SET expr_ck = $1
WHERE term_id = $2
  AND expr_ck IS NULL
`
	result, err := conn.Pgx.Exec(ctx, query, int64(exprCK), termID.String())
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return termdef.ErrDefinitionAlreadyExists
	}
	return nil
}
