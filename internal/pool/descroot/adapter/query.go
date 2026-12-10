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
UPDATE pool_desc_binds
SET bind_qn = $1::ltree
WHERE bind_id = $2 AND kind = 3
	`
	touchRootRefQuery = `
UPDATE pool_desc_roots
SET desc_rn = desc_rn + 1
WHERE desc_id = $1
	AND desc_rn = $2
	`
)
