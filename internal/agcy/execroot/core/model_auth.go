package core

import (
	"orglang/go-engine/internal/adt/symbol"
	execcred "orglang/go-engine/internal/agcy/execcred/core"
)

// SessSpec contains the proof used to authenticate a Cred and create a Session.
type SessSpec struct {
	CredSN symbol.ADT
	Proof  execcred.ProofSpec
}
