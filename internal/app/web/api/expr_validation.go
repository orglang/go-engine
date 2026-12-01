package api

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
	uniqsymadapter "orglang/go-engine/internal/adt/uniqsym/adapter"
)

func (dto PoolTermExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil {
		return err
	}
	switch kind {
	case "acquire":
		spec, err := dto.AsPoolTermAcquireSpec()
		if err != nil {
			return err
		}
		return validatePoolContinuation(spec.CommPh, spec.ContExpr)
	case "accept":
		spec, err := dto.AsPoolTermAcceptSpec()
		if err != nil {
			return err
		}
		return validatePoolContinuation(spec.CommPh, spec.ContExpr)
	case "hire":
		spec, err := dto.AsPoolTermHireSpec()
		if err != nil {
			return err
		}
		err = validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		)
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	case "apply":
		spec, err := dto.AsPoolTermApplySpec()
		if err != nil {
			return err
		}
		err = validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		)
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	case "release":
		spec, err := dto.AsPoolTermReleaseSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "detach":
		spec, err := dto.AsPoolTermDetachSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "fire":
		spec, err := dto.AsPoolTermFireSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "quit":
		spec, err := dto.AsPoolTermQuitSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		)
	case "spawn":
		spec, err := dto.AsPoolTermSpawnSpec()
		if err != nil {
			return err
		}
		err = validation.ValidateStruct(&spec,
			validation.Field(&spec.ProcTermId, identityadapter.Required...),
			validation.Field(&spec.ProcDescRef, validation.Required),
			validation.Field(&spec.ProcExecRefs, validation.Length(1, 10), validation.Each(validation.Required)),
		)
		if err != nil {
			return err
		}
		if err := spec.ProcDescRef.Validate(); err != nil {
			return err
		}
		for i, ref := range spec.ProcExecRefs {
			if err := ref.Validate(); err != nil {
				return validation.Errors{fmt.Sprintf("proc_exec_refs.%d", i): err}
			}
		}
		return nil
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool term expression kind %q", kind)}
	}
}

func validatePoolContinuation(commPh string, cont PoolTermExprSpec) error {
	if err := validation.Validate(commPh, symboladapter.Required...); err != nil {
		return err
	}
	return cont.Validate()
}

func (dto ProcTermExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil {
		return err
	}
	switch kind {
	case "close":
		spec, err := dto.AsProcTermCloseSpec()
		if err != nil {
			return err
		}
		return validation.Validate(spec.CommPh, symboladapter.Required...)
	case "wait":
		spec, err := dto.AsProcTermWaitSpec()
		if err != nil {
			return err
		}
		return validateProcContinuation(spec.CommPh, spec.ContExpr)
	case "send":
		spec, err := dto.AsProcTermSendSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.ValPh, symboladapter.Required...))
	case "recv":
		spec, err := dto.AsProcTermRecvSpec()
		if err != nil {
			return err
		}
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.BindPh, symboladapter.Required...)); err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	case "lab":
		spec, err := dto.AsProcTermLabSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.PatternQn, uniqsymadapter.Required...))
	case "case":
		spec, err := dto.AsProcTermCaseSpec()
		if err != nil {
			return err
		}
		if err := validation.Validate(spec.CommPh, symboladapter.Required...); err != nil {
			return err
		}
		if err := validation.Validate(spec.ContBses, validation.Length(1, 10)); err != nil {
			return err
		}
		for i, branch := range spec.ContBses {
			if err := validation.Validate(branch.PatternQn, uniqsymadapter.Required...); err != nil {
				return validation.Errors{fmt.Sprintf("cont_bses.%d.pattern_qn", i): err}
			}
			if err := branch.ContExpr.Validate(); err != nil {
				return validation.Errors{fmt.Sprintf("cont_bses.%d.cont_expr", i): err}
			}
		}
		return nil
	case "link":
		spec, err := dto.AsProcTermLinkSpec()
		if err != nil {
			return err
		}
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.ProcQn, uniqsymadapter.Required...), validation.Field(&spec.X, symboladapter.Required...), validation.Field(&spec.Ys, validation.Length(0, 10))); err != nil {
			return err
		}
		return validation.Validate(spec.Ys, validation.Each(validation.By(func(v any) error { return validation.Validate(v, symboladapter.Required...) })))
	case "fwd":
		spec, err := dto.AsProcTermFwdSpec()
		if err != nil {
			return err
		}
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.ContPh, symboladapter.Required...))
	case "call":
		spec, err := dto.AsProcTermCallSpec()
		if err != nil {
			return err
		}
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.BindPh, symboladapter.Required...), validation.Field(&spec.ProcQn, uniqsymadapter.Required...), validation.Field(&spec.ValPhs, validation.Length(0, 10))); err != nil {
			return err
		}
		if err := validation.Validate(spec.ValPhs, validation.Each(validation.By(func(v any) error { return validation.Validate(v, symboladapter.Required...) }))); err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported process term expression kind %q", kind)}
	}
}

