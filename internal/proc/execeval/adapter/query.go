package adapter

const (
	insertExecEval = `
INSERT INTO proc_exec_evals (exec_id, exec_rn, liab_mode)
VALUES ($1, $2, $3)
	`
	insertLinearVar = `
INSERT INTO proc_linear_vars (exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side)
VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	updateExec = `
UPDATE proc_exec_evals
SET exec_rn = @exec_rn + 1
WHERE exec_id = @exec_id
    AND exec_rn = @exec_rn
	`
	selectSnapByRef = `
SELECT
    exec.exec_id,
    CASE WHEN $2 = 0 THEN exec.exec_rn ELSE $2 END AS exec_rn,
    exec.liab_mode,
    (
        SELECT array_agg(row(latest.*))
        FROM (
            SELECT DISTINCT ON (chnl_ph)
                exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side
            FROM proc_linear_vars
            WHERE exec_id = exec.exec_id
              AND exec_rn <= CASE WHEN $2 = 0 THEN exec.exec_rn ELSE $2 END
            ORDER BY chnl_ph, exec_rn DESC
        ) latest
    ) AS linear_vars
FROM proc_exec_evals exec
WHERE exec.exec_id = $1
  AND ($2 = 0 OR $2 <= exec.exec_rn)
	`
)
