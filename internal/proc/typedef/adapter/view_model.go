package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	typedef "orglang/go-engine/internal/proc/typedef/core"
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

func ViewFromDefSnap(snap typedef.DefSnap) DefSnapView {
	var view DefSnapView
	view.TypeRef.TypeID = snap.TypeID
	view.TypeRef.DescID = snap.DescRef.DescID
	view.TypeRef.DescRN = snap.DescRef.DescRN
	view.DefSpec.TypeName = symbol.ConvertToString(snap.DefSpec.TypeName)
	return view
}
