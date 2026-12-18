package adapter

const (

	insertExecRoot = `
INSERT INTO proc_exec_roots (exec_id, exec_rn)
VALUES ($1, $2)
`
	selectExecRootByID = `
SELECT exec_rn
FROM proc_exec_roots
WHERE exec_id = $1
`
	touchExecRootRec = `
WITH touched AS (
    UPDATE proc_exec_roots
    SET exec_rn = exec_rn + 1
    WHERE exec_id = $1 AND exec_rn = $2
    RETURNING exec_id, exec_rn
)
UPDATE proc_exec_evals AS eval
SET exec_rn = touched.exec_rn
FROM touched
WHERE eval.exec_id = touched.exec_id
`
	insertExecEval = `
WITH root AS (
    INSERT INTO proc_exec_roots (exec_id, exec_rn)
    VALUES ($1, $2)
    RETURNING exec_id
)
INSERT INTO proc_exec_evals (eval_id, exec_id, exec_rn, liab_mode)
SELECT $3, root.exec_id, $2, $4
FROM root
	`
	insertImplBind = `
INSERT INTO proc_impl_binds (impl_qn, impl_id, kind)
VALUES ($1, $2, 0)
	`
	selectExecRootPtrsByTermID = `
SELECT exec.exec_id, exec.exec_rn
FROM proc_desc_binds AS term
JOIN proc_impl_binds AS impl ON impl.impl_qn = term.bind_qn
JOIN proc_exec_evals AS exec ON exec.exec_id = impl.impl_id
WHERE term.bind_id = $1
  AND term.kind = 4
ORDER BY exec.exec_id
	`
	insertLinearVar = `
INSERT INTO proc_linear_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	updateExec = `
WITH touched AS (
    UPDATE proc_exec_roots
    SET exec_rn = exec_rn + 1
    WHERE exec_id = @exec_id AND exec_rn = @exec_rn
    RETURNING exec_id, exec_rn
)
UPDATE proc_exec_evals AS eval
SET exec_rn = touched.exec_rn
FROM touched
WHERE eval.exec_id = touched.exec_id
	`
	selectSnapByRootPtr = `
SELECT
    exec.eval_id,
    exec.exec_id,
    CASE WHEN $2 = 0 THEN exec.exec_rn ELSE $2 END AS exec_rn,
    exec.liab_mode,
    (
        SELECT array_agg(row(latest.*))
        FROM (
            SELECT DISTINCT ON (chnl_ph)
                eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side
            FROM proc_linear_vars
            WHERE exec_id = exec.exec_id
              AND eval_id = exec.eval_id
              AND exec_rn <= CASE WHEN $2 = 0 THEN exec.exec_rn ELSE $2 END
            ORDER BY chnl_ph, exec_rn DESC
        ) latest
    ) AS linear_vars
FROM proc_exec_evals exec
WHERE exec.exec_id = $1
  AND ($2 = 0 OR $2 <= exec.exec_rn)
	`
)
