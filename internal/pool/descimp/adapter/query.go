package adapter

const (
	insertImportBindQuery = `
INSERT INTO pool_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 4)
	`
	insertVarRecQuery = `
INSERT INTO pool_desc_imports (
	import_id,
	importer_desc_id,
	importee_desc_id,
	importee_desc_rn
)
VALUES ($1, $2, $3, $4)
	`
	selectVarRecByAliasQNQuery = `
SELECT
	imp.importer_desc_id,
	importer.desc_rn,
	imp.import_id,
	imp.importee_desc_id,
	importee_root.desc_rn AS importee_desc_rn,
	importee_bind.bind_qn::text AS importee_desc_ns
FROM pool_desc_imports imp
JOIN pool_desc_roots importer
	ON importer.desc_id = imp.importer_desc_id
JOIN pool_desc_roots importee_root
	ON importee_root.desc_id = imp.importee_desc_id
JOIN pool_desc_binds importee_bind
	ON importee_bind.bind_id = importee_root.desc_id
	AND importee_bind.kind = 3
JOIN pool_desc_binds bind
	ON bind.bind_id = imp.import_id
	AND bind.kind = 4
WHERE bind.bind_qn = $1::ltree
	`
	selectImporteeRootRecByAliasQNQuery = `
SELECT
	root.desc_id,
	root.desc_rn,
	bind.bind_qn::text AS desc_ns
FROM pool_desc_imports imp
JOIN pool_desc_binds alias
	ON alias.bind_id = imp.import_id
	AND alias.kind = 4
JOIN pool_desc_roots root
	ON root.desc_id = imp.importee_desc_id
JOIN pool_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 3
WHERE alias.bind_qn = $1::ltree
	`
	selectVarRecsByImporterQuery = `
SELECT
	imp.import_id,
	imp.importer_desc_id,
	importer.desc_rn AS importer_desc_rn,
	imp.importee_desc_id,
	importee_root.desc_rn AS importee_desc_rn,
	importee_bind.bind_qn::text AS importee_desc_ns,
	alias.bind_qn::text AS alias_qn
FROM pool_desc_imports imp
JOIN pool_desc_roots importer ON importer.desc_id = imp.importer_desc_id
JOIN pool_desc_roots importee_root ON importee_root.desc_id = imp.importee_desc_id
JOIN pool_desc_binds importee_bind
	ON importee_bind.bind_id = importee_root.desc_id AND importee_bind.kind = 3
JOIN pool_desc_binds alias
	ON alias.bind_id = imp.import_id AND alias.kind = 4
WHERE imp.importer_desc_id = $1
ORDER BY alias.bind_qn
	`
)

const replaceVarRecsByImporterQuery = `
WITH deleted AS (
	DELETE FROM pool_desc_imports WHERE importer_desc_id = $1 RETURNING import_id
)
DELETE FROM pool_desc_binds
WHERE kind = 4 AND bind_id IN (SELECT import_id FROM deleted)
	`
)