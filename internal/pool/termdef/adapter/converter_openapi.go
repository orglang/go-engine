package adapter

import (
	"fmt"

	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
	webapi "orglang/go-engine/internal/app/web/api"
	termdef "orglang/go-engine/internal/pool/termdef/core"
)

func DefinitionSpecFromGenerated(dto webapi.PoolTermDefinitionSpec) (termdef.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, err
	}
	ph := symbol.ConvertFromString
	switch kind {
	case "acquire":
		v, err := dto.AsPoolTermDefAcquireSpec()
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
		v, err := dto.AsPoolTermDefAcceptSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprAcceptSpec{CommChnlPH: x, ContExpr: c}, err
	case "hire":
		v, err := dto.AsPoolTermDefHireSpec()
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
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprHireSpec{CommChnlPH: x, ProcTermQN: q, ContExpr: c}, err
	case "apply":
		v, err := dto.AsPoolTermDefApplySpec()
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
		c, err := DefinitionSpecFromGenerated(v.ContExpr)
		return termdef.ExprApplySpec{CommChnlPH: x, ProcTermQN: q, ContExpr: c}, err
	case "release":
		v, err := dto.AsPoolTermDefReleaseSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		return termdef.ExprReleaseSpec{CommChnlPH: x}, err
	case "detach":
		v, err := dto.AsPoolTermDefDetachSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		return termdef.ExprDetachSpec{CommChnlPH: x}, err
	case "fire":
		v, err := dto.AsPoolTermDefFireSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		return termdef.ExprFireSpec{CommChnlPH: x, ProcTermQN: q}, err
	case "quit":
		v, err := dto.AsPoolTermDefQuitSpec()
		if err != nil {
			return nil, err
		}
		x, err := ph(v.CommPh)
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		return termdef.ExprQuitSpec{CommChnlPH: x, ProcTermQN: q}, err
	case "spawn":
		v, err := dto.AsPoolTermDefSpawnSpec()
		if err != nil {
			return nil, err
		}
		q, err := uniqsym.ConvertFromString(v.ProcQn)
		if err != nil {
			return nil, err
		}
		qns, err := uniqsym.ConvertFromStrings(v.ProcExecQns)
		return termdef.ExprSpawnSpec{ProcTermQN: q, ProcExecQNs: qns}, err
	default:
		return nil, fmt.Errorf("unsupported pool Definition kind %q", kind)
	}
}
