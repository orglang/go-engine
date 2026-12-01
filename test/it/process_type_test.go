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
	createdDescription, err := client.CreateProcDescription(t.Context(), harness.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode)

	description, err := harness.DecodeJSON[procfixture.DescriptionResponse](createdDescription)
	require.NoError(t, err)
	require.NotEmpty(t, description.DescRef.DescID)
	require.EqualValues(t, 1, description.DescRef.DescRN)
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
	typeDefinitionBody := harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDefinition, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: descRN}, typeDefinitionBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode)

	typeDefinition, err := harness.DecodeJSON[procfixture.TypeDefinitionResponse](createdTypeDefinition)
	require.NoError(t, err)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, descID, typeDefinition.DescRef.DescID)
	require.EqualValues(t, 2, typeDefinition.DescRef.DescRN)

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDefinition, err := client.GetProcessTypeDefinition(t.Context(), typeDefinition.TypeID, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefinition.StatusCode)

	snapshot, err := harness.DecodeJSON[procfixture.TypeDefinitionSnapshot](gotTypeDefinition)
	require.NoError(t, err)
	expectedSnapshot := procfixture.NewTypeDefinitionSnapshotWith(
		procfixture.WithSnapshotTypeID(typeDefinition.TypeID),
		procfixture.WithSnapshotDescriptionRef(procfixture.NewDescriptionRefWith(procfixture.WithDescID(descID), procfixture.WithDescRN(2))),
		procfixture.WithSnapshotSpec(procfixture.NewTypeDefinitionSpecWith(procfixture.WithTypeName("Provider"))),
	)
	require.Empty(t, cmp.Diff(expectedSnapshot, snapshot))

	staleResponse, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: descRN}, typeDefinitionBody)
	require.NoError(t, err)
	defer func() {
		if err := staleResponse.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode)
}

func createProcessDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDescription, err := client.CreateProcDescription(t.Context(), harness.ProcCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode)

	description, err := harness.DecodeJSON[procfixture.DescriptionResponse](createdDescription)
	require.NoError(t, err)
	return description.DescRef.DescID, description.DescRef.DescRN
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
	createdType, err := client.CreateProcessTypeDefinition(t.Context(), descID, &harness.CreateProcessTypeDefinitionParams{Rn: 1}, harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	})
	require.NoError(t, err)
	defer func() {
		if err := createdType.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusCreated, createdType.StatusCode)

	providerQN := descNS + ".Provider"
	request := harness.ProcCreateTermDeclarationRequest{
		TermName:  "implementation",
		LiabVar:   harness.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []harness.AnyTermVarSpec{},
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDeclaration, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 2}, request)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDeclaration.StatusCode)

	created, err := harness.DecodeJSON[procfixture.TermDeclarationResponse](createdDeclaration)
	require.NoError(t, err)
	require.NotEmpty(t, created.TermID)
	require.Equal(t, descID, created.DescRef.DescID)
	require.EqualValues(t, 3, created.DescRef.DescRN)

	duplicate, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, request)
	require.NoError(t, err)
	defer func() {
		if err := duplicate.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, duplicate.StatusCode)

	request.TermName = "implementationSecond"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	next, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, request)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, next.StatusCode)
	nextDeclaration, err := harness.DecodeJSON[procfixture.TermDeclarationResponse](next)
	require.NoError(t, err)
	require.EqualValues(t, 4, nextDeclaration.DescRef.DescRN)

	stale, err := client.CreateProcessTermDeclaration(t.Context(), descID, &harness.CreateProcessTermDeclarationParams{Rn: 3}, request)
	require.NoError(t, err)
	defer func() {
		if err := stale.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, stale.StatusCode)
}
