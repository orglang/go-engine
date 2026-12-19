package adapter

const (

	insertExecRoot = `
INSERT INTO pool_exec_roots (exec_id, exec_rn)
VALUES ($1, $2)
`
	selectExecRootByID = `
SELECT exec_rn
FROM pool_exec_roots
WHERE exec_id = $1
`
	touchExecRoot = `
UPDATE pool_exec_roots
SET exec_rn = exec_rn + 1
WHERE exec_id = $1
  AND exec_rn = $2
	`
	insertExecEval = `
INSERT INTO pool_exec_evals (eval_id, exec_id, exec_rn, liab_mode)
VALUES ($1, $2, $3, $4)
	`
	insertImplBind = `
INSERT INTO pool_impl_binds (impl_qn, impl_id, kind)
VALUES ($1, $2, 0)
`
	selectSnapByRootPtr = `
WITH struct_vars AS (
    SELECT var.eval_id, var.exec_id, var.exec_rn, var.comm_id, var.chnl_id, var.chnl_ph, var.expr_ck, var.side
    FROM pool_struct_vars var WHERE exec_id = $1 AND eval_id = (SELECT eval_id FROM pool_exec_evals WHERE exec_id = $3)
), linear_vars AS (
    SELECT var.eval_id, var.exec_id, var.exec_rn, var.comm_id, var.chnl_id, var.chnl_ph, var.expr_ck, var.side
    FROM pool_linear_vars var WHERE exec_id = $2 AND eval_id = (SELECT eval_id FROM pool_exec_evals WHERE exec_id = $3)
)
SELECT exec.eval_id, exec.exec_id, root.exec_rn, exec.liab_mode,
    (SELECT array_agg(row(r.*)) FROM struct_vars r) AS struct_vars,
    (SELECT array_agg(row(r.*)) FROM linear_vars r) AS linear_vars
FROM pool_exec_evals exec
JOIN pool_exec_roots root ON root.exec_id = exec.exec_id
WHERE exec.exec_id = $3
`
	selectSnapByQN = `
SELECT sem.exec_id AS "sem.exec_id", sem.exec_rn AS "sem.exec_rn", exec.liab_mode,
    struct_var.eval_id, struct_var.exec_id, struct_var.exec_rn, struct_var.comm_id, struct_var.chnl_id,
    struct_var.chnl_ph, struct_var.expr_ck, struct_var.side,
    linear_var.eval_id, linear_var.exec_id, linear_var.exec_rn, linear_var.comm_id, linear_var.chnl_id,
    linear_var.chnl_ph, linear_var.expr_ck, linear_var.side
FROM pool_exec_evals sem
JOIN pool_exec_evals exec ON exec.exec_id = sem.exec_id
JOIN pool_struct_vars struct_var ON struct_var.exec_id = sem.exec_id AND struct_var.eval_id = sem.eval_id AND struct_var.side = 1 AND exec.liab_mode = 1
JOIN pool_linear_vars linear_var ON linear_var.exec_id = sem.exec_id AND linear_var.eval_id = sem.eval_id AND linear_var.side = 1 AND exec.liab_mode = 2
JOIN pool_impl_binds bind ON bind.impl_id = sem.exec_id
WHERE bind.impl_qn = $1
ORDER BY struct_var.exec_rn DESC, linear_var.exec_rn DESC
LIMIT 1
`
	selectExecRootPtrsByTermID = `
SELECT root.exec_id, root.exec_rn
FROM pool_desc_binds AS term
JOIN pool_impl_binds AS impl ON impl.impl_qn = term.bind_qn
JOIN pool_exec_roots AS root ON root.exec_id = impl.impl_id
WHERE term.bind_id = $1
  AND term.kind = 4
ORDER BY root.exec_id
`
)
