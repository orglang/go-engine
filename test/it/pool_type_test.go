package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	api "orglang/go-engine/test"
)

func TestIntegrationCreatePoolProgram(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.pool.provider.%s", xid.New().String())
	createdProgram, err := client.CreatePoolProgramWithResponse(
		t.Context(),
		api.CreatePoolProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())
	require.NotNil(t, createdProgram.JSON201)
	require.NotEmpty(t, createdProgram.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 1, createdProgram.JSON201.ProgRef.ProgRn)
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.pool.provider.%s", xid.New().String())
	progID, progRN := createPoolProgram(t, client, providerTypeQN)
	typeQN := providerTypeQN

	var expr api.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(api.PoolTypeOneSpec{}))
	typeDefinitionBody := api.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: api.PoolTypeDefSpec{Qn: typeQN, Expr: expr},
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreatePoolTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())
	require.NotNil(t, createdTypeDefinition.JSON201)
	require.NotEmpty(t, createdTypeDefinition.JSON201.TypeId)
	require.Equal(t, progID, createdTypeDefinition.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 2, createdTypeDefinition.JSON201.ProgRef.ProgRn)

	gotTypeDefinition, err := client.GetPoolTypeDefinitionWithResponse(
		t.Context(),
		createdTypeDefinition.JSON201.TypeId,
		nil,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefinition.StatusCode())
	require.NotNil(t, gotTypeDefinition.JSON200)
	expectedTypeDefinition := api.PoolTypeDefSnap{
		Ref: api.AnyTypeRef{
			ProgRn: createdTypeDefinition.JSON201.ProgRef.ProgRn,
			TypeId: createdTypeDefinition.JSON201.TypeId,
		},
		Expr: expr,
	}
	require.Empty(t, cmp.Diff(expectedTypeDefinition, *gotTypeDefinition.JSON200))

	staleResponse, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreatePoolTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createPoolProgram(t *testing.T, client *api.ClientWithResponses, providerTypeQN string) (string, int64) {
	t.Helper()

	createdProgram, err := client.CreatePoolProgramWithResponse(
		t.Context(),
		api.CreatePoolProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())
	require.NotNil(t, createdProgram.JSON201)
	require.NotEmpty(t, createdProgram.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 1, createdProgram.JSON201.ProgRef.ProgRn)

	return createdProgram.JSON201.ProgRef.ProgId, createdProgram.JSON201.ProgRef.ProgRn
}
