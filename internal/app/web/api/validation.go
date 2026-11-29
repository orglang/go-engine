package api

import (
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// These DTO checks enforce TypeSpec constraints that oapi-codegen does not
// enforce while binding. The value-object packages own the reusable ozzo rules.
func (dto ProcCreateProgramRequest) Validate() error {
	progNS, err := uniqsym.ConvertFromString(dto.ProgNs)
	if err != nil {
		return err
	}
	return progNS.Validate()
}

func (dto PoolCreateProgramRequest) Validate() error {
	progNS, err := uniqsym.ConvertFromString(dto.ProgNs)
	if err != nil {
		return err
	}
	return progNS.Validate()
}

func (dto ProcTypeDefSpec) Validate() error {
	typeName, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		return err
	}
	return typeName.Validate()
}

func (dto PoolTypeDefSpec) Validate() error {
	typeName, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		return err
	}
	return typeName.Validate()
}
