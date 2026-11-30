package api

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
	uniqsymadapter "orglang/go-engine/internal/adt/uniqsym/adapter"
	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
)

var (
	procTermVarsRequired = []validation.Rule{
		validation.Length(0, 10),
		validation.Each(validation.Required),
	}
	poolTermVarsRequired = []validation.Rule{
		validation.Required,
		validation.Length(1, 10),
		validation.Each(validation.Required),
	}
)

func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ProgNs, uniqsymadapter.Required...))
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ProgNs, uniqsymadapter.Required...))
}

func (dto ProcTypeDefSpec) Validate() error {
	if err := validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...)); err != nil {
		return err
	}
	return dto.TypeExpr.Validate()
}

func (dto PoolTypeDefSpec) Validate() error {
	if err := validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...)); err != nil {
		return err
	}
	return dto.Expr.Validate()
}

func (dto AnyTermVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TypeQn, uniqsymadapter.Required...),
	)
}

func (dto ProcCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.Required),
		validation.Field(&dto.AssetVars, procTermVarsRequired...),
	)
}

func (dto PoolCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.Required),
		validation.Field(&dto.AssetVars, poolTermVarsRequired...),
	)
}

func (params CreateProcessTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params CreatePoolTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}


func (dto AnyEvalVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
	)
}

func (dto AnyEvalSpec) Validate() error {
	if err := validation.Validate(dto.TermQn, uniqsymadapter.Required...); err != nil {
		return validation.Errors{"term_qn": err}
	}
	if err := dto.LiabVar.Validate(); err != nil {
		return validation.Errors{"liab_var": err}
	}
	if err := validation.Validate(dto.AssetVars, validation.Length(0, 10)); err != nil {
		return validation.Errors{"asset_vars": err}
	}
	for i, value := range dto.AssetVars {
		if err := value.Validate(); err != nil {
			return validation.Errors{fmt.Sprintf("asset_vars.%d", i): err}
		}
	}
	return nil
}

func (dto PoolStepSpec) Validate() error {
	if err := dto.RootRef.Validate(); err != nil {
		return validation.Errors{"root_ref": err}
	}
	if err := dto.PoolExpr.Validate(); err != nil {
		return validation.Errors{"pool_expr": err}
	}
	return nil
}

func (dto AnyExecRootRef) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ExecId, identityadapter.Required...),
		validation.Field(&dto.ExecRn, seqnumadapter.Required...),
	)
}

func (dto AnyProgRootRef) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgId, identityadapter.Required...),
		validation.Field(&dto.ProgRn, seqnumadapter.Required...),
	)
}

func (dto PoolTermExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil {
		return err
	}
	switch kind {
	case "acquire":
		spec, err := dto.AsPoolTermAcquireSpec()
		if err != nil { return err }
		return validatePoolContinuation(spec.CommPh, spec.ContExpr)
	case "accept":
		spec, err := dto.AsPoolTermAcceptSpec()
		if err != nil { return err }
		return validatePoolContinuation(spec.CommPh, spec.ContExpr)
	case "hire":
		spec, err := dto.AsPoolTermHireSpec()
		if err != nil { return err }
		if err := validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		); err != nil { return err }
		return spec.ContExpr.Validate()
	case "apply":
		spec, err := dto.AsPoolTermApplySpec()
		if err != nil { return err }
		if err := validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		); err != nil { return err }
		return spec.ContExpr.Validate()
	case "release":
		spec, err := dto.AsPoolTermReleaseSpec()
		if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "detach":
		spec, err := dto.AsPoolTermDetachSpec()
		if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "fire":
		spec, err := dto.AsPoolTermFireSpec()
		if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...))
	case "quit":
		spec, err := dto.AsPoolTermQuitSpec()
		if err != nil { return err }
		return validation.ValidateStruct(&spec,
			validation.Field(&spec.CommPh, symboladapter.Required...),
			validation.Field(&spec.ProcQn, uniqsymadapter.Required...),
		)
	case "spawn":
		spec, err := dto.AsPoolTermSpawnSpec()
		if err != nil { return err }
		if err := validation.ValidateStruct(&spec,
			validation.Field(&spec.ProcTermId, identityadapter.Required...),
			validation.Field(&spec.ProcProgRef, validation.Required),
			validation.Field(&spec.ProcExecRefs, validation.Length(1, 10), validation.Each(validation.Required)),
		); err != nil { return err }
		if err := spec.ProcProgRef.Validate(); err != nil { return err }
		for i, ref := range spec.ProcExecRefs {
			if err := ref.Validate(); err != nil { return validation.Errors{fmt.Sprintf("proc_exec_refs.%d", i): err} }
		}
		return nil
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool term expression kind %q", kind)}
	}
}

func validatePoolContinuation(commPh string, cont PoolTermExprSpec) error {
	if err := validation.Validate(commPh, symboladapter.Required...); err != nil { return err }
	return cont.Validate()
}


