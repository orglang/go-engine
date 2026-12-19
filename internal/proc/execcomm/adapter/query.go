package adapter

const (
	updateCommRec = `
UPDATE proc_exec_comms
SET
	offset_nr = CASE WHEN $2 THEN $3 ELSE offset_nr END,
	act_nr = CASE WHEN $4 THEN $5 ELSE act_nr END
WHERE comm_id = $1
	`
	insertActRec = `
INSERT INTO proc_comm_acts (eval_id, comm_id, act_nr, exec_id, exec_rn, chnl_id, kind, expr)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`
	selectSnap = `
WITH acts AS (
    SELECT act.*
    FROM proc_comm_acts act
    WHERE act.comm_id = $1
)
SELECT conn.comm_id, exec.exec_id AS provider_exec_id, exec.exec_rn AS provider_exec_rn,
    conn.offset_nr, conn.act_nr,
    (SELECT array_agg(row(t.*) ORDER BY t.act_nr) FROM acts t WHERE t.act_nr > conn.offset_nr) AS acts
FROM proc_exec_comms conn
JOIN proc_exec_roots exec ON exec.exec_id = conn.provider_exec_id
WHERE conn.comm_id = $1
`
	selectSnapByChannel = `
WITH acts AS (
    SELECT act.*
    FROM proc_comm_acts act
    WHERE act.comm_id = $1 AND act.chnl_id = $2
)
SELECT conn.comm_id, exec.exec_id AS provider_exec_id, exec.exec_rn AS provider_exec_rn,
    conn.offset_nr, conn.act_nr,
    (SELECT array_agg(row(t.*) ORDER BY t.act_nr) FROM acts t WHERE t.act_nr > conn.offset_nr) AS acts
FROM proc_exec_comms conn
JOIN proc_exec_roots exec ON exec.exec_id = conn.provider_exec_id
WHERE conn.comm_id = $1
`
)
