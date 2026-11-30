package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type TypeRefView struct {
	TypeID identity.ADT `json:"TypeID"`
	ProgID identity.ADT `json:"ProgID"`
	ProgRN seqnum.ADT   `json:"ProgRN"`
}

type DefSpecView struct {
	TypeName string `json:"type_name"`
}

type DefSnapView struct {
	TypeRef TypeRefView `json:"ref"`
	DefSpec DefSpecView `json:"spec"`
}

func ViewFromDefSnap(snap typedef.DefSnap) DefSnapView {
	var view DefSnapView
	view.TypeRef.TypeID = snap.TypeID
	view.TypeRef.ProgID = snap.ProgRef.ProgID
	view.TypeRef.ProgRN = snap.ProgRef.ProgRN
	view.DefSpec.TypeName = symbol.ConvertToString(snap.DefSpec.TypeName)
	return view
}
