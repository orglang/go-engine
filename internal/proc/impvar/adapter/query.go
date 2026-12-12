package adapter

const (
	upsertImportBindingQuery = `
INSERT INTO proc_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 2)
ON CONFLICT (bind_qn) DO UPDATE
SET bind_qn = EXCLUDED.bind_qn
RETURNING bind_id
`
	upsertImportRecQuery = `
INSERT INTO proc_desc_imports (
	import_id,
	importer_desc_id,
	importee_desc_id,
	importee_desc_rn
)
SELECT $1, $2, root.desc_id, root.desc_rn
FROM proc_desc_roots root
WHERE root.desc_id = $3
ON CONFLICT (import_id) DO UPDATE SET
	importer_desc_id = EXCLUDED.importer_desc_id,
	importee_desc_id = EXCLUDED.importee_desc_id,
	importee_desc_rn = EXCLUDED.importee_desc_rn
`
	selectVarByAliasQNQuery = `
SELECT imp.importer_desc_id, imp.importee_desc_id,
       importee_bind.bind_qn::text AS importee_desc_ns,
       alias.bind_qn::text AS alias_qn
FROM proc_desc_imports imp
JOIN proc_desc_roots importee_root ON importee_root.desc_id = imp.importee_desc_id
JOIN proc_desc_binds importee_bind
  ON importee_bind.bind_id = importee_root.desc_id AND importee_bind.kind = 1
JOIN proc_desc_binds alias
  ON alias.bind_id = imp.import_id AND alias.kind = 2
WHERE alias.bind_qn = $1::ltree
`
	selectVarsByImporterIDQuery = `
SELECT imp.importer_desc_id, imp.importee_desc_id,
       importee_bind.bind_qn::text AS importee_desc_ns,
       alias.bind_qn::text AS alias_qn
FROM proc_desc_imports imp
JOIN proc_desc_roots importee_root ON importee_root.desc_id = imp.importee_desc_id
JOIN proc_desc_binds importee_bind
  ON importee_bind.bind_id = importee_root.desc_id AND importee_bind.kind = 1
JOIN proc_desc_binds alias
  ON alias.bind_id = imp.import_id AND alias.kind = 2
WHERE imp.importer_desc_id = $1
ORDER BY alias.bind_qn
`
)
