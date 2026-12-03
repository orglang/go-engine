package adapter

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func dataFromExprRec(rec descterm.ExprRec) (ExprData, error) {
	if rec == nil {
		return ExprData{}, errors.New("nil process Definition record")
	}
	dto := ExprData{ExprCK: contkey.ConvertToInt(rec.ContentKey())}
	statesFromExprRec(0, rec, &dto)
	return dto, nil
}
func statesFromExprRec(parent int64, rec descterm.ExprRec, dto *ExprData) int64 {
	key := contkey.ConvertToInt(rec.ContentKey())
	var kind int16
	d := ExprStateSpec{}
	child := func(r descterm.ExprRec) int64 { return statesFromExprRec(key, r, dto) }
	switch r := rec.(type) {
	case descterm.ExprCloseRec:
		kind = CloseKind
		d.ContChnlPH = string(r.ContChnlPH)
	case descterm.ExprWaitRec:
		kind = WaitKind
		d.ContChnlPH = string(r.ContChnlPH)
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprSendRec:
		kind = SendKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ValChnlPH = string(r.ValChnlPH)
	case descterm.ExprRecvRec:
		kind = RecvKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.NewChnlPH = string(r.NewChnlPH)
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprLabRec:
		kind = LabKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ValLabQN = uniqsym.ConvertToString(r.ValLabQN)
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprCaseRec:
		kind = CaseKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ContExprCKs = make(map[string]int64, len(r.ContExprs))
		labels := make([]uniqsym.ADT, 0, len(r.ContExprs))
		for q := range r.ContExprs {
			labels = append(labels, q)
		}
		slices.SortFunc(labels, func(a, b uniqsym.ADT) int {
			return strings.Compare(uniqsym.ConvertToString(a), uniqsym.ConvertToString(b))
		})
		for _, q := range labels {
			d.ContExprCKs[uniqsym.ConvertToString(q)] = child(r.ContExprs[q])
		}
	case descterm.ExprLinkRec:
		kind = LinkKind
		d.ProcTermQN = uniqsym.ConvertToString(r.ProcTermQN)
		d.X = identity.ConvertToString(r.X)
		d.Ys = make([]string, len(r.Ys))
		for i, v := range r.Ys {
			d.Ys[i] = identity.ConvertToString(v)
		}
	case descterm.ExprFwdRec:
		kind = FwdKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ContChnlPH = string(r.ContChnlPH)
	case descterm.ExprCallRec:
		kind = CallKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.NewChnlPH = string(r.NewChnlPH)
		d.ProcTermQN = uniqsym.ConvertToString(r.ProcTermQN)
		d.ValChnlPHs = make([]string, len(r.ValChnlPHs))
		for i, v := range r.ValChnlPHs {
			d.ValChnlPHs[i] = string(v)
		}
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprSpawnRec:
		kind = SpawnKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ProcTermQN = uniqsym.ConvertToString(r.ProcTermQN)
		d.NewChnlPHs = make([]string, len(r.NewChnlPHs))
		for i, v := range r.NewChnlPHs {
			d.NewChnlPHs[i] = string(v)
		}
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprAcquireRec:
		kind = AcquireKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprAcceptRec:
		kind = AcceptKind
		d.CommChnlPH = string(r.CommChnlPH)
		d.ContExprCK = child(r.ContExpr)
	case descterm.ExprDetachRec:
		kind = DetachKind
		d.CommChnlPH = string(r.CommChnlPH)
	case descterm.ExprReleaseRec:
		kind = ReleaseKind
		d.CommChnlPH = string(r.CommChnlPH)
	default:
		panic(fmt.Sprintf("unexpected process Definition record %T", rec))
	}
	dto.States = append(dto.States, ExprState{ExprCK: key, SupExprCK: parent, K: kind, Spec: d})
	return key
}

