package adapter

type DefRec struct {
	TypeQN string `db:"type_qn"`
	TypeID string `db:"type_id"`
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	ExprCK int64  `db:"expr_ck"`
}
