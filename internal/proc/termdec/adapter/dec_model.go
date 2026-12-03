package adapter

import termvaradapter "orglang/go-engine/internal/adt/termvar/adapter"

type DecRec struct {
	TermID string `db:"term_id"`
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	SigCK  int64  `db:"sig_ck"`
}
type DecSnap struct {
	TermID    string                  `db:"term_id"`
	DescID    string                  `db:"desc_id"`
	DescRN    int64                   `db:"desc_rn"`
	LiabVar   termvaradapter.VarRec   `db:"liab_var"`
	AssetVars []termvaradapter.VarRec `db:"asset_vars"`
}
