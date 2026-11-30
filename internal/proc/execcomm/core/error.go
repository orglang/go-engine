package core

import (
	"fmt"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

func ErrOffsetConflict(got seqnum.ADT) error {
	return fmt.Errorf("communication offset changed concurrently: got %v", got)
}

func ErrSnapshotConflict(got seqnum.ADT) error {
	return fmt.Errorf("communication snapshot changed concurrently: offset %v", got)
}
