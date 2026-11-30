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
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	createdDescription, err := client.CreatePoolDescriptionWithResponse(
		t.Context(),
		api.CreatePoolDescriptionJSONRequestBody{DescNs: descNS},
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
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	descID, descRN := createPoolDescription(t, client, descNS)

	var expr api.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(api.PoolTypeOneSpec{}))
	typeDefinitionBody := api.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: api.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&api.CreatePoolTypeDefinitionParams{Rn: descRN},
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
		&api.CreatePoolTypeDefinitionParams{Rn: descRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createPoolDescription(t *testing.T, client *api.ClientWithResponses, descNS string) (string, int64) {
	t.Helper()

	createdDescription, err := client.CreatePoolDescriptionWithResponse(
		t.Context(),
		api.CreatePoolDescriptionJSONRequestBody{DescNs: descNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode())

	description := decodeJSON[descriptionResponse](t, createdDescription.Body)
	return description.DescRef.DescID, description.DescRef.DescRN
}
