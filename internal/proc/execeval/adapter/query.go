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
UPDATE proc_exec_roots
SET exec_rn = exec_rn + 1
WHERE exec_id = $1 AND exec_rn = $2
`
	selectExecImports = `
SELECT alias_name, importee_exec_id
FROM proc_exec_imps
WHERE importer_exec_id = $1
`
	deleteExecImports = `
DELETE FROM proc_exec_imps
WHERE importer_exec_id = $1
`
	insertExecImport = `
INSERT INTO proc_exec_imps (importer_exec_id, alias_name, importee_exec_id)
VALUES ($1, $2, $3)
`
	selectImportTargetExists = `
SELECT EXISTS (SELECT 1 FROM proc_exec_roots WHERE exec_id = $1) AS target_exists
`

	insertExecEval = `
INSERT INTO proc_exec_evals (eval_id, exec_id, term_id)
VALUES ($1, $2, $3)
`
	selectExecRootPtrsByTermID = `
SELECT root.exec_id, root.exec_rn
FROM proc_exec_evals AS eval
JOIN proc_exec_roots AS root ON root.exec_id = eval.exec_id
WHERE eval.term_id = $1
ORDER BY root.exec_id
`
	insertLinearVar = `
INSERT INTO proc_linear_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`
	selectSnapByRootPtr = `
SELECT exec.eval_id, exec.exec_id,
    CASE WHEN $2 = 0 THEN root.exec_rn ELSE $2 END AS exec_rn,
    (SELECT array_agg(row(latest.*))
     FROM (SELECT DISTINCT ON (chnl_ph) eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side
           FROM proc_linear_vars
           WHERE exec_id = exec.exec_id AND eval_id = exec.eval_id
             AND exec_rn <= CASE WHEN $2 = 0 THEN root.exec_rn ELSE $2 END
           ORDER BY chnl_ph, exec_rn DESC) latest) AS linear_vars
FROM proc_exec_evals exec
JOIN proc_exec_roots root ON root.exec_id = exec.exec_id
WHERE exec.exec_id = $1 AND ($2 = 0 OR $2 <= root.exec_rn)
`
)
