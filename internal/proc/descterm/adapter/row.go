package adapter

import "database/sql"

type decRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	SigCK  sql.NullInt64 `db:"sig_ck"`
}

type defRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}

type termRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	SigCK  sql.NullInt64 `db:"sig_ck"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}

package adapter

type exprStateRow struct {
	ExprCK    int64         `db:"expr_ck"`
	SupExprCK int64         `db:"sup_expr_ck"`
	K         int16         `db:"kind"`
	Spec      ExprStateSpec `db:"spec"`
}
