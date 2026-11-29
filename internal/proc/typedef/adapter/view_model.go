package adapter

import (
	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type TypeRefView struct {
	TypeID identity.ADT `json:"TypeID"`
	ProgID identity.ADT `json:"ProgID"`
	ProgRN seqnum.ADT   `json:"ProgRN"`
}

type DefSpecView struct {
	TypeQN string `json:"type_qn"`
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
	view.DefSpec.TypeQN = uniqsym.ConvertToString(snap.DefSpec.TypeQN)
	return view
}
