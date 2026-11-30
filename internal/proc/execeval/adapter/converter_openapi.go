package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	webapi "orglang/go-engine/internal/app/web/api"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func EvalSnapToGenerated(snap execeval.EvalSnap) webapi.ProcExecSnap {
	return webapi.ProcExecSnap{
		RootRef: webapi.AnyExecRootRef{
			ExecId: identity.ConvertToString(snap.RootRef.ExecID),
			ExecRn: seqnum.ConvertToInt(snap.RootRef.ExecRN),
		},
	}
}
