package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	poolfixture "orglang/go-engine/test/fixture/pool"
	harness "orglang/go-engine/test/harness"
)

func TestIntegrationCreatePoolDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	createdDescription, err := client.CreatePoolDescription(t.Context(), harness.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	defer createdDescription.Body.Close()
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode)

	description, err := harness.DecodeJSON[poolfixture.DescriptionResponse](createdDescription.Body)
	require.NoError(t, err)
	require.NotEmpty(t, description.DescRef.DescID)
	require.EqualValues(t, 1, description.DescRef.DescRN)
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	descID, descRN := createPoolDescription(t, client, descNS)

	var expr harness.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(harness.PoolTypeOneSpec{}))
	typeDefinitionBody := harness.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: harness.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinition(t.Context(), descID, &harness.CreatePoolTypeDefinitionParams{Rn: descRN}, typeDefinitionBody)
	require.NoError(t, err)
	defer createdTypeDefinition.Body.Close()
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode)

	typeDefinition, err := harness.DecodeJSON[poolfixture.TypeDefinitionResponse](createdTypeDefinition.Body)
	require.NoError(t, err)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, descID, typeDefinition.DescRef.DescID)
	require.EqualValues(t, 2, typeDefinition.DescRef.DescRN)

	staleResponse, err := client.CreatePoolTypeDefinition(t.Context(), descID, &harness.CreatePoolTypeDefinitionParams{Rn: descRN}, typeDefinitionBody)
	require.NoError(t, err)
	defer staleResponse.Body.Close()
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode)
}

func createPoolDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	createdDescription, err := client.CreatePoolDescription(t.Context(), harness.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	defer createdDescription.Body.Close()
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode)

	description, err := harness.DecodeJSON[poolfixture.DescriptionResponse](createdDescription.Body)
	require.NoError(t, err)
	return description.DescRef.DescID, description.DescRef.DescRN
}
