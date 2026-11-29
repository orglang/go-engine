ALTER TABLE pool_prog_roots
    ADD COLUMN provider_type_qn ltree;

UPDATE pool_prog_roots AS roots
SET provider_type_qn = (
    SELECT binds.prog_qn
    FROM pool_type_defs AS defs
    JOIN pool_prog_binds AS binds
        ON binds.prog_id = defs.type_id
    WHERE defs.prog_id = roots.prog_id
    ORDER BY defs.type_id
    LIMIT 1
);

UPDATE pool_prog_roots
SET provider_type_qn = NULLIF(prog_ns, '')::ltree
WHERE provider_type_qn IS NULL
    AND prog_ns <> '';

ALTER TABLE pool_prog_roots
    DROP COLUMN prog_ns;

ALTER TABLE proc_prog_roots
    ADD COLUMN provider_type_qn ltree;

UPDATE proc_prog_roots AS roots
SET provider_type_qn = (
    SELECT binds.prog_qn
    FROM proc_type_defs AS defs
    JOIN proc_prog_binds AS binds
        ON binds.prog_id = defs.type_id
    WHERE defs.prog_id = roots.prog_id
    ORDER BY defs.type_id
    LIMIT 1
);

UPDATE proc_prog_roots
SET provider_type_qn = NULLIF(prog_ns, '')::ltree
WHERE provider_type_qn IS NULL
    AND prog_ns <> '';

ALTER TABLE proc_prog_roots
    DROP COLUMN prog_ns;
