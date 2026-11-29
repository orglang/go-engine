package core

import (
	pooltypedef "orglang/go-engine/internal/pool/typedef/core"
	proctypedef "orglang/go-engine/internal/proc/typedef/core"
)

type Spec struct {
	Pools []pooltypedef.StoredDefSpec
	Procs []proctypedef.StoredDefSpec
}
