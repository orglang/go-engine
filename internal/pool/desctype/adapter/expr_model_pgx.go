package adapter

type ExprKind int

const (
	UnkKind ExprKind = iota
	OneKind
	LinkKind
	TensorKind
	LolliKind
	PlusKind
	WithKind
	UpKind
	DownKind
)

type ExprRef struct {
	ExprCK int64    `db:"expr_ck" json:"expr_ck"`
	K      ExprKind `db:"kind" json:"kind"`
}

type ExprRec struct {
	ExprCK int64
	States []State
}

type State struct {
	ExprCK    int64    `db:"expr_ck"`
	SupExprCK int64    `db:"sup_expr_ck"`
	K         ExprKind `db:"kind"`
	Spec      ExprSpec `db:"spec" fieldopt:"noexpand"`
}

type ExprSpec struct {
	Link   string `json:"link,omitempty"`
	Tensor *Prod  `json:"tensor,omitempty"`
	Lolli  *Prod  `json:"lolli,omitempty"`
	Plus   *Sum   `json:"plus,omitempty"`
	With   *Sum   `json:"with,omitempty"`
	Up     *Shift `json:"up,omitempty"`
	Down   *Shift `json:"down,omitempty"`
}

type Prod struct {
	ValExprCK  int64 `json:"on"`
	ContExprCK int64 `json:"to"`
}

type Sum struct {
	ProcQNs    []string `json:"on"`
	ContExprCK int64    `json:"to"`
}

type Shift struct {
	ContExprCK int64 `json:"to"`
}
