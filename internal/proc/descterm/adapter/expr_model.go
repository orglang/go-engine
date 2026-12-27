package adapter

const (
	CloseKind int16 = iota + 1
	WaitKind
	SendKind
	RecvKind
	DataKind
	CaseKind
	LinkKind
	FwdKind
	CallKind
	SpawnKind
	AcquireKind
	AcceptKind
	DetachKind
	ReleaseKind
)

type ExprData struct {
	ExprCK int64          `db:"expr_ck"`
	States []exprStateRow `db:"states"`
}
type MatchData struct {
	PatExpr    string `json:"pat_expr"`
	ContExprCK int64  `json:"cont_expr_ck"`
}

type ExprStateSpec struct {
	ContChnlPH string      `json:"cont_chnl_ph,omitempty"`
	CommChnlPH string      `json:"comm_chnl_ph,omitempty"`
	ValChnlPH  string      `json:"val_chnl_ph,omitempty"`
	DataExpr   string      `json:"data_expr,omitempty"`
	NewChnlPH  string      `json:"new_chnl_ph,omitempty"`
	ContExprCK int64       `json:"cont_expr_ck,omitempty"`
	MatchExprs []MatchData `json:"match_exprs,omitempty"`
	ProcTermQN string      `json:"proc_term_qn,omitempty"`
	X          string      `json:"x,omitempty"`
	Ys         []string    `json:"ys,omitempty"`
	ValChnlPHs []string    `json:"val_chnl_phs,omitempty"`
	NewChnlPHs []string    `json:"new_chnl_phs,omitempty"`
}