func dataToExprRec(dto ExprData) (descterm.ExprRec, error) {
	states := make(map[int64]ExprState, len(dto.States))
	for _, state := range dto.States {
		if _, exists := states[state.ExprCK]; exists {
			return nil, fmt.Errorf("process Definition contains duplicate expression %d", state.ExprCK)
		}
		states[state.ExprCK] = state
	}
	root, ok := states[dto.ExprCK]
	if !ok {
		return nil, fmt.Errorf("process Definition root %d is missing", dto.ExprCK)
	}
	if root.SupExprCK != 0 {
		return nil, fmt.Errorf("process Definition root %d has unexpected parent %d", root.ExprCK, root.SupExprCK)
	}
	visiting := make(map[int64]struct{}, len(states))
	visited := make(map[int64]struct{}, len(states))
	rec, err := statesToExprRec(states, root, visiting, visited)
	if err != nil {
		return nil, err
	}
	if len(visited) != len(states) {
		return nil, fmt.Errorf("process Definition contains %d unreachable expressions", len(states)-len(visited))
	}
	return rec, nil
}
func statesToExprRec(states map[int64]ExprState, st ExprState, visiting, visited map[int64]struct{}) (descterm.ExprRec, error) {
	if _, exists := visiting[st.ExprCK]; exists {
		return nil, fmt.Errorf("process Definition contains cyclic expression %d", st.ExprCK)
	}
	visiting[st.ExprCK] = struct{}{}
	visited[st.ExprCK] = struct{}{}
	defer delete(visiting, st.ExprCK)
	key, err := contkey.ConvertFromInt(st.ExprCK)
	if err != nil {
		return nil, err
	}
	d := st.Spec
	child := func(ck int64) (descterm.ExprRec, error) {
		s, ok := states[ck]
		if !ok {
			return nil, fmt.Errorf("process Definition child %d is missing", ck)
		}
		if s.SupExprCK != st.ExprCK {
			return nil, fmt.Errorf("process Definition child %d has unexpected parent", ck)
		}
		return statesToExprRec(states, s, visiting, visited)
	}
	ph := symbol.ConvertFromString
	switch st.K {
	case CloseKind:
		p, e := ph(d.ContChnlPH)
		return descterm.ExprCloseRec{ExprCK: key, ContChnlPH: p}, e
	case WaitKind:
		p, e := ph(d.ContChnlPH)
		if e != nil {
			return nil, e
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprWaitRec{ExprCK: key, ContChnlPH: p, ContExpr: c}, e
	case SendKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		y, e := ph(d.ValChnlPH)
		return descterm.ExprSendRec{ExprCK: key, CommChnlPH: x, ValChnlPH: y}, e
	case RecvKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		y, e := ph(d.NewChnlPH)
		if e != nil {
			return nil, e
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprRecvRec{ExprCK: key, CommChnlPH: x, NewChnlPH: y, ContExpr: c}, e
	case LabKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		q, e := uniqsym.ConvertFromString(d.ValLabQN)
		if e != nil {
			return nil, e
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprLabRec{ExprCK: key, CommChnlPH: x, ValLabQN: q, ContExpr: c}, e
	case CaseKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		cs := make(map[uniqsym.ADT]descterm.ExprRec, len(d.ContExprCKs))
		for name, ck := range d.ContExprCKs {
			q, e := uniqsym.ConvertFromString(name)
			if e != nil {
				return nil, e
			}
			c, e := child(ck)
			if e != nil {
				return nil, e
			}
			cs[q] = c
		}
		return descterm.ExprCaseRec{ExprCK: key, CommChnlPH: x, ContExprs: cs}, nil
	case LinkKind:
		q, e := uniqsym.ConvertFromString(d.ProcTermQN)
		if e != nil {
			return nil, e
		}
		x, e := identity.ConvertFromString(d.X)
		if e != nil {
			return nil, e
		}
		ys := make([]identity.ADT, len(d.Ys))
		for i, v := range d.Ys {
			ys[i], e = identity.ConvertFromString(v)
			if e != nil {
				return nil, e
			}
		}
		return descterm.ExprLinkRec{ExprCK: key, ProcTermQN: q, X: x, Ys: ys}, nil
	case FwdKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		y, e := ph(d.ContChnlPH)
		return descterm.ExprFwdRec{ExprCK: key, CommChnlPH: x, ContChnlPH: y}, e
	case CallKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		y, e := ph(d.NewChnlPH)
		if e != nil {
			return nil, e
		}
		q, e := uniqsym.ConvertFromString(d.ProcTermQN)
		if e != nil {
			return nil, e
		}
		chs := make([]symbol.ADT, len(d.ValChnlPHs))
		for i, v := range d.ValChnlPHs {
			chs[i], e = ph(v)
			if e != nil {
				return nil, e
			}
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprCallRec{ExprCK: key, CommChnlPH: x, NewChnlPH: y, ProcTermQN: q, ValChnlPHs: chs, ContExpr: c}, e
	case SpawnKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		q, e := uniqsym.ConvertFromString(d.ProcTermQN)
		if e != nil {
			return nil, e
		}
		chs := make([]symbol.ADT, len(d.NewChnlPHs))
		for i, v := range d.NewChnlPHs {
			chs[i], e = ph(v)
			if e != nil {
				return nil, e
			}
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprSpawnRec{ExprCK: key, CommChnlPH: x, ProcTermQN: q, NewChnlPHs: chs, ContExpr: c}, e
	case AcquireKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprAcquireRec{ExprCK: key, CommChnlPH: x, ContExpr: c}, e
	case AcceptKind:
		x, e := ph(d.CommChnlPH)
		if e != nil {
			return nil, e
		}
		c, e := child(d.ContExprCK)
		return descterm.ExprAcceptRec{ExprCK: key, CommChnlPH: x, ContExpr: c}, e
	case DetachKind:
		x, e := ph(d.CommChnlPH)
		return descterm.ExprDetachRec{ExprCK: key, CommChnlPH: x}, e
	case ReleaseKind:
		x, e := ph(d.CommChnlPH)
		return descterm.ExprReleaseRec{ExprCK: key, CommChnlPH: x}, e
	default:
		return nil, fmt.Errorf("unexpected process Definition kind %d", st.K)
	}
}
