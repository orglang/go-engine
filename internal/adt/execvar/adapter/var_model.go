package adapter

import "database/sql"

type VarRec struct {
	EvalID   sql.NullString `db:"eval_id"`
	ExecID   sql.NullString `db:"exec_id"`
	ExecRN   sql.NullInt64  `db:"exec_rn"`
	CommID   sql.NullString `db:"comm_id"`
	ChnlID   sql.NullString `db:"chnl_id"`
	ChnlPH   sql.NullString `db:"chnl_ph"`
	ExprCK   sql.NullInt64  `db:"expr_ck"`
	ChnlSide sql.NullInt16  `db:"side"`
}
