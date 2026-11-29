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

func TestIntegrationCreateProgramAndAttachPoolType(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(h.BaseURL, api.WithHTTPClient(h.Client))
	require.NoError(t, err)

	providerTypeQN := fmt.Sprintf("integration.pool.provider.%s", xid.New().String())
	typeQN := fmt.Sprintf("integration.pool.type.%s", xid.New().String())

	createdProgram, err := client.CreatePoolProgramWithResponse(
		t.Context(),
		api.CreatePoolProgramJSONRequestBody{TypeQn: providerTypeQN},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdProgram.StatusCode())
	require.NotNil(t, createdProgram.JSON201)
	require.NotEmpty(t, createdProgram.JSON201.ProgRef.ProgId)
	require.EqualValues(t, 1, createdProgram.JSON201.ProgRef.ProgRn)

	var expr api.PoolTypeExprSpec
	require.NoError(t, expr.FromPoolTypeOneSpec(api.PoolTypeOneSpec{}))
	typeDefinitionBody := api.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: api.PoolTypeDefSpec{Qn: typeQN, Expr: expr},
	}
	withRevision := func(revision int64) api.RequestEditorFn {
		return func(_ context.Context, req *http.Request) error {
			query := req.URL.Query()
			query.Set("rn", strconv.FormatInt(revision, 10))
			req.URL.RawQuery = query.Encode()
			return nil
		}
	}

	createdTypeDefinition, err := client.CreatePoolTypeDefinitionWithResponse(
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

	staleResponse, err := client.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		createdProgram.JSON201.ProgRef.ProgId,
		typeDefinitionBody,
		withRevision(createdProgram.JSON201.ProgRef.ProgRn),
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}
