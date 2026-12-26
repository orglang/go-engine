package core

import (
	execcred "orglang/go-engine/internal/agcy/execcred/core"
	"orglang/go-engine/internal/adt/symbol"
)

// SessSpec contains the proof used to authenticate a Cred and create a Session.
type SessSpec struct {
	CredSN symbol.ADT
	Proof  execcred.ProofSpec
}
