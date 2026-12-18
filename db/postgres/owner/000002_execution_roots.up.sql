CREATE TABLE pool_exec_roots (
    exec_id varchar PRIMARY KEY,
    exec_rn bigint NOT NULL
);

INSERT INTO pool_exec_roots (exec_id, exec_rn)
SELECT exec_id, exec_rn
FROM pool_exec_evals
WHERE exec_id IS NOT NULL;

CREATE TABLE proc_exec_roots (
    exec_id varchar PRIMARY KEY,
    exec_rn bigint NOT NULL
);

INSERT INTO proc_exec_roots (exec_id, exec_rn)
SELECT exec_id, exec_rn
FROM proc_exec_evals
WHERE exec_id IS NOT NULL;
