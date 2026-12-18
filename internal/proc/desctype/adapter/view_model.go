package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type TypePtrView struct {
	TypeID identity.ADT `json:"TypeID"`
	DescID identity.ADT `json:"DescID"`
	DescRN seqnum.ADT   `json:"DescRN"`
}

type DefSpecView struct {
	TypeName string `json:"type_name"`
}

type DefSnapView struct {
	TypePtr TypePtrView `json:"ref"`
	DefSpec DefSpecView `json:"spec"`
}

func ViewFromDefSnap(snap desctype.DefSnap) DefSnapView {
	var view DefSnapView
	view.TypePtr.TypeID = snap.TypeID
	view.TypePtr.DescID = snap.DescID
	view.TypePtr.DescRN = snap.DescRN
	view.DefSpec.TypeName = symbol.ConvertToString(snap.TypeQN.Sym())
	return view
}
