package adapter

const (
	insertTermExprState = `INSERT INTO proc_term_exprs (expr_ck, sup_expr_ck, kind, spec) VALUES ($1, $2, $3, $4) ON CONFLICT (expr_ck) DO NOTHING`


	insertTermRec = `INSERT INTO proc_desc_terms (term_id, desc_id) VALUES ($1, $2)`
	insertTermBind = `INSERT INTO proc_desc_binds (desc_qn, desc_id, kind) VALUES ($1, $2, $3)`
)
