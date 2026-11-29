// Package progroot defines the Program aggregate root reference.
package progroot

import (
	"fmt"
	"strings"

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
	if name == symbol.Zero || strings.Contains(string(name), ".") {
		return uniqsym.ADT{}, fmt.Errorf("invalid local type definition name %q", name)
	}
	var qn uniqsym.ADT
	if progNS == "" {
		qn = uniqsym.New(name)
	} else {
		ns, err := uniqsym.ConvertFromString(progNS)
		if err != nil {
			return uniqsym.ADT{}, fmt.Errorf("invalid program namespace: %w", err)
		}
		qn = ns.New(name)
	}
	if len(uniqsym.ConvertToString(qn)) > 512 {
		return uniqsym.ADT{}, fmt.Errorf("qualified type name exceeds 512 characters")
	}
	return qn, nil
}
