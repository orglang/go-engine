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

func TestIntegrationCreateProgramAndAttachProcessType(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	typeQN := providerTypeQN

	createdProgram, err := client.CreateProcProgramWithResponse(
		t.Context(),
		api.CreateProcProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())
	require.NotNil(t, createdProgram.JSON201)
	require.NotEmpty(t, createdProgram.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 1, createdProgram.JSON201.ProgRef.ProgRn)

	var expr api.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}))
	typeDefinitionBody := api.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: api.ProcTypeDefSpec{TypeQn: typeQN, TypeExpr: expr},
	}

	createdTypeDefinition, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		createdProgram.JSON201.ProgRef.ProgId,
		&api.CreateProcessTypeDefinitionParams{Rn: createdProgram.JSON201.ProgRef.ProgRn},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())
	require.NotNil(t, createdTypeDefinition.JSON201)
	require.NotEmpty(t, createdTypeDefinition.JSON201.TypeId)
	require.Equal(t, createdProgram.JSON201.ProgRef.ProgId, createdTypeDefinition.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 2, createdTypeDefinition.JSON201.ProgRef.ProgRn)

	gotTypeDefinition, err := client.GetProcessTypeDefinitionWithResponse(
		t.Context(),
		createdTypeDefinition.JSON201.TypeId,
		nil,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefinition.StatusCode())
	require.NotNil(t, gotTypeDefinition.JSON200)
	expectedTypeDefinition := api.ProcTypeDefSnap{
		Ref: api.AnyTypeRef{
			ProgRn: createdTypeDefinition.JSON201.ProgRef.ProgRn,
			TypeId: createdTypeDefinition.JSON201.TypeId,
		},
		Spec: api.ProcTypeDefSpec{
			TypeQn:   typeQN,
			TypeExpr: expr,
		},
	}
	require.Empty(t, cmp.Diff(expectedTypeDefinition, *gotTypeDefinition.JSON200))

	staleResponse, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		createdProgram.JSON201.ProgRef.ProgId,
		&api.CreateProcessTypeDefinitionParams{Rn: createdProgram.JSON201.ProgRef.ProgRn},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}
