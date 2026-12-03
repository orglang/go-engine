-- Term declarations now reference immutable, content-addressed signature roots.
-- Definition expressions remain attached to declarations through expr_ck.
DROP TABLE IF EXISTS pool_desc_terms;
DROP TABLE IF EXISTS proc_desc_terms;

CREATE TABLE pool_term_sigs (
    sig_ck bigint UNIQUE NOT NULL,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE pool_term_decs (
    term_id varchar UNIQUE NOT NULL,
    desc_id varchar NOT NULL,
    sig_ck bigint NOT NULL,
    expr_ck bigint
);

CREATE TABLE proc_term_sigs (
    sig_ck bigint UNIQUE NOT NULL,
    kind smallint NOT NULL,
    spec jsonb NOT NULL
);

CREATE TABLE proc_term_decs (
    term_id varchar UNIQUE NOT NULL,
    desc_id varchar NOT NULL,
    sig_ck bigint NOT NULL,
    expr_ck bigint
);
