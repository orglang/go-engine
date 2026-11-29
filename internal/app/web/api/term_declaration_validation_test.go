package api

import (
	"strings"
	"testing"
)

func validTermVar() AnyTermVarSpec {
	return AnyTermVarSpec{CommPh: "liability", TypeQn: "example.Liability"}
}

func validTermDeclarationRequest() ProcCreateTermDeclarationRequest {
	return ProcCreateTermDeclarationRequest{
		TermQn:    "example.Term",
		LiabVar:   validTermVar(),
		AssetVars: []AnyTermVarSpec{},
	}
}

func TestProcCreateTermDeclarationRequestValidate(t *testing.T) {
	testTermDeclarationRequestValidation(t, func(request ProcCreateTermDeclarationRequest) error {
		return request.Validate()
	})
}

func TestPoolCreateTermDeclarationRequestValidate(t *testing.T) {
	testTermDeclarationRequestValidation(t, func(request ProcCreateTermDeclarationRequest) error {
		poolRequest := PoolCreateTermDeclarationRequest{
			TermQn: request.TermQn, LiabVar: request.LiabVar, AssetVars: request.AssetVars,
		}
		return poolRequest.Validate()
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
		{name: "empty term qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermQn = ""; return r }()},
		{name: "malformed term qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermQn = "example..Term"; return r }()},
		{name: "overlong term qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.TermQn = strings.Repeat("a", 513); return r }()},
		{name: "missing liability variable", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar = AnyTermVarSpec{}; return r }()},
		{name: "empty liability channel", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.CommPh = ""; return r }()},
		{name: "empty liability type qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.TypeQn = ""; return r }()},
		{name: "malformed liability type qn", request: func() ProcCreateTermDeclarationRequest { r := valid; r.LiabVar.TypeQn = "example..Type"; return r }()},
		{name: "nil asset variables", request: func() ProcCreateTermDeclarationRequest { r := valid; r.AssetVars = nil; return r }()},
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
