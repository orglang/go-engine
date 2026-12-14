package adapter

type ExprKind int

const (
	NonExpr ExprKind = iota
	CloseExpr
	WaitExpr
	SendExpr
	RecvExpr
	DataExpr
	CaseExpr
	LinkExpr
	SpawnExpr
	FwdExpr
)

type ExprSpec struct {
	K     ExprKind   `json:"k"`
	Close *CloseSpec `json:"close,omitempty"`
	Wait  *WaitSpec  `json:"wait,omitempty"`
	Send  *SendSpec  `json:"send,omitempty"`
	Recv  *RecvSpec  `json:"recv,omitempty"`
	Data  *DataSpec  `json:"data,omitempty"`
	Case  *CaseSpec  `json:"case,omitempty"`
	Fwd   *FwdSpec   `json:"fwd,omitempty"`
}

type ExprRec struct {
	K     ExprKind  `json:"k"`
	Close *CloseRec `json:"close,omitempty"`
	Wait  *WaitRec  `json:"wait,omitempty"`
	Send  *SendRec  `json:"send,omitempty"`
	Recv  *RecvRec  `json:"recv,omitempty"`
	Data  *DataRec  `json:"data,omitempty"`
	Case  *CaseRec  `json:"case,omitempty"`
	Fwd   *FwdRec   `json:"fwd,omitempty"`
}

type CloseSpec struct {
	X string `json:"x"`
}
type CloseRec struct {
	X string `json:"x"`
}

type WaitSpec struct {
	X      string   `json:"x"`
	ContES ExprSpec `json:"cont"`
}
type WaitRec struct {
	X      string   `json:"x"`
	ContES ExprSpec `json:"cont"`
}

type SendSpec struct {
	X string `json:"x"`
	Y string `json:"y"`
}
type SendRec struct {
	X         string `json:"x"`
	A         string `json:"a"`
	B         string `json:"b"`
	CommID    string `json:"comm_id"`
	ValExprCK int64  `json:"val_expr_ck"`
}

type RecvSpec struct {
	X      string   `json:"x"`
	Y      string   `json:"y"`
	ContES ExprSpec `json:"cont"`
}
type RecvRec struct {
	X      string   `json:"x"`
	A      string   `json:"a"`
	Y      string   `json:"y"`
	ContES ExprSpec `json:"cont"`
}

type DataSpec struct {
	X          string   `json:"x"`
	DataExpr   string   `json:"data_expr"`
	DataExprCK int64    `json:"data_expr_ck"`
	ContES     ExprSpec `json:"cont"`
}
type DataRec struct {
	X          string `json:"x"`
	A          string `json:"a"`
	DataExpr   string `json:"data_expr"`
	DataExprCK int64  `json:"data_expr_ck"`
}

type CaseSpec struct {
	X          string      `json:"x"`
	MatchExprs []MatchSpec `json:"match_exprs"`
}
type CaseRec struct {
	X          string     `json:"x"`
	A          string     `json:"a"`
	MatchExprs []MatchRec `json:"match_exprs"`
}

type MatchSpec struct {
	PatExpr string   `json:"pat_expr"`
	ContES  ExprSpec `json:"cont_expr"`
}
type MatchRec struct {
	PatExpr   string   `json:"pat_expr"`
	PatExprCK int64    `json:"pat_expr_ck"`
	ContES    ExprSpec `json:"cont_expr"`
}

type FwdSpec struct {
	X string `json:"x"`
	Y string `json:"y"`
}
type FwdRec struct {
	X string `json:"x"`
	B string `json:"b"`
}
