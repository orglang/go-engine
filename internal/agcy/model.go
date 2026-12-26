// Package agcy defines the AgcyRoot identity aggregate.
package agcy

import (
	"time"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	execsess "orglang/go-engine/internal/agcy/execsess/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// AgcyRef identifies an AgcyRoot by its stable internal identity and revision.
type AgcyRef struct {
	execroot.RootPtr
}

// AgcySpec contains the initial credentials for a new AgcyRoot.
type AgcySpec struct {
	Creds []execcred.CredSpec
}

// AgcyRec is the current state of one human identity aggregate.
// Creds and Sessions are child entities and share the aggregate's ExecRN.
type AgcyRec struct {
	execroot.RootRec
	Creds    []execcred.CredRec
	Sessions []execsess.SessionRec
}

// New creates an AgcyRoot and its initial credentials from a specification.
func New(spec AgcySpec, createdAt time.Time) (AgcyRec, error) {
	rec := AgcyRec{
		RootRec:  execroot.RootRec{RootPtr: execroot.New()},
		Creds:    make([]execcred.CredRec, 0, len(spec.Creds)),
		Sessions: []execsess.SessionRec{},
	}
	for _, credSpec := range spec.Creds {
		cred, err := execcred.New(credSpec, createdAt)
		if err != nil {
			return AgcyRec{}, err
		}
		rec.Creds = append(rec.Creds, cred)
	}
	return rec, nil
}

// ValidateRevision checks the expected optimistic-concurrency revision.
func (rec AgcyRec) ValidateRevision(expected seqnum.ADT) error {
	if rec.ExecRN != expected {
		return ErrConcurrentModification
	}
	return nil
}
