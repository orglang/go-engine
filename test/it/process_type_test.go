package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	procfixture "orglang/go-engine/test/fixture/proc"
	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/harness"
)

func TestIntegrationCreateProcessDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreateProcDescription(t.Context(), ogen.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescPtr.DescID)
	want := procfixture.NewDescResp(procfixture.WithDescRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
}

func TestIntegrationCreateProcessTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, descRN := createProcessDescription(t, client, descNS)

	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	createdTypeDec, err := client.CreateProcessTypeDeclaration(t.Context(), ogen.CreateProcessTypeDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(descRN)}, ogen.ProcCreateTypeDeclarationRequest{
		Spec: ogen.ProcTypeSigSpec{TypeName: "Provider", Vars: []ogen.AnyTypeVarSpec{{Name: "B"}, {Name: "A"}}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string              `json:"type_id"`
		DescPtr procfixture.DescPtr `json:"desc_ptr"`
	}](createdTypeDec)
	require.NoError(t, err)
	require.NotEmpty(t, typeDec.TypeID)
	require.Empty(t, cmp.Diff(int64(2), typeDec.DescPtr.DescRN))

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDec, err := client.GetProcessTypeDeclaration(t.Context(), typeDec.TypeID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDec.StatusCode)
	decSnap, err := harness.DecodeJSON[typeDeclarationSnapshot](gotTypeDec)
	require.NoError(t, err)
	require.NotZero(t, decSnap.SigCK)
	wantSpec := typeSignatureSpec{
		TypeName: "Provider",
		Vars:     []typeVariableSpec{{Name: "A"}, {Name: "B"}},
	}
	require.Empty(t, cmp.Diff(wantSpec, decSnap.Spec))

	var expr ogen.ProcTypeExprSpec
	require.NoError(t, harness.SetProcTypeOneSpec(&expr, ogen.ProcTypeOneSpec{}))
	typeDefReq := ogen.ProcCreateTypeDefinitionRequest{
		Spec: ogen.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), ogen.CreateProcessTypeDefinitionParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(typeDec.DescPtr.DescRN)}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescPtr.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(3))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, gotTypeDef.CmpOptions()...))

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDefResp, err := client.GetProcessTypeDefinition(t.Context(), gotTypeDef.TypeID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefResp.StatusCode)

	gotSnap, err := harness.DecodeJSON[procfixture.TypeDefSnap](gotTypeDefResp)
	require.NoError(t, err)
	wantSnap := procfixture.NewTypeDefSnap(
		procfixture.WithTypeDefSnapID(gotTypeDef.TypeID),
		procfixture.WithTypeDefSnapDescPtr(procfixture.NewDescPtr(procfixture.WithDescID(descID), procfixture.WithDescRN(3))),
		procfixture.WithTypeDefSnapSpec(procfixture.NewTypeDefSpec(procfixture.WithTypeName("Provider"))),
	)
	require.Empty(t, cmp.Diff(wantSnap, gotSnap))

	_, err = client.CreateProcessTypeDefinition(t.Context(), ogen.CreateProcessTypeDefinitionParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(descRN)}, typeDefReq)
	require.Error(t, err)
}

func createProcessDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreateProcDescription(t.Context(), ogen.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescPtr.DescID)
	want := procfixture.NewDescResp(procfixture.WithDescRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
	return got.DescPtr.DescID, got.DescPtr.DescRN
}

func TestIntegrationCreateProcessTermDeclaration(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, _ := createProcessDescription(t, client, descNS)

	// A Type Declaration must exist before its Definition and before Terms can reference it.
	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	createdTypeDec, err := client.CreateProcessTypeDeclaration(t.Context(), ogen.CreateProcessTypeDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(1)}, ogen.ProcCreateTypeDeclarationRequest{
		Spec: ogen.ProcTypeSigSpec{TypeName: "Provider", Vars: []ogen.AnyTypeVarSpec{}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string              `json:"type_id"`
		DescPtr procfixture.DescPtr `json:"desc_ptr"`
	}](createdTypeDec)
	require.NoError(t, err)

	var expr ogen.ProcTypeExprSpec
	require.NoError(t, harness.SetProcTypeOneSpec(&expr, ogen.ProcTypeOneSpec{}))
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), ogen.CreateProcessTypeDefinitionParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(typeDec.DescPtr.DescRN)}, ogen.ProcCreateTypeDefinitionRequest{
		Spec: ogen.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)
	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescPtr.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(3))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, gotTypeDef.CmpOptions()...))

	providerQN := "Provider"
	req := ogen.ProcCreateTermDeclarationRequest{
		TermName:  "implementation",
		LiabVar:   ogen.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []ogen.AnyTermVarSpec{},
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDecl, err := client.CreateProcessTermDeclaration(t.Context(), ogen.CreateProcessTermDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(3)}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDecl.StatusCode)

	gotDecl, err := harness.DecodeJSON[procfixture.TermDeclResp](createdDecl)
	require.NoError(t, err)
	require.NotEmpty(t, gotDecl.TermID)
	require.NotEmpty(t, gotDecl.DescPtr.DescID)
	wantDecl := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(4))))
	require.Empty(t, cmp.Diff(wantDecl, gotDecl, gotDecl.CmpOptions()...))

	_, err = client.CreateProcessTermDeclaration(t.Context(), ogen.CreateProcessTermDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(4)}, req)
	require.Error(t, err)

	req.TermName = "implementationSecond"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	nextResp, err := client.CreateProcessTermDeclaration(t.Context(), ogen.CreateProcessTermDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(4)}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, nextResp.StatusCode)
	gotNext, err := harness.DecodeJSON[procfixture.TermDeclResp](nextResp)
	require.NoError(t, err)
	wantNext := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescPtr(procfixture.WithDescRN(5))))
	require.Empty(t, cmp.Diff(wantNext, gotNext, gotNext.CmpOptions()...))

	_, err = client.CreateProcessTermDeclaration(t.Context(), ogen.CreateProcessTermDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(4)}, req)
	require.Error(t, err)
}
