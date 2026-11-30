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
	return validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...))
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...))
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
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
		validation.Field(&dto.LiabVar, validation.Required),
		validation.Field(&dto.AssetVars, validation.Length(0, 10), validation.Each(validation.Required)),
	)
}

func (dto PoolStepSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.RootRef, validation.Required),
		validation.Field(&dto.PoolExpr, validation.Required),
	)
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
