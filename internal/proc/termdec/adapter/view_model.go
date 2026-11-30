package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type TermRefView struct {
	TermID identity.ADT `json:"TermID"`
	DescID identity.ADT `json:"DescID"`
	DescRN seqnum.ADT   `json:"DescRN"`
}

type DecSnapView struct {
	TermRef TermRefView `json:"ref"`
}

func ViewFromDecSnap(snap termdec.DecSnap) DecSnapView {
	var view DecSnapView
	view.TermRef.TermID = snap.TermID
	view.TermRef.DescID = snap.DescRef.DescID
	view.TermRef.DescRN = snap.DescRef.DescRN
	return view
}
