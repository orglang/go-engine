package adapter

const (
	insertTypeExprState = `
		INSERT INTO pool_type_exprs (expr_ck, sup_expr_ck, kind, spec)
		VALUES ($1, $2, $3, $4::jsonb)
		ON CONFLICT (expr_ck) DO NOTHING
	`
	selectTypeExprTree  = `
WITH RECURSIVE expr_tree AS (
 SELECT top.* FROM pool_type_exprs AS top WHERE top.expr_ck = $1
 UNION ALL
 SELECT sub.* FROM pool_type_exprs AS sub JOIN expr_tree AS sup ON sub.sup_expr_ck = sup.expr_ck
)
SELECT expr_ck, sup_expr_ck, kind, spec FROM expr_tree
`
)
