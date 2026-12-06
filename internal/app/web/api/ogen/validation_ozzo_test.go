package ogen

import "testing"

func TestPoolCreateTermDeclarationRequestValidate(t *testing.T) {
	dto := PoolCreateTermDeclarationRequest{
		TermName: "Transfer",
		LiabVar: AnyTermVarSpec{CommPh: "liability", TypeQn: "acme.currency"},
		AssetVars: []AnyTermVarSpec{
			{CommPh: "asset", TypeQn: "acme.currency"},
		},
	}
	if err := dto.Validate(); err != nil {
		t.Fatalf("valid declaration rejected: %v", err)
	}

	dto.AssetVars[0].TypeQn = "not a qualified name"
	if err := dto.Validate(); err == nil {
		t.Fatal("invalid nested asset variable accepted")
	}
}

func TestPoolTermDefinitionSpecValidateRecursively(t *testing.T) {
	valid := PoolTermDefinitionSpec{
		OneOf: NewPoolTermDefAcquireSpecPoolTermDefinitionSpecSum(PoolTermDefAcquireSpec{
			CommPh: "payment",
			ContExpr: &PoolTermDefinitionSpec{
				OneOf: NewPoolTermDefReleaseSpecPoolTermDefinitionSpecSum(
					PoolTermDefReleaseSpec{CommPh: "settlement"},
				),
			},
		}),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid recursive definition rejected: %v", err)
	}

	invalid := PoolTermDefinitionSpec{
		OneOf: NewPoolTermDefAcquireSpecPoolTermDefinitionSpecSum(PoolTermDefAcquireSpec{
			CommPh: "payment",
		}),
	}
	if err := invalid.Validate(); err == nil {
		t.Fatal("definition with missing continuation accepted")
	}
}

func TestPoolTypeExprSpecValidateCollection(t *testing.T) {
	invalid := PoolTypeExprSpec{
		OneOf: NewPoolTypePlusSpecPoolTypeExprSpecSum(PoolTypePlusSpec{
			ProcQns: []AnyUniqsym{},
			ContExpr: &PoolTypeExprSpec{
				OneOf: NewPoolTypeOneSpecPoolTypeExprSpecSum(PoolTypeOneSpec{}),
			},
		}),
	}
	if err := invalid.Validate(); err == nil {
		t.Fatal("type expression with empty proc_qns accepted")
	}
}
