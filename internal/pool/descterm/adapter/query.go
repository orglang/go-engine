package adapter

const (

	insertTermRec = `INSERT INTO pool_desc_terms (term_id, desc_id) VALUES ($1, $2)`
	insertTermBind = `INSERT INTO pool_desc_binds (desc_qn, desc_id, kind) VALUES ($1, $2, $3)`
)
