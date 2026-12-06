package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type TypeRefView struct {
	TypeID identity.ADT `json:"TypeID"`
	DescID identity.ADT `json:"DescID"`
	DescRN seqnum.ADT   `json:"DescRN"`
}

type DefSpecView struct {
	TypeName string `json:"type_name"`
}

type DefSnapView struct {
	TypeRef TypeRefView `json:"ref"`
	DefSpec DefSpecView `json:"spec"`
}

func ViewFromDefSnap(snap desctype.DefSnap) DefSnapView {
	var view DefSnapView
	view.TypeRef.TypeID = snap.TypeID
	view.TypeRef.DescID = snap.DescID
	view.TypeRef.DescRN = snap.DescRN
	view.DefSpec.TypeName = symbol.ConvertToString(snap.TypeQN.Sym())
	return view
}
