package adapter

const (
	insertRootRecQuery = `
INSERT INTO proc_desc_roots (desc_id, desc_rn)
VALUES ($1, $2)
	`
	insertRootBindQuery = `
INSERT INTO proc_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 3)
	`
	selectRootRecQuery = `
SELECT
	root.desc_rn,
	bind.bind_qn::text AS desc_ns
FROM proc_desc_roots root
JOIN proc_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 3
WHERE root.desc_id = $1
	`
	selectRootRecByNSQuery = `
SELECT
	root.desc_id,
	root.desc_rn
FROM proc_desc_roots root
JOIN proc_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 3
WHERE bind.bind_qn = $1::ltree
	`
	updateRootNamespaceQuery = `
WITH root_namespace AS (
	SELECT bind_qn
	FROM proc_desc_binds
	WHERE bind_id = $2 AND kind = 3
),
affected_bindings AS (
	SELECT desc_id AS bind_id FROM proc_desc_roots WHERE desc_id = $2
	UNION
	SELECT type_id FROM proc_desc_types WHERE desc_id = $2
	UNION
	SELECT term_id FROM proc_desc_terms WHERE desc_id = $2
	UNION
	SELECT import_id FROM proc_desc_imports WHERE importer_desc_id = $2
)
UPDATE proc_desc_binds AS bind
SET bind_qn = CASE
	WHEN bind.bind_id = $2 THEN $1::ltree
	ELSE $1::ltree || subpath(bind.bind_qn, nlevel(root_namespace.bind_qn))
END
FROM root_namespace, affected_bindings
WHERE bind.bind_id = affected_bindings.bind_id
	`
	touchRootRefQuery = `
UPDATE proc_desc_roots
SET desc_rn = desc_rn + 1
WHERE desc_id = $1
	AND desc_rn = $2
	`
)
