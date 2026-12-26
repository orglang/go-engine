// Package core defines the AgcyRoot identity aggregate.
package core

import (
	"time"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	execsess "orglang/go-engine/internal/agcy/execsess/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// AgcyRec is the current state of one human identity aggregate.
// Creds and Sessions are child entities and share the aggregate's ExecRN.
type AgcyRec struct {
	execroot.RootRec
	Creds    []execcred.Cred
	Sessions []execsess.Session
}

// ValidateRevision checks the expected optimistic-concurrency revision.
func (rec AgcyRec) ValidateRevision(expected seqnum.ADT) error {
	if rec.ExecRN != expected {
		return ErrConcurrentModification
	}
	return nil
}

// NewWithPassword creates an AgcyRoot with its initial Password Cred.
func NewWithPassword(password string, createdAt time.Time) (AgcyRec, error) {
	cred, err := execcred.NewPassword(password, createdAt)
	if err != nil {
		return AgcyRec{}, err
	}
	rec := New()
	rec.Creds = append(rec.Creds, cred)
	return rec, nil
}

// New creates an empty AgcyRoot with a new shared aggregate identity.
func New() AgcyRec {
	return AgcyRec{
		RootRec: execroot.RootRec{RootPtr: execroot.New()},
		Creds:    []execcred.Cred{},
		Sessions: []execsess.Session{},
	}
}
