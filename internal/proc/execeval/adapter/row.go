package adapter

type execRootPtrRow struct {
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}

type execRootRow struct {
	ExecRN int64 `db:"exec_rn"`
}
