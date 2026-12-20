package adapter

const (
	upsertImportBindingQuery = `
INSERT INTO pool_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 2)
ON CONFLICT (bind_qn) DO UPDATE
SET bind_id = EXCLUDED.bind_id,
    kind = EXCLUDED.kind
`
	upsertImportVarQuery = `
INSERT INTO pool_desc_imps (
	importer_desc_id,
	importee_desc_id,
	importee_desc_rn
)
SELECT $1, root.desc_id, root.desc_rn
FROM pool_desc_roots root
WHERE root.desc_id = $2
ON CONFLICT (importer_desc_id, importee_desc_id) DO UPDATE SET
	importee_desc_rn = EXCLUDED.importee_desc_rn
`
	selectVarByAliasQNQuery = `
SELECT imp.importer_desc_id, imp.importee_desc_id,
       importee_bind.bind_qn::text AS importee_desc_ns,
       alias.bind_qn::text AS alias_qn
FROM pool_desc_binds alias
JOIN pool_desc_binds importer_bind
  ON importer_bind.bind_qn = subpath(alias.bind_qn, 0, nlevel(alias.bind_qn) - 1)
 AND importer_bind.kind = 1
JOIN pool_desc_imps imp
  ON imp.importer_desc_id = importer_bind.bind_id
 AND imp.importee_desc_id = alias.bind_id
JOIN pool_desc_roots importee_root ON importee_root.desc_id = imp.importee_desc_id
JOIN pool_desc_binds importee_bind
  ON importee_bind.bind_id = importee_root.desc_id AND importee_bind.kind = 1
WHERE alias.bind_qn = $1::ltree AND alias.kind = 2
`
	selectVarsByImporterIDQuery = `
SELECT imp.importer_desc_id, imp.importee_desc_id,
       importee_bind.bind_qn::text AS importee_desc_ns,
       alias.bind_qn::text AS alias_qn
FROM pool_desc_imps imp
JOIN pool_desc_binds alias
  ON alias.bind_id = imp.importee_desc_id AND alias.kind = 2
JOIN pool_desc_binds importer_bind
  ON importer_bind.bind_id = imp.importer_desc_id AND importer_bind.kind = 1
 AND alias.bind_qn <@ importer_bind.bind_qn
 AND nlevel(alias.bind_qn) = nlevel(importer_bind.bind_qn) + 1
JOIN pool_desc_roots importee_root ON importee_root.desc_id = imp.importee_desc_id
JOIN pool_desc_binds importee_bind
  ON importee_bind.bind_id = importee_root.desc_id AND importee_bind.kind = 1
WHERE imp.importer_desc_id = $1
ORDER BY alias.bind_qn
`
)
