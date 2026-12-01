package adapter

import (
	"fmt"
	"slices"

	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
	webapi "orglang/go-engine/internal/app/web/api"
	termdef "orglang/go-engine/internal/proc/termdef/core"
)

func DefinitionSpecFromGenerated(dto webapi.ProcTermDefinitionSpec) (termdef.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, err
	}
	ph := symbol.ConvertFromString
	switch kind {
	case "close":
		v, err := dto.AsProcTermDefCloseSpec()
		if err != nil {
			return nil, err
		}
		p, err := ph(v.ContPh)
		return termdef.ExprCloseSpec{ContChnlPH: p}, err
	case "wait":
		v, err := dto.AsProcTermDefWaitSpec()
		if err != nil {
			return nil, err
		}
		p, err := ph(v.ContPh)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprWaitSpec{ContChnlPH: p, ContExpr: c}, err
	case "send":
		v, err := dto.AsProcTermDefSendSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		y, err := ph(v.ValPh)
		return termdef.ExprSendSpec{CommChnlPH: x, ValChnlPH: y}, err
	case "recv":
		v, err := dto.AsProcTermDefRecvSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		y, err := ph(v.NewPh)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprRecvSpec{CommChnlPH: x, NewChnlPH: y, ContExpr: c}, err
	case "lab":
		v, err := dto.AsProcTermDefLabSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ValLabQn)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprLabSpec{CommChnlPH: x, ValLabQN: q, ContExpr: c}, err
	case "case":
		v, err := dto.AsProcTermDefCaseSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		labels := make([]string, 0, len(v.ContExps))
		for label := range v.ContExps {
			labels = append(labels, label)
		}
		slices.Sort(labels)
		branches := make(map[uniqsym.ADT]termdef.ExprSpec, len(labels))
		for _, labelText := range labels {
			label, err := uniqsym.ConvertFromString(labelText)
			if err != nil {
				return nil, err
			}
			child, err := DefinitionSpecFromGenerated(v.ContExps[labelText])
			if err != nil {
				return nil, err
			}
			branches[label] = child
		}
		return termdef.ExprCaseSpec{CommChnlPH: x, ContExprs: branches}, nil
	case "link":
		v, err := dto.AsProcTermDefLinkSpec()
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		if err != nil {
			return nil, err
		}
		x, err := identity.ConvertFromString(v.X)
		if err != nil {
			return nil, err
		}
		ys := make([]identity.ADT, len(v.Ys))
		for i, value := range v.Ys {
			ys[i], err = identity.ConvertFromString(value)
			if err != nil {
				return nil, err
			}
		}
		return termdef.ExprLinkSpec{ProcTermQN: q, X: x, Ys: ys}, nil
	case "fwd":
		v, err := dto.AsProcTermDefFwdSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		y, err := ph(v.ContPh)
		return termdef.ExprFwdSpec{CommChnlPH: x, ContChnlPH: y}, err
	case "call":
		v, err := dto.AsProcTermDefCallSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		y, err := ph(v.NewPh)
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		if err != nil {
			return nil, err
		}
		chs := make([]symbol.ADT, len(v.ValPhs))
		for i, value := range v.ValPhs {
			chs[i], err = ph(value)
			if err != nil {
				return nil, err
			}
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprCallSpec{CommChnlPH: x, NewChnlPH: y, ProcTermQN: q, ValChnlPHs: chs, ContExpr: c}, err
	case "spawn":
		v, err := dto.AsProcTermDefSpawnSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		if err != nil {
			return nil, err
		}
		chs := make([]symbol.ADT, len(v.NewPhs))
		for i, value := range v.NewPhs {
			chs[i], err = ph(value)
			if err != nil {
				return nil, err
			}
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprSpawnSpec{CommChnlPH: x, ProcTermQN: q, NewChnlPHs: chs, ContExpr: c}, err
	case "acquire":
		v, err := dto.AsProcTermDefAcquireSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprAcquireSpec{CommChnlPH: x, ContExpr: c}, err
	case "accept":
		v, err := dto.AsProcTermDefAcceptSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprAcceptSpec{CommChnlPH: x, ContExpr: c}, err
	case "detach":
		v, err := dto.AsProcTermDefDetachSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		return termdef.ExprDetachSpec{CommChnlPH: x}, err
	case "release":
		v, err := dto.AsProcTermDefReleaseSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		return termdef.ExprReleaseSpec{CommChnlPH: x}, err
	default:
		return nil, fmt.Errorf("unsupported process Definition kind %q", kind)
	}
}
