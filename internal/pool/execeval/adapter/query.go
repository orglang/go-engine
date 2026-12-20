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
	selectExecImports = `
SELECT alias_name, importee_exec_id
FROM pool_exec_imps
WHERE importer_exec_id = $1
`
	deleteExecImports = `
DELETE FROM pool_exec_imps
WHERE importer_exec_id = $1
`
	insertExecImport = `
INSERT INTO pool_exec_imps (importer_exec_id, alias_name, importee_exec_id)
VALUES ($1, $2, $3)
`
	selectImportTargetExists = `
SELECT EXISTS (SELECT 1 FROM pool_exec_roots WHERE exec_id = $1) AS target_exists
`

	insertExecEval = `
INSERT INTO pool_exec_evals (eval_id, exec_id, term_id)
VALUES ($1, $2, $3)
	`
	selectSnapByEvalPtr = `
SELECT eval.eval_id, eval.exec_id, exec_root.exec_rn,
    (SELECT array_agg(row(struct_var.*)) FROM pool_struct_vars AS struct_var
     WHERE struct_var.exec_id = eval.exec_id AND struct_var.eval_id = eval.eval_id) AS struct_vars,
    (SELECT array_agg(row(linear_var.*)) FROM pool_linear_vars AS linear_var
     WHERE linear_var.exec_id = eval.exec_id AND linear_var.eval_id = eval.eval_id) AS linear_vars
FROM pool_exec_evals AS eval
JOIN pool_exec_roots AS exec_root ON exec_root.exec_id = eval.exec_id
WHERE eval.exec_id = $1 AND eval.eval_id = $2
`
	selectSnapByQN = `
SELECT sem.exec_id AS "sem.exec_id", root.exec_rn AS "sem.exec_rn",
    struct_var.eval_id, struct_var.exec_id, struct_var.exec_rn, struct_var.comm_id, struct_var.chnl_id,
    struct_var.chnl_ph, struct_var.expr_ck, struct_var.side,
    linear_var.eval_id, linear_var.exec_id, linear_var.exec_rn, linear_var.comm_id, linear_var.chnl_id,
    linear_var.chnl_ph, linear_var.expr_ck, linear_var.side
FROM pool_exec_evals sem
JOIN pool_exec_roots root ON root.exec_id = sem.exec_id
JOIN pool_desc_binds term ON term.bind_id = sem.term_id AND term.kind = 4
LEFT JOIN pool_struct_vars struct_var
    ON struct_var.exec_id = sem.exec_id AND struct_var.eval_id = sem.eval_id AND struct_var.side = 1
LEFT JOIN pool_linear_vars linear_var
    ON linear_var.exec_id = sem.exec_id AND linear_var.eval_id = sem.eval_id AND linear_var.side = 1
WHERE term.bind_qn = $1
  AND (struct_var.eval_id IS NOT NULL OR linear_var.eval_id IS NOT NULL)
ORDER BY GREATEST(COALESCE(struct_var.exec_rn, 0), COALESCE(linear_var.exec_rn, 0)) DESC
LIMIT 1
`
	selectEvalPtrsByTermID = `
SELECT eval.eval_id, root.exec_id, root.exec_rn
FROM pool_exec_evals AS eval
JOIN pool_exec_roots AS root ON root.exec_id = eval.exec_id
WHERE eval.term_id = $1
ORDER BY root.exec_id
`
)
