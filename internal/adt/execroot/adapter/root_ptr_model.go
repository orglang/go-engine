package adapter

type RootPtr struct {
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}
