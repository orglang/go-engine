package harness

import (
	"encoding/json"

	ogen "orglang/go-engine/internal/app/web/api/ogen"
)

// DecodeJSON converts an Ogen response model into a test fixture model.
func DecodeJSON[T any](data any) (T, error) {
	var value T
	b, err := json.Marshal(data)
	if err != nil {
		return value, err
	}
	err = json.Unmarshal(b, &value)
	return value, err
}

func SetPoolTermAcquireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcquireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcquireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermHireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermHireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermHireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermReleaseSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermReleaseSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermReleaseSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermAcceptSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcceptSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcceptSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermApplySpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermApplySpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermApplySpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermDetachSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermDetachSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermDetachSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetProcTypeOneSpec(dst *ogen.ProcTypeExprSpec, v ogen.ProcTypeOneSpec) error {
	var sum ogen.ProcTypeExprSpecSum
	sum.SetProcTypeOneSpec(v)
	dst.SetOneOf(sum)
	return nil
}

func SetPoolTypeOneSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeOneSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeOneSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeLinkSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeLinkSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeLinkSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeUpSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeUpSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeUpSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeDownSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeDownSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeDownSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeWithSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeWithSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeWithSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypePlusSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypePlusSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypePlusSpec(v)
	dst.SetOneOf(sum)
}
