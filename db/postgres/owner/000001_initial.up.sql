CREATE EXTENSION IF NOT EXISTS ltree;

CREATE TABLE pool_desc_roots (
    desc_id varchar PRIMARY KEY,
    desc_rn bigint NOT NULL
);

CREATE TABLE pool_desc_binds (
    bind_qn ltree NOT NULL UNIQUE,
    bind_id varchar NOT NULL,
    kind smallint NOT NULL
);

CREATE TABLE pool_desc_imps (
    importer_desc_id varchar NOT NULL,
    importee_desc_id varchar NOT NULL,
    importee_desc_rn bigint NOT NULL,
    PRIMARY KEY (importer_desc_id, importee_desc_id)
);

CREATE INDEX pool_bind_qn_gist_idx ON pool_desc_binds USING GIST (bind_qn);

CREATE TABLE pool_desc_types (
    type_id varchar UNIQUE,
    desc_id varchar NOT NULL,
    sig_ck bigint,
    expr_ck bigint
);

CREATE TABLE pool_type_exprs (
    expr_ck bigint UNIQUE,
    sup_expr_ck bigint,
    kind smallint,
    spec jsonb
);

CREATE TABLE pool_type_sigs (
    sig_ck bigint PRIMARY KEY,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE pool_term_sigs (
    sig_ck bigint UNIQUE NOT NULL,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE pool_desc_terms (
    term_id varchar UNIQUE NOT NULL,
    desc_id varchar NOT NULL,
    sig_ck bigint,
    expr_ck bigint
);

CREATE TABLE pool_term_exprs (
    expr_ck bigint UNIQUE,
    sup_expr_ck bigint,
    kind smallint,
    spec jsonb
);

CREATE TABLE pool_impl_binds (
    impl_qn ltree UNIQUE,
    impl_id varchar,
    kind smallint
);

CREATE INDEX pool_impl_qn_gist_idx ON pool_impl_binds USING GIST (impl_qn);

CREATE TABLE pool_exec_roots (
    exec_id varchar PRIMARY KEY,
    exec_rn bigint NOT NULL
);

CREATE TABLE pool_exec_evals (
    eval_id varchar UNIQUE NOT NULL,
    exec_id varchar NOT NULL,
    term_id varchar NOT NULL
);

CREATE INDEX pool_exec_evals_exec_id_idx ON pool_exec_evals (exec_id);
CREATE INDEX pool_exec_evals_term_id_idx ON pool_exec_evals (term_id);

CREATE TABLE pool_exec_vars (
    eval_id varchar,
    exec_id varchar,
    exec_rn bigint,
    comm_id varchar,
    chnl_id varchar,
    chnl_ph varchar,
    expr_ck bigint,
    side smallint
);

CREATE TABLE pool_struct_vars (
) INHERITS (pool_exec_vars);

CREATE TABLE pool_linear_vars (
) INHERITS (pool_exec_vars);

CREATE TABLE pool_exec_imps (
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

CREATE TABLE pool_exec_comms (
    comm_id varchar UNIQUE,
    provider_exec_id varchar NOT NULL,
    provider_exec_rn bigint NOT NULL,
    provider_eval_id varchar NOT NULL,
    exch_name varchar,
    client_exec_id varchar NOT NULL,
    client_exec_rn bigint NOT NULL,
    client_eval_id varchar NOT NULL,
    offset_nr bigint,
    act_nr bigint
);

CREATE UNIQUE INDEX pool_exec_comms_provider_eval_exch_idx
    ON pool_exec_comms (provider_eval_id, exch_name)
    WHERE exch_name IS NOT NULL;

CREATE TABLE pool_comm_acts (
    eval_id varchar NOT NULL,
    comm_id varchar,
    act_nr bigint,
    exec_id varchar,
    exec_rn bigint,
    chnl_id varchar,
    kind smallint,
    expr jsonb
);

CREATE TABLE proc_desc_roots (
    desc_id varchar PRIMARY KEY,
    desc_rn bigint NOT NULL
);

CREATE TABLE proc_desc_binds (
    bind_qn ltree NOT NULL UNIQUE,
    bind_id varchar NOT NULL,
    kind smallint NOT NULL
);

CREATE TABLE proc_desc_imps (
    importer_desc_id varchar NOT NULL,
    importee_desc_id varchar NOT NULL,
    importee_desc_rn bigint NOT NULL,
    PRIMARY KEY (importer_desc_id, importee_desc_id)
);

CREATE INDEX proc_bind_qn_gist_idx ON proc_desc_binds USING GIST (bind_qn);

CREATE TABLE proc_desc_types (
    type_id varchar UNIQUE,
    desc_id varchar NOT NULL,
    sig_ck bigint,
    expr_ck bigint
);

CREATE TABLE proc_type_exprs (
    expr_ck bigint UNIQUE,
    sup_expr_ck bigint,
    kind smallint,
    spec jsonb
);

CREATE TABLE proc_type_sigs (
    sig_ck bigint PRIMARY KEY,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE proc_term_sigs (
    sig_ck bigint UNIQUE NOT NULL,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE proc_desc_terms (
    term_id varchar UNIQUE NOT NULL,
    desc_id varchar NOT NULL,
    sig_ck bigint,
    expr_ck bigint
);

CREATE TABLE proc_term_exprs (
    expr_ck bigint UNIQUE,
    sup_expr_ck bigint,
    kind smallint,
    spec jsonb
);

CREATE TABLE proc_impl_binds (
    impl_qn ltree UNIQUE,
    impl_id varchar,
    kind smallint
);

CREATE INDEX proc_impl_qn_gist_idx ON proc_impl_binds USING GIST (impl_qn);

CREATE TABLE proc_exec_roots (
    exec_id varchar PRIMARY KEY,
    exec_rn bigint NOT NULL
);

CREATE TABLE proc_exec_evals (
    eval_id varchar UNIQUE NOT NULL,
    exec_id varchar NOT NULL,
    term_id varchar NOT NULL
);

CREATE INDEX proc_exec_evals_exec_id_idx ON proc_exec_evals (exec_id);
CREATE INDEX proc_exec_evals_term_id_idx ON proc_exec_evals (term_id);

CREATE TABLE proc_exec_vars (
    eval_id varchar,
    exec_id varchar,
    exec_rn bigint,
    comm_id varchar,
    chnl_id varchar,
    chnl_ph varchar,
    expr_ck bigint,
    side smallint
);

CREATE TABLE proc_struct_vars (
) INHERITS (proc_exec_vars);

CREATE TABLE proc_linear_vars (
) INHERITS (proc_exec_vars);

CREATE TABLE proc_exec_imps (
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

CREATE TABLE proc_exec_comms (
    comm_id varchar UNIQUE,
    provider_exec_id varchar NOT NULL,
    provider_exec_rn bigint NOT NULL,
    provider_eval_id varchar,
    exch_name varchar,
    client_exec_id varchar NOT NULL,
    client_exec_rn bigint NOT NULL,
    client_eval_id varchar,
    offset_nr bigint,
    act_nr bigint
);

CREATE UNIQUE INDEX proc_exec_comms_provider_eval_exch_idx
    ON proc_exec_comms (provider_eval_id, exch_name)
    WHERE provider_eval_id IS NOT NULL AND exch_name IS NOT NULL;

CREATE TABLE proc_comm_acts (
    eval_id varchar NOT NULL,
    comm_id varchar,
    act_nr bigint,
    exec_id varchar,
    exec_rn bigint,
    chnl_id varchar,
    kind smallint,
    expr jsonb
);

CREATE TABLE agcy_roots (
    agcy_id varchar PRIMARY KEY,
    agcy_rn bigint NOT NULL CHECK (agcy_rn > 0),
    agcy_sn varchar NOT NULL CHECK (agcy_sn <> '')
);

CREATE UNIQUE INDEX agcy_roots_agcy_sn_lower_idx
    ON agcy_roots (lower(agcy_sn));
