package adapter

type execEvalPtrRow struct {
	EvalID string `db:"eval_id"`
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}
