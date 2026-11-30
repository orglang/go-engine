package core

import (
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

func ErrOffsetConflict(got seqnum.ADT) error {
	return fmt.Errorf("communication offset changed concurrently: got %v", got)
}

func ErrMissingComm(id identity.ADT) error {
	return fmt.Errorf("communication missing: %v", id)
}
