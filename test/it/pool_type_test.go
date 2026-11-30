package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	api "orglang/go-engine/test"
)

func TestIntegrationCreatePoolDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewClientWithResponses(h.BaseURL, harness.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	createdDescription, err := client.CreatePoolDescriptionWithResponse(
		t.Context(),
		harness.CreatePoolDescriptionJSONRequestBody{DescNs: descNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode())

	description := decodeJSON[descriptionResponse](t, createdDescription.Body)
	require.NotEmpty(t, description.DescRef.DescID)
	require.EqualValues(t, 1, description.DescRef.DescRN)
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewClientWithResponses(h.BaseURL, harness.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	descID, descRN := createPoolDescription(t, client, descNS)

	var expr harness.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(harness.PoolTypeOneSpec{}))
	typeDefinitionBody := harness.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: harness.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&harness.CreatePoolTypeDefinitionParams{Rn: descRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())

	typeDefinition := decodeJSON[typeDefinitionResponse](t, createdTypeDefinition.Body)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, descID, typeDefinition.DescRef.DescID)
	require.EqualValues(t, 2, typeDefinition.DescRef.DescRN)

	staleResponse, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&harness.CreatePoolTypeDefinitionParams{Rn: descRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createPoolDescription(t *testing.T, client *harness.ClientWithResponses, descNS string) (string, int64) {
	t.Helper()

	createdDescription, err := client.CreatePoolDescriptionWithResponse(
		t.Context(),
		harness.CreatePoolDescriptionJSONRequestBody{DescNs: descNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode())

	description := decodeJSON[descriptionResponse](t, createdDescription.Body)
	return description.DescRef.DescID, description.DescRef.DescRN
}
