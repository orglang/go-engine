package core

import (
	"errors"
	"fmt"
	"slices"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
)

// Spec is the symbolic, flat signature input. Nested signatures are not
// representable until the language's MultiArr model supports them.
type Spec struct {
	TermName  symbol.ADT
	LiabVar   termvar.VarSpec
	AssetVars []termvar.VarSpec
}

// Rec is the resolved, immutable signature value.
type Rec struct {
	SigCK    contkey.ADT
	TermName symbol.ADT
	ValExprs []termvar.VarRec
	ContExpr termvar.VarRec
}

// LeafContentKey identifies a variable record independently of its position
// in a signature. The root's val_expr_cks/cont_expr_ck fields encode its role.
func LeafContentKey(v termvar.VarRec) (contkey.ADT, []byte, error) {
	return contkey.HashJSON(struct {
		ChnlPH string `json:"chnl_ph"`
		TypeID string `json:"type_id"`
		ExprCK int64  `json:"expr_ck"`
	}{string(v.ChnlPH), v.TypeID.String(), int64(v.ExprCK)})
}

// ContentKey canonicalizes value leaves as an unordered collection while
// preserving the distinct continuation role.
func ContentKey(name symbol.ADT, values []termvar.VarRec, cont termvar.VarRec) (contkey.ADT, []byte, error) {
	if name == symbol.Zero {
		return contkey.Zero, nil, errors.New("empty term name")
	}
	keys := make([]int64, len(values))
	seen := make(map[string]struct{}, len(values)+1)
	for i, v := range values {
		if v.ChnlPH == symbol.Zero || v.TypeID.IsEmpty() || v.ExprCK == 0 {
			return contkey.Zero, nil, fmt.Errorf("invalid value variable at index %d", i)
		}
		if _, ok := seen[string(v.ChnlPH)]; ok {
			return contkey.Zero, nil, fmt.Errorf("duplicate channel placeholder %q", v.ChnlPH)
		}
		seen[string(v.ChnlPH)] = struct{}{}
		k, _, err := LeafContentKey(v)
		if err != nil {
			return contkey.Zero, nil, err
		}
		keys[i] = int64(k)
	}
	if cont.ChnlPH == symbol.Zero || cont.TypeID.IsEmpty() || cont.ExprCK == 0 {
		return contkey.Zero, nil, errors.New("invalid continuation variable")
	}
	if _, ok := seen[string(cont.ChnlPH)]; ok {
		return contkey.Zero, nil, fmt.Errorf("duplicate channel placeholder %q", cont.ChnlPH)
	}
	contKey, _, err := LeafContentKey(cont)
	if err != nil {
		return contkey.Zero, nil, err
	}
	slices.Sort(keys)
	return contkey.HashJSON(struct {
		TermName   string  `json:"term_name"`
		ValExprCKs []int64 `json:"val_expr_cks"`
		ContExprCK int64   `json:"cont_expr_ck"`
	}{string(name), keys, int64(contKey)})
}

// NewRec validates and assigns the root content key.
func NewRec(name symbol.ADT, values []termvar.VarRec, cont termvar.VarRec) (Rec, error) {
	key, _, err := ContentKey(name, values, cont)
	if err != nil {
		return Rec{}, err
	}
	copied := append([]termvar.VarRec(nil), values...)
	return Rec{SigCK: key, TermName: name, ValExprs: copied, ContExpr: cont}, nil
}

// SigRec is the persisted, content-addressed signature record.
type SigRec = Rec
