// Package core defines the AgcyRoot identity aggregate.
package core

import (
	adtroot "orglang/go-engine/internal/adt/execroot/core"
	execcred "orglang/go-engine/internal/agcy/execcred/core"
	execsess "orglang/go-engine/internal/agcy/execsess/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// AgcySpec contains the requested credential changes for an AgcyRoot.
type AgcySpec struct {
	Creds []execcred.CredSpec
}

// AgcyRec is the current state of one human identity aggregate.
// Creds and Sessions are child entities and share the aggregate's ExecRN.
type AgcyRec struct {
	adtroot.RootRec
	Creds    []execcred.CredRec
	Sessions []execsess.SessRec
}

// New creates an empty AgcyRoot aggregate.
func New() AgcyRec {
	return AgcyRec{
		RootRec:  adtroot.RootRec{RootPtr: adtroot.New()},
		Creds:    []execcred.CredRec{},
		Sessions: []execsess.SessRec{},
	}
}

// ValidateRevision checks the expected optimistic-concurrency revision.
func (rec AgcyRec) ValidateRevision(expected seqnum.ADT) error {
	if rec.ExecRN != expected {
		return ErrConcurrentModification
	}
	return nil
}
