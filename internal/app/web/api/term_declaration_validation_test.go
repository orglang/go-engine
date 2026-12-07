package api

import (
	"strings"
	"testing"
)

func validTermVar() AnyTermVarSpec {
	return AnyTermVarSpec{CommPh: "liability", TypeQn: "Liability"}
}

func validTermDeclarationRequest() ProcCreateTermDeclarationRequest {
	return ProcCreateTermDeclarationRequest{
		TermName:  "Term",
		LiabVar:   validTermVar(),
		AssetVars: []AnyTermVarSpec{validTermVar()},
	}
}

func TestTermDeclarationAcceptsImportedTypeAlias(t *testing.T) {
	request := validTermDeclarationRequest()
	request.LiabVar.TypeQn = "shared.Liability"
	request.AssetVars[0].TypeQn = "Liability"
	if err := request.Validate(); err != nil {
		t.Fatalf("valid local and imported Type names rejected: %v", err)
	}
}

func TestProcCreateTermDeclarationRequestValidate(t *testing.T) {
	testTermDeclarationRequestValidation(t, func(request ProcCreateTermDeclarationRequest) error {
		return request.Validate()
	})
}

func TestPoolCreateTermDeclarationRequestValidate(t *testing.T) {
	testTermDeclarationRequestValidation(t, func(request ProcCreateTermDeclarationRequest) error {
		return PoolCreateTermDeclarationRequest(request).Validate()
	})
}

func testTermDeclarationRequestValidation(t *testing.T, validate func(ProcCreateTermDeclarationRequest) error) {
	t.Helper()
	valid := validTermDeclarationRequest()
	if err := validate(valid); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	tests := []struct {
		name    string
		request ProcCreateTermDeclarationRequest
	}{
		{name: "empty term name", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermName = ""; return r }()},
		{name: "qualified term name", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermName = "invalid.name"; return r }()},
		{name: "overlong term name", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermName = strings.Repeat("a", 129); return r }()},
		{name: "missing liability variable", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar = AnyTermVarSpec{}; return r }()},
		{name: "empty liability channel", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.CommPh = ""; return r }()},
		{name: "empty liability type qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.TypeQn = ""; return r }()},
		{name: "malformed liability type qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.TypeQn = "example..Type"; return r }()},
		{name: "empty asset channel", request: func() ProcCreateTermDeclarationRequest {
			r := valid
			r.AssetVars = []AnyTermVarSpec{{CommPh: "", TypeQn: "example.Type"}}
			return r
		}()},
		{name: "empty asset type qn", request: func() ProcCreateTermDeclarationRequest {
			r := valid
			r.AssetVars = []AnyTermVarSpec{{CommPh: "asset", TypeQn: ""}}
			return r
		}()},
		{name: "malformed asset type qn", request: func() ProcCreateTermDeclarationRequest {
			r := valid
			r.AssetVars = []AnyTermVarSpec{{CommPh: "asset", TypeQn: "example..Type"}}
			return r
		}()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validate(test.request); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestTermDeclarationAssetVarsCardinality(t *testing.T) {
	proc := validTermDeclarationRequest()
	proc.AssetVars = nil
	if err := proc.Validate(); err != nil {
		t.Fatalf("nil process asset_vars should be valid: %v", err)
	}
	proc.AssetVars = []AnyTermVarSpec{}
	if err := proc.Validate(); err != nil {
		t.Fatalf("empty process asset_vars should be valid: %v", err)
	}

	pool := PoolCreateTermDeclarationRequest(validTermDeclarationRequest())
	pool.AssetVars = nil
	if err := pool.Validate(); err == nil {
		t.Fatal("nil pool asset_vars should be invalid")
	}
	pool.AssetVars = []AnyTermVarSpec{}
	if err := pool.Validate(); err == nil {
		t.Fatal("empty pool asset_vars should be invalid")
	}
}

func TestCreateTermDeclarationParamsValidate(t *testing.T) {
	tests := []struct {
		name string
		rn   int64
	}{
		{name: "zero revision", rn: 0},
		{name: "negative revision", rn: -1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			procParams := CreateProcessTermDeclarationParams{Rn: test.rn}
			if err := procParams.Validate(); err == nil {
				t.Fatal("expected process declaration params validation error")
			}
			poolParams := CreatePoolTermDeclarationParams{Rn: test.rn}
			if err := poolParams.Validate(); err == nil {
				t.Fatal("expected pool declaration params validation error")
			}
		})
	}
	for _, validate := range []func() error{
		func() error { return (CreateProcessTermDeclarationParams{Rn: 1}).Validate() },
		func() error { return (CreatePoolTermDeclarationParams{Rn: 1}).Validate() },
	} {
		if err := validate(); err != nil {
			t.Fatalf("valid declaration params rejected: %v", err)
		}
	}
}
