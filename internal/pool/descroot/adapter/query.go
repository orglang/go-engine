package adapter

const (
	insertRootRecQuery          = `INSERT INTO pool_desc_roots (desc_id, desc_rn) VALUES ($1, $2)`
	insertRootBindQuery         = `INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1, $2, 3)`
	selectRootRecQuery             = `SELECT root.desc_rn, bind.bind_qn::text AS desc_ns FROM pool_desc_roots root JOIN pool_desc_binds bind ON bind.bind_id = root.desc_id AND bind.kind = 3 WHERE root.desc_id = $1`
	selectRootRecByNSQuery         = `SELECT root.desc_id, root.desc_rn FROM pool_desc_roots root JOIN pool_desc_binds bind ON bind.bind_id = root.desc_id AND bind.kind = 3 WHERE bind.bind_qn = $1::ltree`
	insertImportBindQuery       = `INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1, $2, 4)`
	insertImportRecQuery        = `INSERT INTO pool_desc_imports (import_id, importer_desc_id, importee_desc_id, importee_desc_rn) VALUES ($1, $2, $3, $4)`
	selectImportRecByAliasQNQuery  = `SELECT imp.importer_desc_id, importer.desc_rn, imp.import_id, imp.importee_desc_id, imp.importee_desc_rn FROM pool_desc_imports imp JOIN pool_desc_roots importer ON importer.desc_id = imp.importer_desc_id JOIN pool_desc_binds bind ON bind.bind_id = imp.import_id AND bind.kind = 4 WHERE bind.bind_qn = $1::ltree`
	touchRootRefQuery           = `UPDATE pool_desc_roots SET desc_rn = desc_rn + 1 WHERE desc_id = $1 AND desc_rn = $2`
)
