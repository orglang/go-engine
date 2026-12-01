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

	desc, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, desc.DescRef.DescID)
	require.EqualValues(t, 1, desc.DescRef.DescRN)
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
	createdTypeDefDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: descRN}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefDef.StatusCode)

	typeDef, err := harness.DecodeJSON[procfixture.TypeDefResp](createdTypeDefDef)
	require.NoError(t, err)
	require.NotEmpty(t, typeDef.TypeID)
	require.Equal(t, descID, typeDef.DescRef.DescID)
	require.EqualValues(t, 2, typeDef.DescRef.DescRN)

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDef, err := client.GetProcessTypeDefinition(t.Context(), typeDef.TypeID, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDef.StatusCode)

	gotSnap, err := harness.DecodeJSON[procfixture.TypeDefSnap](gotTypeDef)
	require.NoError(t, err)
	wantSnap := procfixture.NewTypeDefSnap(
		procfixture.WithTypeDefSnapID(typeDef.TypeID),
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

	desc, err := harness.DecodeJSON[procfixture.DescResp](createdDesc)
	require.NoError(t, err)
	return desc.DescRef.DescID, desc.DescRef.DescRN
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
	createdTypeDef, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: 1}, harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	})
	require.NoError(t, err)
	defer func() {
		if err := createdTypeDef.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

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

	declResp, err := harness.DecodeJSON[procfixture.TermDeclResp](createdDecl)
	require.NoError(t, err)
	require.NotEmpty(t, declResp.TermID)
	require.Equal(t, descID, declResp.DescRef.DescID)
	require.EqualValues(t, 3, declResp.DescRef.DescRN)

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
	nextDecl, err := harness.DecodeJSON[procfixture.TermDeclResp](nextResp)
	require.NoError(t, err)
	require.EqualValues(t, 4, nextDecl.DescRef.DescRN)

	staleResp, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, req)
	require.NoError(t, err)
	defer func() {
		if err := staleResp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResp.StatusCode)
}
