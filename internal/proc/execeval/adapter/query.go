package adapter

const (
	insertExecEval = `
		INSERT INTO proc_exec_evals (exec_id, exec_rn, liab_mode)
		VALUES ($1, $2, $3)
	`
	insertBind     = `
INSERT INTO proc_binds (
    impl_id, chnl_ph, chnl_id, state_id, impl_rn
) VALUES (
    @impl_id, @chnl_ph, @chnl_id, @state_id, @impl_rn
)
`
	updateExec = `
UPDATE proc_exec_evals
SET exec_rn = @exec_rn + 1
WHERE exec_id = @exec_id
    AND exec_rn = @exec_rn
`
	selectChnls = `
WITH bnds AS NOT MATERIALIZED (
    SELECT DISTINCT ON (chnl_ph)
        *
    FROM proc_bnds
    WHERE proc_id = 'proc1'
    ORDER BY chnl_ph, abs(rev) DESC
), liabs AS NOT MATERIALIZED (
    SELECT DISTINCT ON (proc_id)
        *
    FROM pool_liabs
    WHERE proc_id = 'proc1'
    ORDER BY proc_id, abs(rev) DESC
)
SELECT
    bnd.*,
    prvd.desc_id
FROM bnds bnd
LEFT JOIN liabs liab
    ON liab.proc_id = bnd.proc_id
LEFT JOIN pool_exec_evals prvd
    ON prvd.desc_id = liab.desc_id
`
)
