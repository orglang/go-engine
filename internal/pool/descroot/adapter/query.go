package adapter

const (
	insertRootRecQuery = `INSERT INTO pool_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, $2, $3)`
	getRootRecQuery    = `SELECT desc_rn, desc_ns FROM pool_desc_roots WHERE desc_id = $1`
	touchRootRefQuery  = `UPDATE pool_desc_roots SET desc_rn = desc_rn + 1 WHERE desc_id = $1 AND desc_rn = $2`
)
