package adapter

const (
	insertCommRec = `
INSERT INTO pool_exec_comms (
	comm_id,
	provider_exec_id,
	provider_exec_rn,
	provider_eval_id,
	client_exec_id,
	client_exec_rn,
	client_eval_id,
	offset_nr,
	act_nr
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	updateCommRec = `
UPDATE pool_exec_comms
SET
	offset_nr = CASE WHEN $2 THEN $3 ELSE offset_nr END,
	act_nr = CASE WHEN $4 THEN $5 ELSE act_nr END
WHERE comm_id = $1
	`
	insertActRec = `
INSERT INTO pool_comm_acts
(eval_id, comm_id, act_nr, exec_id, exec_rn, chnl_id, kind, expr)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`

	selectSnap = `
WITH acts AS (
    SELECT act.eval_id, act.comm_id, act.act_nr, act.exec_id, act.exec_rn, act.chnl_id, act.kind, act.expr
    FROM pool_comm_acts act WHERE act.comm_id = $1
)
SELECT conn.comm_id, conn.provider_exec_id, exec.exec_rn AS provider_exec_rn,
    conn.offset_nr, conn.act_nr,
    (SELECT array_agg(row(t.*) ORDER BY t.act_nr) FROM acts t WHERE t.act_nr > conn.offset_nr) AS acts
FROM pool_exec_comms conn
JOIN pool_exec_roots exec ON exec.exec_id = conn.provider_exec_id
WHERE conn.comm_id = $1
`

	selectSnapByChannel = `
WITH acts AS (
    SELECT act.eval_id, act.comm_id, act.act_nr, act.exec_id, act.exec_rn, act.chnl_id, act.kind, act.expr
    FROM pool_comm_acts act WHERE act.comm_id = $1 AND act.chnl_id = $2
)
SELECT conn.comm_id, conn.provider_exec_id, exec.exec_rn AS provider_exec_rn,
    conn.offset_nr, conn.act_nr,
    (SELECT array_agg(row(t.*) ORDER BY t.act_nr) FROM acts t WHERE t.act_nr > conn.offset_nr) AS acts
FROM pool_exec_comms conn
JOIN pool_exec_roots exec ON exec.exec_id = conn.provider_exec_id
WHERE conn.comm_id = $1
`
)
