-- DriveExec aggregate declarations and exchange-scoped communications.

CREATE TABLE pool_exec_imports (
    importer_exec_id varchar NOT NULL,
    alias_name varchar NOT NULL,
    importee_exec_id varchar NOT NULL,
    PRIMARY KEY (importer_exec_id, alias_name)
);

CREATE TABLE pool_exec_exchs (
    exec_id varchar NOT NULL,
    exch_name varchar NOT NULL,
    type_id varchar NOT NULL,
    PRIMARY KEY (exec_id, exch_name)
);

ALTER TABLE pool_exec_comms
    ADD COLUMN exch_name varchar;

CREATE UNIQUE INDEX pool_exec_comms_provider_eval_exch_idx
    ON pool_exec_comms (provider_eval_id, exch_name)
    WHERE exch_name IS NOT NULL;

CREATE TABLE proc_exec_imports (
    importer_exec_id varchar NOT NULL,
    alias_name varchar NOT NULL,
    importee_exec_id varchar NOT NULL,
    PRIMARY KEY (importer_exec_id, alias_name)
);

CREATE TABLE proc_exec_exchs (
    exec_id varchar NOT NULL,
    exch_name varchar NOT NULL,
    type_id varchar NOT NULL,
    PRIMARY KEY (exec_id, exch_name)
);

ALTER TABLE proc_exec_comms
    ADD COLUMN provider_eval_id varchar,
    ADD COLUMN client_eval_id varchar,
    ADD COLUMN exch_name varchar;

CREATE UNIQUE INDEX proc_exec_comms_provider_eval_exch_idx
    ON proc_exec_comms (provider_eval_id, exch_name)
    WHERE provider_eval_id IS NOT NULL AND exch_name IS NOT NULL;