func validateProcContinuation(commPh string, cont ProcTermExprSpec) error {
	if err := validation.Validate(commPh, symboladapter.Required...); err != nil {
		return err
	}
	return cont.Validate()
}

func (dto ProcTypeExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil {
		return err
	}
	switch kind {
	case "one":
		_, err := dto.AsProcTypeOneSpec()
		return err
	case "link":
		spec, err := dto.AsProcTypeLinkSpec()
		if err != nil {
			return err
		}
		return validation.Validate(spec.Link.TypeQn, uniqsymadapter.Required...)
	case "tensor":
		spec, err := dto.AsProcTypeTensorSpec()
		if err != nil {
			return err
		}
		if err := spec.ValExpr.Validate(); err != nil {
			return validation.Errors{"val_expr": err}
		}
		return spec.ContExpr.Validate()
	case "lolli":
		spec, err := dto.AsProcTypeLolliSpec()
		if err != nil {
			return err
		}
		if err := spec.ValExpr.Validate(); err != nil {
			return validation.Errors{"val_expr": err}
		}
		return spec.ContExpr.Validate()
	case "plus":
		spec, err := dto.AsProcTypePlusSpec()
		if err != nil {
			return err
		}
		return validateProcTypeChoices(spec.Choices)
	case "with":
		spec, err := dto.AsProcTypeWithSpec()
		if err != nil {
			return err
		}
		return validateProcTypeChoices(spec.Choices)
	case "up":
		spec, err := dto.AsProcTypeUpSpec()
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	case "down":
		spec, err := dto.AsProcTypeDownSpec()
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported process type expression kind %q", kind)}
	}
}

func validateProcTypeChoices(choices map[string]ProcTypeExprSpec) error {
	if err := validation.Validate(choices, validation.Required, validation.Length(1, 10)); err != nil {
		return err
	}
	for key, value := range choices {
		if err := validation.Validate(key, symboladapter.Required...); err != nil {
			return validation.Errors{key: err}
		}
		if err := value.Validate(); err != nil {
			return validation.Errors{key: err}
		}
	}
	return nil
}

func (dto PoolTypeExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil {
		return err
	}
	switch kind {
	case "one":
		_, err := dto.AsPoolTypeOneSpec()
		return err
	case "link":
		spec, err := dto.AsPoolTypeLinkSpec()
		if err != nil {
			return err
		}
		return validation.Validate(spec.Link.TypeQn, uniqsymadapter.Required...)
	case "plus":
		spec, err := dto.AsPoolTypePlusSpec()
		if err != nil {
			return err
		}
		return validatePoolTypeChoices(spec.ProcQns, spec.ContExpr)
	case "with":
		spec, err := dto.AsPoolTypeWithSpec()
		if err != nil {
			return err
		}
		return validatePoolTypeChoices(spec.ProcQns, spec.ContExpr)
	case "up":
		spec, err := dto.AsPoolTypeUpSpec()
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	case "down":
		spec, err := dto.AsPoolTypeDownSpec()
		if err != nil {
			return err
		}
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool type expression kind %q", kind)}
	}
}

func validatePoolTypeChoices(qns []string, cont PoolTypeExprSpec) error {
	if err := validation.Validate(qns, validation.Required, validation.Length(1, 10)); err != nil {
		return err
	}
	seen := make(map[string]int, len(qns))
	for i, qn := range qns {
		if err := validation.Validate(qn, uniqsymadapter.Required...); err != nil {
			return validation.Errors{fmt.Sprintf("proc_qns.%d", i): err}
		}
		if first, exists := seen[qn]; exists {
			return validation.Errors{fmt.Sprintf("proc_qns.%d", i): fmt.Errorf("duplicate process qualified name %q (first at index %d)", qn, first)}
		}
		seen[qn] = i
	}
	return cont.Validate()
}
