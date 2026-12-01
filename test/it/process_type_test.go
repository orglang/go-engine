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
	require.Empty(t, cmp.Diff(want, got, procfixture.DescRespCmpOptions...))
}

func TestIntegrationCreateProcessTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, descRN := createProcessDescription(t, client, descNS)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	typeDefReq := harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: descRN}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescRef.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescRef(procfixture.WithDescRN(2))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, procfixture.TypeDefRespCmpOptions...))

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDefResp, err := client.GetProcessTypeDefinition(t.Context(), gotTypeDef.TypeID, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefResp.StatusCode)

	gotSnap, err := harness.DecodeJSON[procfixture.TypeDefSnap](gotTypeDefResp)
	require.NoError(t, err)
	wantSnap := procfixture.NewTypeDefSnap(
		procfixture.WithTypeDefSnapID(gotTypeDef.TypeID),
		procfixture.WithTypeDefSnapDescRef(procfixture.NewDescRef(procfixture.WithDescID(descID), procfixture.WithDescRN(2))),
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
	require.Empty(t, cmp.Diff(want, got, procfixture.DescRespCmpOptions...))
	return got.DescRef.DescID, got.DescRef.DescRN
}

func TestIntegrationCreateProcessTermDeclaration(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, _ := createProcessDescription(t, client, descNS)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: 1}, harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)
	gotTypeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, gotTypeDef.TypeID)
	require.NotEmpty(t, gotTypeDef.DescRef.DescID)
	wantTypeDef := procfixture.NewTypeDefResp(procfixture.WithTypeDefRespRef(procfixture.NewDescRef(procfixture.WithDescRN(2))))
	require.Empty(t, cmp.Diff(wantTypeDef, gotTypeDef, procfixture.TypeDefRespCmpOptions...))

	providerQN := descNS + ".Provider"
	req := harness.ProcCreateTermDeclarationRequest{
		TermName:  "implementation",
		LiabVar:   harness.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []harness.AnyTermVarSpec{},
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDecl, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 2}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDecl.StatusCode)

	gotDecl, err := harness.DecodeJSON[procfixture.TermDeclResp](createdDecl)
	require.NoError(t, err)
	require.NotEmpty(t, gotDecl.TermID)
	require.NotEmpty(t, gotDecl.DescRef.DescID)
	wantDecl := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescRef(procfixture.WithDescRN(3))))
	require.Empty(t, cmp.Diff(wantDecl, gotDecl, procfixture.TermDeclRespCmpOptions...))

	dupResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, req)
	require.NoError(t, err)
	defer func() {
		if err := dupResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, dupResp.StatusCode)

	req.TermName = "implementationSecond"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	nextResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, nextResp.StatusCode)
	gotNext, err := harness.DecodeJSON[procfixture.TermDeclResp](nextResp)
	require.NoError(t, err)
	wantNext := procfixture.NewTermDeclResp(procfixture.WithTermDeclRespRef(procfixture.NewDescRef(procfixture.WithDescRN(4))))
	require.Empty(t, cmp.Diff(wantNext, gotNext, procfixture.TermDeclRespCmpOptions...))

	staleResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, req)
	require.NoError(t, err)
	defer func() {
		if err := staleResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResp.StatusCode)
}
