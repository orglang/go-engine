CREATE TABLE agcy_roots (
    agcy_id varchar PRIMARY KEY,
    agcy_rn bigint NOT NULL CHECK (agcy_rn > 0),
    agcy_sn varchar NOT NULL CHECK (agcy_sn <> '')
);

CREATE UNIQUE INDEX agcy_roots_agcy_sn_lower_idx
    ON agcy_roots (lower(agcy_sn));
