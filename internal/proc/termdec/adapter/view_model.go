package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type TermRefView struct {
	TermID identity.ADT `json:"TermID"`
	ProgID identity.ADT `json:"ProgID"`
	ProgRN seqnum.ADT   `json:"ProgRN"`
}

type DecSnapView struct {
	TermRef TermRefView `json:"ref"`
}

func ViewFromDecSnap(snap termdec.DecSnap) DecSnapView {
	var view DecSnapView
	view.TermRef.TermID = snap.TermID
	view.TermRef.ProgID = snap.ProgRef.ProgID
	view.TermRef.ProgRN = snap.ProgRef.ProgRN
	return view
}
