package adapter

const (
	insertImportBindQuery         = `INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1, $2, 4)`
	insertImportRecQuery          = `INSERT INTO pool_desc_imports (import_id, importer_desc_id, importee_desc_id, importee_desc_rn) VALUES ($1, $2, $3, $4)`
	selectImportRecByAliasQNQuery = `SELECT imp.importer_desc_id, importer.desc_rn, imp.import_id, imp.importee_desc_id, imp.importee_desc_rn FROM pool_desc_imports imp JOIN pool_desc_roots importer ON importer.desc_id = imp.importer_desc_id JOIN pool_desc_binds bind ON bind.bind_id = imp.import_id AND bind.kind = 4 WHERE bind.bind_qn = $1::ltree`
)
