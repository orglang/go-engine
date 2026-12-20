package adapter

type ExprStateRow struct {
	ExprCK    int64    `db:"expr_ck"`
	SupExprCK int64    `db:"sup_expr_ck"`
	K         ExprKind `db:"kind"`
	Spec      ExprSpec `db:"spec" fieldopt:"noexpand"`
}
