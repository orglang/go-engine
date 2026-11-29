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

func TestIntegrationCreateProcessProgram(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	createdProgram, err := client.CreateProcProgramWithResponse(
		t.Context(),
		api.CreateProcProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())

	program := decodeJSON[programResponse](t, createdProgram.Body)
	require.NotEmpty(t, program.ProgRef.ProgID)
	require.EqualValues(t, 1, program.ProgRef.ProgRN)
}

func TestIntegrationCreateProcessTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	progID, progRN := createProcessProgram(t, client, providerTypeQN)

	var expr api.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}))
	typeDefinitionBody := api.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: api.ProcTypeDefSpec{TypeQn: providerTypeQN, TypeExpr: expr},
	}

	createdTypeDefinition, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())

	typeDefinition := decodeJSON[typeDefinitionResponse](t, createdTypeDefinition.Body)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, progID, typeDefinition.ProgRef.ProgID)
	require.EqualValues(t, 2, typeDefinition.ProgRef.ProgRN)

	gotTypeDefinition, err := client.GetProcessTypeDefinitionWithResponse(
		t.Context(),
		typeDefinition.TypeID,
		nil,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefinition.StatusCode())

	snapshot := decodeJSON[processTypeDefinitionSnapshot](t, gotTypeDefinition.Body)
	expectedSnapshot := processTypeDefinitionSnapshot{
		Ref: processTypeDefinitionRef{
			ProgRN: 2,
			TypeID: typeDefinition.TypeID,
		},
		Spec: processTypeDefinitionSpec{
			TypeQN:   providerTypeQN,
			TypeExpr: map[string]any{"kind": "one"},
		},
	}
	require.Empty(t, cmp.Diff(expectedSnapshot, snapshot))

	staleResponse, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTypeDefinitionParams{Rn: progRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createProcessProgram(t *testing.T, client *api.ClientWithResponses, providerTypeQN string) (string, int64) {
	t.Helper()

	createdProgram, err := client.CreateProcProgramWithResponse(
		t.Context(),
		api.CreateProcProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())

	program := decodeJSON[programResponse](t, createdProgram.Body)
	return program.ProgRef.ProgID, program.ProgRef.ProgRN
}