func (dto ProcTermExprSpec) Validate() error {
	kind, err := dto.Discriminator()
	if err != nil { return err }
	switch kind {
	case "close":
		spec, err := dto.AsProcTermCloseSpec(); if err != nil { return err }
		return validation.Validate(spec.CommPh, symboladapter.Required...)
	case "wait":
		spec, err := dto.AsProcTermWaitSpec(); if err != nil { return err }
		return validateProcContinuation(spec.CommPh, spec.ContExpr)
	case "send":
		spec, err := dto.AsProcTermSendSpec(); if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.ValPh, symboladapter.Required...))
	case "recv":
		spec, err := dto.AsProcTermRecvSpec(); if err != nil { return err }
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.BindPh, symboladapter.Required...)); err != nil { return err }
		return spec.ContExpr.Validate()
	case "lab":
		spec, err := dto.AsProcTermLabSpec(); if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.PatternQn, uniqsymadapter.Required...))
	case "case":
		spec, err := dto.AsProcTermCaseSpec(); if err != nil { return err }
		if err := validation.Validate(spec.CommPh, symboladapter.Required...); err != nil { return err }
		if err := validation.Validate(spec.ContBses, validation.Length(1, 10)); err != nil { return err }
		for i, branch := range spec.ContBses {
			if err := validation.Validate(branch.PatternQn, uniqsymadapter.Required...); err != nil { return validation.Errors{fmt.Sprintf("cont_bses.%d.pattern_qn", i): err} }
			if err := branch.ContExpr.Validate(); err != nil { return validation.Errors{fmt.Sprintf("cont_bses.%d.cont_expr", i): err} }
		}
		return nil
	case "link":
		spec, err := dto.AsProcTermLinkSpec(); if err != nil { return err }
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.ProcQn, uniqsymadapter.Required...), validation.Field(&spec.X, symboladapter.Required...), validation.Field(&spec.Ys, validation.Length(0, 10))); err != nil { return err }
		return validation.Validate(spec.Ys, validation.Each(validation.By(func(v interface{}) error { return validation.Validate(v, symboladapter.Required...) })))
	case "fwd":
		spec, err := dto.AsProcTermFwdSpec(); if err != nil { return err }
		return validation.ValidateStruct(&spec, validation.Field(&spec.CommPh, symboladapter.Required...), validation.Field(&spec.ContPh, symboladapter.Required...))
	case "call":
		spec, err := dto.AsProcTermCallSpec(); if err != nil { return err }
		if err := validation.ValidateStruct(&spec, validation.Field(&spec.BindPh, symboladapter.Required...), validation.Field(&spec.ProcQn, uniqsymadapter.Required...), validation.Field(&spec.ValPhs, validation.Length(0, 10))); err != nil { return err }
		if err := validation.Validate(spec.ValPhs, validation.Each(validation.By(func(v interface{}) error { return validation.Validate(v, symboladapter.Required...) }))); err != nil { return err }
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported process term expression kind %q", kind)}
	}
}

func validateProcContinuation(commPh string, cont ProcTermExprSpec) error {
	if err := validation.Validate(commPh, symboladapter.Required...); err != nil { return err }
	return cont.Validate()
}

func (dto ProcTypeExprSpec) Validate() error {
	kind, err := dto.Discriminator(); if err != nil { return err }
	switch kind {
	case "one":
		_, err := dto.AsProcTypeOneSpec(); return err
	case "link":
		spec, err := dto.AsProcTypeLinkSpec(); if err != nil { return err }
		return validation.Validate(spec.Link.TypeQn, uniqsymadapter.Required...)
	case "tensor":
		spec, err := dto.AsProcTypeTensorSpec(); if err != nil { return err }
		if err := spec.ValExpr.Validate(); err != nil { return validation.Errors{"val_expr": err} }
		return spec.ContExpr.Validate()
	case "lolli":
		spec, err := dto.AsProcTypeLolliSpec(); if err != nil { return err }
		if err := spec.ValExpr.Validate(); err != nil { return validation.Errors{"val_expr": err} }
		return spec.ContExpr.Validate()
	case "plus":
		spec, err := dto.AsProcTypePlusSpec(); if err != nil { return err }
		return validateProcTypeChoices(spec.Choices)
	case "with":
		spec, err := dto.AsProcTypeWithSpec(); if err != nil { return err }
		return validateProcTypeChoices(spec.Choices)
	case "up":
		spec, err := dto.AsProcTypeUpSpec(); if err != nil { return err }
		return spec.ContExpr.Validate()
	case "down":
		spec, err := dto.AsProcTypeDownSpec(); if err != nil { return err }
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported process type expression kind %q", kind)}
	}
}

func validateProcTypeChoices(choices map[string]ProcTypeExprSpec) error {
	if err := validation.Validate(choices, validation.Required, validation.Length(1, 10)); err != nil { return err }
	for key, value := range choices {
		if err := validation.Validate(key, symboladapter.Required...); err != nil { return validation.Errors{key: err} }
		if err := value.Validate(); err != nil { return validation.Errors{key: err} }
	}
	return nil
}

func (dto PoolTypeExprSpec) Validate() error {
	kind, err := dto.Discriminator(); if err != nil { return err }
	switch kind {
	case "one":
		_, err := dto.AsPoolTypeOneSpec(); return err
	case "link":
		spec, err := dto.AsPoolTypeLinkSpec(); if err != nil { return err }
		return validation.Validate(spec.Link.TypeQn, uniqsymadapter.Required...)
	case "plus":
		spec, err := dto.AsPoolTypePlusSpec(); if err != nil { return err }
		return validatePoolTypeChoices(spec.ProcQns, spec.ContExpr)
	case "with":
		spec, err := dto.AsPoolTypeWithSpec(); if err != nil { return err }
		return validatePoolTypeChoices(spec.ProcQns, spec.ContExpr)
	case "up":
		spec, err := dto.AsPoolTypeUpSpec(); if err != nil { return err }
		return spec.ContExpr.Validate()
	case "down":
		spec, err := dto.AsPoolTypeDownSpec(); if err != nil { return err }
		return spec.ContExpr.Validate()
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool type expression kind %q", kind)}
	}
}

func validatePoolTypeChoices(qns []string, cont PoolTypeExprSpec) error {
	if err := validation.Validate(qns, validation.Required, validation.Length(1, 10)); err != nil { return err }
	for i, qn := range qns {
		if err := validation.Validate(qn, uniqsymadapter.Required...); err != nil { return validation.Errors{fmt.Sprintf("proc_qns.%d", i): err} }
	}
	return cont.Validate()
}
