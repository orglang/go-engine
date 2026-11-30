// Package seqnum provides compatibility aliases for generated files awaiting regeneration.
package seqnum

import core "orglang/go-engine/internal/adt/seqnum/core"

type ADT = core.ADT

const (
	Zero = core.Zero
	One  = core.One
)

var (
	New            = core.New
	Next           = core.Next
	ConvertToInt   = core.ConvertToInt
	ConvertFromInt = core.ConvertFromInt
)
