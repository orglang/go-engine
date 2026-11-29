ALTER TABLE pool_prog_roots
    ADD COLUMN prog_ns varchar NOT NULL DEFAULT '';

UPDATE pool_prog_roots
SET prog_ns = CASE
    WHEN provider_type_qn IS NULL THEN ''
    ELSE subpath(provider_type_qn, 0, nlevel(provider_type_qn) - 1)::text
END;

ALTER TABLE pool_prog_roots
    DROP COLUMN provider_type_qn,
    ALTER COLUMN prog_ns DROP DEFAULT;

COMMENT ON COLUMN pool_prog_roots.prog_ns IS
    'Namespace owned by this Program; Type Definition names are qualified within it.';

ALTER TABLE proc_prog_roots
    ADD COLUMN prog_ns varchar NOT NULL DEFAULT '';

UPDATE proc_prog_roots
SET prog_ns = CASE
    WHEN provider_type_qn IS NULL THEN ''
    ELSE subpath(provider_type_qn, 0, nlevel(provider_type_qn) - 1)::text
END;

ALTER TABLE proc_prog_roots
    DROP COLUMN provider_type_qn,
    ALTER COLUMN prog_ns DROP DEFAULT;

COMMENT ON COLUMN proc_prog_roots.prog_ns IS
    'Namespace owned by this Program; Type Definition names are qualified within it.';
