package it

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/lib/e2e/api"
)

func TestIntegrationCreateProgramAndAttachProcessType(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	typeQN := fmt.Sprintf("integration.process.type.%s", xid.New().String())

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
	withRevision := func(revision int64) api.RequestEditorFn {
		return func(_ context.Context, req *http.Request) error {
			query := req.URL.Query()
			query.Set("rn", strconv.FormatInt(revision, 10))
			req.URL.RawQuery = query.Encode()
			return nil
		}
	}

	createdTypeDefinition, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		createdProgram.JSON201.ProgRef.ProgId,
		typeDefinitionBody,
		withRevision(createdProgram.JSON201.ProgRef.ProgRn),
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())
	require.NotNil(t, createdTypeDefinition.JSON201)
	require.NotEmpty(t, createdTypeDefinition.JSON201.TypeId)
	require.Equal(t, createdProgram.JSON201.ProgRef.ProgId, createdTypeDefinition.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 2, createdTypeDefinition.JSON201.ProgRef.ProgRn)

	staleResponse, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		createdProgram.JSON201.ProgRef.ProgId,
		typeDefinitionBody,
		withRevision(createdProgram.JSON201.ProgRef.ProgRn),
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}
