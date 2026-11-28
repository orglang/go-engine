package core

import (
	"fmt"
	"orglang/go-engine/internal/adt/seqnum"
)

func ErrOffsetConflict(got seqnum.ADT) error {
	return fmt.Errorf("communication offset changed concurrently: got %v", got)
}

func ErrSnapshotConflict(got seqnum.ADT) error {
	return fmt.Errorf("communication snapshot changed concurrently: offset %v", got)
}
