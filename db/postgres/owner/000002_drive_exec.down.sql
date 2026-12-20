DROP INDEX IF EXISTS proc_exec_comms_provider_eval_exch_idx;
ALTER TABLE proc_exec_comms
    DROP COLUMN IF EXISTS exch_name,
    DROP COLUMN IF EXISTS client_eval_id,
    DROP COLUMN IF EXISTS provider_eval_id;

DROP TABLE IF EXISTS proc_exec_exchs;
DROP TABLE IF EXISTS proc_exec_imports;

DROP INDEX IF EXISTS pool_exec_comms_provider_eval_exch_idx;
ALTER TABLE pool_exec_comms
    DROP COLUMN IF EXISTS exch_name;

DROP TABLE IF EXISTS pool_exec_exchs;
DROP TABLE IF EXISTS pool_exec_imports;
