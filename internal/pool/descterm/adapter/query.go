package adapter

const (
	insertTermExprState = `
INSERT INTO pool_term_exprs (expr_ck, sup_expr_ck, kind, spec)
VALUES ($1, $2, $3, $4::jsonb)
ON CONFLICT (expr_ck) DO NOTHING
	`
	insertTermRec  = `INSERT INTO pool_desc_terms (term_id, desc_id) VALUES ($1, $2)`
	insertTermBind = `INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1, $2, $3)`

	saveDec = `
UPDATE pool_desc_terms
SET sig_ck = $1
WHERE term_id = $2
	AND desc_id = $3
	AND sig_ck IS NULL
	`
	saveDef = `
UPDATE pool_desc_terms
SET expr_ck = $1
WHERE term_id = $2
	AND desc_id = $3
	AND expr_ck IS NULL
	`

	setDef = `
UPDATE pool_desc_terms
SET expr_ck = $1
WHERE term_id = $2
  AND desc_id = $3
  AND expr_ck = $4
`

	selectDecBase = `
SELECT term.term_id, term.desc_id, root.desc_rn, bind.bind_qn::text AS term_qn, term.sig_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.bind_id = term.term_id AND bind.kind = 2
`
	selectDecByID   = selectDecBase + `WHERE term.term_id = $1`
	selectDecByQN   = selectDecBase + `WHERE bind.bind_qn = $1::ltree`
	selectDecsByIDs = selectDecBase + `WHERE term.term_id = ANY($1::text[])`

	selectDefByID = `
SELECT term.term_id, term.desc_id, root.desc_rn, bind.bind_qn::text AS term_qn, term.expr_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.bind_id = term.term_id AND bind.kind = 2
WHERE term.term_id = $1
`

	selectTermBase = `
SELECT term.term_id, term.desc_id, root.desc_rn, bind.bind_qn::text AS term_qn, term.sig_ck, term.expr_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.bind_id = term.term_id AND bind.kind = 2
`
	selectTermByID = selectTermBase + `WHERE term.term_id = $1`
	selectTermByQN = selectTermBase + `WHERE bind.bind_qn = $1::ltree`

	selectTermExprTree = `
WITH RECURSIVE expr_tree AS (
    SELECT top.* FROM pool_term_exprs AS top WHERE top.expr_ck = $1
    UNION
    SELECT sub.* FROM pool_term_exprs AS sub JOIN expr_tree AS sup ON sub.sup_expr_ck = sup.expr_ck
)
SELECT expr_ck, sup_expr_ck, kind, spec FROM expr_tree
`

	insertTermSigNode = `
INSERT INTO pool_term_sigs (sig_ck, kind, spec)
VALUES ($1, $2, $3::jsonb)
ON CONFLICT (sig_ck) DO NOTHING
	`
	selectTermSigLeaves = `
SELECT sig_ck, kind, spec
FROM pool_term_sigs
WHERE sig_ck = ANY($1::bigint[])
	AND kind = 2
	`
	selectTermSigRoot = `SELECT sig_ck, kind, spec FROM pool_term_sigs WHERE sig_ck = $1`
)
