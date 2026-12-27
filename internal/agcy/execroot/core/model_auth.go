package core

import (
	execcred "orglang/go-engine/internal/agcy/execcred/core"
)

// SessSpec contains the proof used to authenticate a Cred and create a Session.
type SessSpec struct {
	Proof execcred.ProofSpec
}
