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

	progNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	createdProgram, err := client.CreateProcProgramWithResponse(
		t.Context(),
		api.CreateProcProgramJSONRequestBody{ProgNs: progNS},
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

	progNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	progID, progRN := createProcessProgram(t, client, progNS)

	var expr api.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}))
	typeDefinitionBody := api.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: api.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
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
			TypeName: "Provider",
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

func createProcessProgram(t *testing.T, client *api.ClientWithResponses, progNS string) (string, int64) {
	t.Helper()

	createdProgram, err := client.CreateProcProgramWithResponse(
		t.Context(),
		api.CreateProcProgramJSONRequestBody{ProgNs: progNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())

	program := decodeJSON[programResponse](t, createdProgram.Body)
	return program.ProgRef.ProgID, program.ProgRef.ProgRN
}

func TestIntegrationCreateProcessTermDeclaration(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	progNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	progID, progRN := createProcessProgram(t, client, progNS)

	var expr api.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}))
	createdType, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTypeDefinitionParams{Rn: progRN},
		api.CreateProcessTypeDefinitionJSONRequestBody{
			Spec: api.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
		},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdType.StatusCode())

	providerQN := progNS + ".Provider"
	request := api.CreateProcessTermDeclarationJSONRequestBody{
		TermQn:    "implementation",
		LiabVar:   api.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []api.AnyTermVarSpec{},
	}
	createdDeclaration, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTermDeclarationParams{Rn: 2},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDeclaration.StatusCode())

	created := decodeJSON[termDeclarationResponse](t, createdDeclaration.Body)
	require.NotEmpty(t, created.TermID)
	require.Equal(t, progID, created.ProgRef.ProgID)
	require.EqualValues(t, 3, created.ProgRef.ProgRN)

	duplicate, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, duplicate.StatusCode())

	request.TermQn = "implementation.second"
	next, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, next.StatusCode())
	nextDeclaration := decodeJSON[termDeclarationResponse](t, next.Body)
	require.EqualValues(t, 4, nextDeclaration.ProgRef.ProgRN)

	stale, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		progID,
		&api.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, stale.StatusCode())
}

type termDeclarationResponse struct {
	TermID  string `json:"term_id"`
	ProgRef struct {
		ProgID string `json:"prog_id"`
		ProgRN int64  `json:"prog_rn"`
	} `json:"prog_ref"`
}
