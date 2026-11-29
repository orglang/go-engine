package it

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/lib/e2e/api"
)

func TestIntegrationCreateAndRetrieveProcessType(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(
		h.BaseURL,
		api.WithHTTPClient(h.Client),
	)
	require.NoError(t, err, "create E2E API client")

	typeQN := fmt.Sprintf("integration.test.%s", xid.New().String())
	var typeExpr api.ProcTypeExprSpec
	require.NoError(t, typeExpr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}), "build process type expression")

	created, err := client.CreateProcessTypeDefinitionWithResponse(
		context.Background(),
		api.CreateProcessTypeDefinitionJSONRequestBody{
			TypeQn:   typeQN,
			TypeExpr: typeExpr,
		},
	)
	require.NoError(t, err, "create process type through E2E API client")
	require.Equal(t, http.StatusCreated, created.StatusCode())
	require.NotNil(t, created.JSON201, "create process type response should contain a type reference")

	retrieved, err := client.GetProcessTypeDefinitionWithResponse(
		context.Background(),
		created.JSON201.TypeId,
		nil,
	)
	require.NoError(t, err, "retrieve process type through E2E API client")
	require.Equal(t, http.StatusOK, retrieved.StatusCode())
	require.NotNil(t, retrieved.JSON200, "retrieve process type response should contain a snapshot")
	require.Equal(t, created.JSON201.TypeId, retrieved.JSON200.Ref.TypeId)
	require.Equal(t, typeQN, retrieved.JSON200.Spec.TypeQn)
}
