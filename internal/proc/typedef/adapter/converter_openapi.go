package adapter

import (
	"fmt"
	"slices"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

func DefSpecFromGenerated(dto webapi.ProcTypeDefSpec) (typedef.DefSpec, error) {
	name, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		return typedef.DefSpec{}, err
	}
	expr, err := exprSpecFromGenerated(dto.TypeExpr)
	if err != nil {
		return typedef.DefSpec{}, err
	}
	return typedef.DefSpec{TypeName: name, TypeExpr: expr}, nil
}

func DefSnapToGenerated(snap typedef.DefSnap) webapi.ProcTypeDefSnap {
	return webapi.ProcTypeDefSnap{
		Ref: webapi.AnyTypeRef{
			TypeId: identity.ConvertToString(snap.TypeID),
			ProgRn: seqnum.ConvertToInt(snap.ProgRef.ProgRN),
		},
		Spec: webapi.ProcTypeDefSpec{
			TypeName: symbol.ConvertToString(snap.DefSpec.TypeName),
			TypeExpr: exprSpecToGenerated(snap.DefSpec.TypeExpr),
		},
	}
}

func exprSpecFromGenerated(dto webapi.ProcTypeExprSpec) (typedef.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, err
	}
	switch kind {
	case "one":
		return typedef.OneSpec{}, nil
	case "link":
		v, err := dto.AsProcTypeLinkSpec()
		if err != nil {
			return nil, err
		}
		if err := uniqsym.ValidateLtreeString(v.Link.TypeQn); err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(v.Link.TypeQn)
		if err != nil {
			return nil, err
		}
		return typedef.LinkSpec{TypeQN: qn}, nil
	case "tensor":
		v, err := dto.AsProcTypeTensorSpec()
		if err != nil {
			return nil, err
		}
		val, err := exprSpecFromGenerated(v.ValExpr)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.TensorSpec{Val: val, Cont: cont}, nil
	case "lolli":
		v, err := dto.AsProcTypeLolliSpec()
		if err != nil {
			return nil, err
		}
		val, err := exprSpecFromGenerated(v.ValExpr)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.LolliSpec{Val: val, Cont: cont}, nil
	case "plus":
		v, err := dto.AsProcTypePlusSpec()
		if err != nil {
			return nil, err
		}
		choices, err := exprChoicesFromGenerated(v.Choices)
		if err != nil {
			return nil, err
		}
		return typedef.PlusSpec{Choices: choices}, nil
	case "with":
		v, err := dto.AsProcTypeWithSpec()
		if err != nil {
			return nil, err
		}
		choices, err := exprChoicesFromGenerated(v.Choices)
		if err != nil {
			return nil, err
		}
		return typedef.WithSpec{Choices: choices}, nil
	case "up":
		v, err := dto.AsProcTypeUpSpec()
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.UpSpec{Cont: cont}, nil
	case "down":
		v, err := dto.AsProcTypeDownSpec()
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.DownSpec{Cont: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported process type expression kind %q", kind)
	}
}

func exprChoicesFromGenerated(values map[string]webapi.ProcTypeExprSpec) (map[uniqsym.ADT]typedef.ExprSpec, error) {
	labels := make([]string, 0, len(values))
	for label := range values {
		labels = append(labels, label)
	}
	slices.Sort(labels)

	choices := make(map[uniqsym.ADT]typedef.ExprSpec, len(values))
	for _, labelText := range labels {
		if err := uniqsym.ValidateLtreeString(labelText); err != nil {
			return nil, err
		}
		label, err := uniqsym.ConvertFromString(labelText)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(values[labelText])
		if err != nil {
			return nil, err
		}
		choices[label] = cont
	}
	return choices, nil
}

func exprChoicesToGenerated(values map[uniqsym.ADT]typedef.ExprSpec) map[string]webapi.ProcTypeExprSpec {
	choices := make(map[string]webapi.ProcTypeExprSpec, len(values))
	for label, cont := range values {
		choices[uniqsym.ConvertToString(label)] = exprSpecToGenerated(cont)
	}
	return choices
}

func exprSpecToGenerated(spec typedef.ExprSpec) webapi.ProcTypeExprSpec {
	var dto webapi.ProcTypeExprSpec
	switch spec := spec.(type) {
	case typedef.OneSpec:
		_ = dto.FromProcTypeOneSpec(webapi.ProcTypeOneSpec{})
	case typedef.LinkSpec:
		_ = dto.FromProcTypeLinkSpec(webapi.ProcTypeLinkSpec{
			Link: webapi.AnyTypeLinkSpec{TypeQn: uniqsym.ConvertToString(spec.TypeQN)},
		})
	case typedef.TensorSpec:
		_ = dto.FromProcTypeTensorSpec(webapi.ProcTypeTensorSpec{
			ValExpr:  exprSpecToGenerated(spec.Val),
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case typedef.LolliSpec:
		_ = dto.FromProcTypeLolliSpec(webapi.ProcTypeLolliSpec{
			ValExpr:  exprSpecToGenerated(spec.Val),
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case typedef.PlusSpec:
		choices := exprChoicesToGenerated(spec.Choices)
		_ = dto.FromProcTypePlusSpec(webapi.ProcTypePlusSpec{Choices: choices})
	case typedef.WithSpec:
		choices := exprChoicesToGenerated(spec.Choices)
		_ = dto.FromProcTypeWithSpec(webapi.ProcTypeWithSpec{Choices: choices})
	case typedef.UpSpec:
		_ = dto.FromProcTypeUpSpec(webapi.ProcTypeUpSpec{
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case typedef.DownSpec:
		_ = dto.FromProcTypeDownSpec(webapi.ProcTypeDownSpec{
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	default:
		panic(typedef.ErrSpecTypeUnexpected(spec))
	}
	return dto
}
