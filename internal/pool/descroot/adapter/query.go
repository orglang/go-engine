package adapter

const (
	insertRootRecQuery          = `INSERT INTO pool_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, $2, $3)`
	getRootRecQuery             = `SELECT desc_rn, desc_ns FROM pool_desc_roots WHERE desc_id = $1`
	getRootRecByNSQuery         = `SELECT desc_id, desc_rn FROM pool_desc_roots WHERE desc_ns = $1`
	insertImportRecQuery        = `INSERT INTO pool_desc_imports (importer_desc_id, source_desc_id, source_desc_rn, alias_qn) VALUES ($1, $2, $3, $4)`
	getImportRecByAliasQNQuery  = `SELECT source_desc_id, source_desc_rn FROM pool_desc_imports WHERE alias_qn = $1::ltree`
	touchRootRefQuery           = `UPDATE pool_desc_roots SET desc_rn = desc_rn + 1 WHERE desc_id = $1 AND desc_rn = $2`
)
