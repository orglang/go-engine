// Package progroot defines the Program aggregate root reference.
package progroot

import (
	"fmt"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// RootRef identifies a Program aggregate at a specific OCC revision.
// The reference also guards changes to its namespace and owned Type Definitions.
type RootRef struct {
	ProgID identity.ADT
	ProgRN seqnum.ADT
}

// RootRec contains the persisted Program root reference and its namespace.
type RootRec struct {
	ProgRef RootRef
	ProgNS  string
}

// New creates a reference for a new Program aggregate.
func New() RootRef {
	return RootRef{ProgID: identity.New(), ProgRN: seqnum.New()}
}

// TypeQN qualifies a local Type Definition name with its Program namespace.
func TypeQN(progNS string, name symbol.ADT) (uniqsym.ADT, error) {
	fullName := string(name)
	if progNS != "" {
		fullName = progNS + "." + fullName
	}
	qn, err := uniqsym.ConvertFromString(fullName)
	if err != nil {
		return uniqsym.ADT{}, fmt.Errorf("invalid qualified type name: %w", err)
	}
	return qn, nil
}
