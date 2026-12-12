package adapter

const (
	insertRootRecQuery = `
INSERT INTO pool_desc_roots (desc_id, desc_rn)
VALUES ($1, $2)
	`
	insertRootBindQuery = `
INSERT INTO pool_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 3)
	`
	selectRootRecQuery = `
SELECT
	root.desc_rn,
	bind.bind_qn::text AS desc_ns
FROM pool_desc_roots root
JOIN pool_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 3
WHERE root.desc_id = $1
	`
	selectRootRecByNSQuery = `
SELECT
	root.desc_id,
	root.desc_rn
FROM pool_desc_roots root
JOIN pool_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 3
WHERE bind.bind_qn = $1::ltree
	`
	updateRootNamespaceQuery = `
UPDATE pool_desc_binds bind
SET bind_qn = CASE
	WHEN bind.bind_id = $2 THEN $1::ltree
	ELSE $1::ltree || subpath(
		bind.bind_qn,
		nlevel((
			SELECT root_bind.bind_qn
			FROM pool_desc_binds root_bind
			WHERE root_bind.bind_id = $2
				AND root_bind.kind = 3
		))
	)
END
WHERE bind.bind_id IN (
	SELECT desc_id FROM pool_desc_roots WHERE desc_id = $2
	UNION SELECT type_id FROM pool_desc_types WHERE desc_id = $2
	UNION SELECT term_id FROM pool_desc_terms WHERE desc_id = $2
	UNION SELECT import_id FROM pool_desc_imports WHERE importer_desc_id = $2
)
	`
	touchRootRefQuery = `
UPDATE pool_desc_roots
SET desc_rn = desc_rn + 1
WHERE desc_id = $1
	AND desc_rn = $2
	`
)
