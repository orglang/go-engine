package adapter

const (
	insertRootRecQuery     = "INSERT INTO agcy_roots (agcy_id, agcy_rn, agcy_sn) VALUES ($1, $2, $3)"
	selectRootRecQuery     = "SELECT agcy_id, agcy_rn, agcy_sn FROM agcy_roots WHERE agcy_id = $1"
	selectRootRecBySNQuery = "SELECT agcy_id, agcy_rn, agcy_sn FROM agcy_roots WHERE lower(agcy_sn) = lower($1)"
	touchRootRecQuery      = "UPDATE agcy_roots SET agcy_rn = agcy_rn + 1 WHERE agcy_id = $1 AND agcy_rn = $2"
	updateRootSNQuery      = "UPDATE agcy_roots SET agcy_sn = $2 WHERE agcy_id = $1"
)
