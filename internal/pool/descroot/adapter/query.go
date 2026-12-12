package adapter

const (
	insertRootRecQuery = `
INSERT INTO pool_desc_roots (desc_id, desc_rn)
VALUES ($1, $2)
	`
	insertRootBindQuery = `
INSERT INTO pool_desc_binds (bind_qn, bind_id, kind)
VALUES ($1, $2, 1)
	`
	selectRootRecQuery = `
SELECT
	root.desc_rn,
	bind.bind_qn::text AS desc_ns
FROM pool_desc_roots root
JOIN pool_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 1
WHERE root.desc_id = $1
	`
	selectRootRecByNSQuery = `
SELECT
	root.desc_id,
	root.desc_rn
FROM pool_desc_roots root
JOIN pool_desc_binds bind
	ON bind.bind_id = root.desc_id
	AND bind.kind = 1
WHERE bind.bind_qn = $1::ltree
	`
	updateRootNamespaceQuery = `
UPDATE pool_desc_binds AS bind
SET bind_qn = CASE
    WHEN bind.bind_qn = $1::ltree THEN $2::ltree
    ELSE $2::ltree || subpath(bind.bind_qn, nlevel($1::ltree))
END
WHERE EXISTS (
    SELECT 1
    FROM pool_desc_binds AS root
    WHERE root.bind_qn = $1::ltree
      AND root.kind = 1
)
AND (
    (bind.bind_qn = $1::ltree AND bind.kind = 1)
    OR (
        bind.bind_qn <@ $1::ltree
        AND nlevel(bind.bind_qn) = nlevel($1::ltree) + 1
        AND bind.kind IN (2, 3, 4)
    )
)
	`
	touchRootRefQuery = `
UPDATE pool_desc_roots
SET desc_rn = desc_rn + 1
WHERE desc_id = $1
	AND desc_rn = $2
	`
)
