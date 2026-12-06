package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	procfixture "orglang/go-engine/test/fixture/proc"
	"orglang/go-engine/test/harness"
)

func TestIntegrationCreateProcessDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreateProcDescription(t.Context(), harness.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescRef.DescID)
	want := procfixture.NewDescResp(procfixture.WithDescRespRef(procfixture.NewDescRef(procfixture.WithDescRN(1))))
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
	createdTypeDec, err := client.CreateProcessTypeDeclaration(t.Context(), descID, &harness.CreateProcessTypeDeclarationParams{Rn: descRN}, harness.CreateProcessTypeDeclarationJSONRequestBody{
		Spec: harness.ProcTypeSigSpec{TypeName: "Provider", Vars: []harness.AnyTypeVarSpec{{Name: "B"}, {Name: "A"}}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string              `json:"type_id"`
		DescRef procfixture.DescRef `json:"desc_ref"`
	}](createdTypeDec)
	require.NoError(t, err)
	require.NotEmpty(t, typeDec.TypeID)
	require.Equal(t, int64(2), typeDec.DescRef.DescRN)

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDec, err := client.GetProcessTypeDeclaration(t.Context(), typeDec.TypeID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDec.StatusCode)
	decSnap, err := harness.DecodeJSON[struct {
		SigCK int64 `json:"sig_ck"`
		Spec  struct {
			TypeName string `json:"type_name"`
			Vars     []struct {
				Name string `json:"name"`
			} `json:"vars"`
		} `json:"spec"`
	}](gotTypeDec)
	require.NoError(t, err)
	require.NotZero(t, decSnap.SigCK)
	require.Equal(t, "Provider", decSnap.Spec.TypeName)
	require.Len(t, decSnap.Spec.Vars, 2)
	require.Equal(t, "A", decSnap.Spec.Vars[0].Name)
	require.Equal(t, "B", decSnap.Spec.Vars[1].Name)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	typeDefReq := harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: typeDec.DescRef.DescRN}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescRef.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescRef(procfixture.WithDescRN(3))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, gotTypeDef.CmpOptions()...))

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDefResp, err := client.GetProcessTypeDefinition(t.Context(), gotTypeDef.TypeID, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefResp.StatusCode)

	gotSnap, err := harness.DecodeJSON[procfixture.TypeDefSnap](gotTypeDefResp)
	require.NoError(t, err)
	wantSnap := procfixture.NewTypeDefSnap(
		procfixture.WithTypeDefSnapID(gotTypeDef.TypeID),
		procfixture.WithTypeDefSnapDescRef(procfixture.NewDescRef(procfixture.WithDescID(descID), procfixture.WithDescRN(3))),
		procfixture.WithTypeDefSnapSpec(procfixture.NewTypeDefSpec(procfixture.WithTypeName("Provider"))),
	)
	require.Empty(t, cmp.Diff(wantSnap, gotSnap))

	staleResp, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: descRN}, typeDefReq)
	require.NoError(t, err)
	defer func() {
		if err := staleResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResp.StatusCode)
}

func createProcessDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreateProcDescription(t.Context(), harness.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescRef.DescID)
	want := procfixture.NewDescResp(procfixture.WithDescRespRef(procfixture.NewDescRef(procfixture.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
	return got.DescRef.DescID, got.DescRef.DescRN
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
	createdTypeDec, err := client.CreateProcessTypeDeclaration(t.Context(), descID, &harness.CreateProcessTypeDeclarationParams{Rn: 1}, harness.CreateProcessTypeDeclarationJSONRequestBody{
		Spec: harness.ProcTypeSigSpec{TypeName: "Provider", Vars: []harness.AnyTypeVarSpec{}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string              `json:"type_id"`
		DescRef procfixture.DescRef `json:"desc_ref"`
	}](createdTypeDec)
	require.NoError(t, err)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: typeDec.DescRef.DescRN}, harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)
	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescRef.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescRef(procfixture.WithDescRN(3))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, gotTypeDef.CmpOptions()...))

	providerQN := descNS + ".Provider"
	req := harness.ProcCreateTermDeclarationRequest{
		TermName:  "implementation",
		LiabVar:   harness.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []harness.AnyTermVarSpec{},
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDecl, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDecl.StatusCode)

	gotDecl, err := harness.DecodeJSON[procfixture.TermDeclResp](createdDecl)
	require.NoError(t, err)
	require.NotEmpty(t, gotDecl.TermID)
	require.NotEmpty(t, gotDecl.DescRef.DescID)
	wantDecl := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescRef(procfixture.WithDescRN(4))))
	require.Empty(t, cmp.Diff(wantDecl, gotDecl, gotDecl.CmpOptions()...))

	dupResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 4}, req)
	require.NoError(t, err)
	defer func() {
		if err := dupResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, dupResp.StatusCode)

	req.TermName = "implementationSecond"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	nextResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 4}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, nextResp.StatusCode)
	gotNext, err := harness.DecodeJSON[procfixture.TermDeclResp](nextResp)
	require.NoError(t, err)
	wantNext := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescRef(procfixture.WithDescRN(5))))
	require.Empty(t, cmp.Diff(wantNext, gotNext, gotNext.CmpOptions()...))

	staleResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 4}, req)
	require.NoError(t, err)
	defer func() {
		if err := staleResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResp.StatusCode)
}
