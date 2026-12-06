package adapter

const (
	insertRootRecQuery          = `INSERT INTO proc_desc_roots (desc_id, desc_rn) VALUES ($1, $2)`
	insertRootBindQuery         = `INSERT INTO proc_desc_binds (desc_qn, desc_id, kind) VALUES ($1, $2, 3)`
	getRootRecQuery             = `SELECT root.desc_rn, bind.desc_qn::text AS desc_ns FROM proc_desc_roots root JOIN proc_desc_binds bind ON bind.desc_id = root.desc_id AND bind.kind = 3 WHERE root.desc_id = $1`
	getRootRecByNSQuery         = `SELECT root.desc_id, root.desc_rn FROM proc_desc_roots root JOIN proc_desc_binds bind ON bind.desc_id = root.desc_id AND bind.kind = 3 WHERE bind.desc_qn = $1::ltree`
	insertImportBindQuery       = `INSERT INTO proc_desc_binds (desc_qn, desc_id, kind) VALUES ($1, $2, 4)`
	insertImportRecQuery        = `INSERT INTO proc_desc_imports (importer_desc_id, source_desc_id, source_desc_rn, alias_qn) VALUES ($1, $2, $3, $4)`
	getImportRecByAliasQNQuery  = `SELECT imp.source_desc_id, imp.source_desc_rn FROM proc_desc_imports imp JOIN proc_desc_binds bind ON bind.desc_qn = imp.alias_qn AND bind.kind = 4 AND bind.desc_id = imp.source_desc_id WHERE bind.desc_qn = $1::ltree`
	touchRootRefQuery           = `UPDATE proc_desc_roots SET desc_rn = desc_rn + 1 WHERE desc_id = $1 AND desc_rn = $2`
)
