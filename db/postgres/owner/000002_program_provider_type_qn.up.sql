ALTER TABLE pool_prog_roots
    ADD COLUMN provider_type_qn ltree;

UPDATE pool_prog_roots AS root
SET provider_type_qn = binding.prog_qn
FROM pool_type_defs AS type_def
JOIN pool_prog_binds AS binding
    ON binding.prog_id = type_def.type_id
   AND binding.kind = 1
WHERE type_def.prog_id = root.prog_id;

ALTER TABLE proc_prog_roots
    ADD COLUMN provider_type_qn ltree;

UPDATE proc_prog_roots AS root
SET provider_type_qn = binding.prog_qn
FROM proc_type_defs AS type_def
JOIN proc_prog_binds AS binding
    ON binding.prog_id = type_def.type_id
   AND binding.kind = 1
WHERE type_def.prog_id = root.prog_id;
