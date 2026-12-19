ALTER TABLE pool_exec_evals ADD COLUMN term_id varchar;
UPDATE pool_exec_evals AS eval
SET term_id = term.bind_id
FROM pool_impl_binds AS impl
JOIN pool_desc_binds AS term ON term.bind_qn = impl.impl_qn AND term.kind = 4
WHERE impl.impl_id = eval.exec_id;
ALTER TABLE pool_exec_evals ALTER COLUMN term_id SET NOT NULL;

ALTER TABLE proc_exec_evals ADD COLUMN term_id varchar;
UPDATE proc_exec_evals AS eval
SET term_id = term.bind_id
FROM proc_impl_binds AS impl
JOIN proc_desc_binds AS term ON term.bind_qn = impl.impl_qn AND term.kind = 4
WHERE impl.impl_id = eval.exec_id;
ALTER TABLE proc_exec_evals ALTER COLUMN term_id SET NOT NULL;

CREATE INDEX pool_exec_evals_term_id_idx ON pool_exec_evals (term_id);
CREATE INDEX proc_exec_evals_term_id_idx ON proc_exec_evals (term_id);

ALTER TABLE pool_exec_comms ADD COLUMN provider_eval_id varchar;
ALTER TABLE pool_exec_comms ADD COLUMN client_eval_id varchar;
UPDATE pool_exec_comms AS comm
SET provider_eval_id = (
    SELECT variable.eval_id
    FROM pool_exec_vars AS variable
    WHERE variable.exec_id = comm.provider_exec_id AND variable.comm_id = comm.comm_id
    LIMIT 1
),
client_eval_id = (
    SELECT variable.eval_id
    FROM pool_exec_vars AS variable
    WHERE variable.exec_id = comm.client_exec_id AND variable.comm_id = comm.comm_id
    LIMIT 1
);
ALTER TABLE pool_exec_comms ALTER COLUMN provider_eval_id SET NOT NULL;
ALTER TABLE pool_exec_comms ALTER COLUMN client_eval_id SET NOT NULL;
