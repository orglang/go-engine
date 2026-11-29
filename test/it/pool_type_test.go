package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	api "orglang/go-engine/test"
)

func TestIntegrationCreatePoolProgram(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	progNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	createdProgram, err := client.CreatePoolProgramWithResponse(
		t.Context(),
		api.CreatePoolProgramJSONRequestBody{ProgNs: progNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())

	program := decodeJSON[programResponse](t, createdProgram.Body)
	require.NotEmpty(t, program.ProgRef.ProgID)
	require.EqualValues(t, 1, program.ProgRef.ProgRN)
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	progNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	progID, progRN := createPoolProgram(t, client, progNS)

	var expr api.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(api.PoolTypeOneSpec{}))
	typeDefinitionBody := api.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: api.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreatePoolTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())

	typeDefinition := decodeJSON[typeDefinitionResponse](t, createdTypeDefinition.Body)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, progID, typeDefinition.ProgRef.ProgID)
	require.EqualValues(t, 2, typeDefinition.ProgRef.ProgRN)

	staleResponse, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreatePoolTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createPoolProgram(t *testing.T, client *api.ClientWithResponses, progNS string) (string, int64) {
	t.Helper()

	createdProgram, err := client.CreatePoolProgramWithResponse(
		t.Context(),
		api.CreatePoolProgramJSONRequestBody{ProgNs: progNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())

	program := decodeJSON[programResponse](t, createdProgram.Body)
	return program.ProgRef.ProgID, program.ProgRef.ProgRN
}
