package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/test/fixture/pool"
	"orglang/go-engine/test/harness"
)

func TestIntegrationCreatePoolDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreatePoolDescription(t.Context(), harness.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	desc, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, desc.DescRef.DescID)
	require.EqualValues(t, 1, desc.DescRef.DescRN)
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	descID, descRN := createPoolDescription(t, client, descNS)

	expr, err := harness.NewPoolTypeExprSpec(pool.NewTypeExpr())
	require.NoError(t, err)
	typeDefReq := harness.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: harness.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreatePoolTypeDefinition(t.Context(), descID, &harness.CreatePoolTypeDefinitionParams{Rn: descRN}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	typeDef, err := harness.DecodeJSON[pool.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, typeDef.TypeID)
	require.Equal(t, descID, typeDef.DescRef.DescID)
	require.EqualValues(t, 2, typeDef.DescRef.DescRN)

	staleResp, err := client.CreatePoolTypeDefinition(t.Context(), descID, &harness.CreatePoolTypeDefinitionParams{Rn: descRN}, typeDefReq)
	require.NoError(t, err)
	defer func() {
		if err := staleResp.Body.Close(); err != nil {
			t.Errorf("close stale response body: %v", err)
		}
	}()
	require.Equal(t, http.StatusConflict, staleResp.StatusCode)
}

func createPoolDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreatePoolDescription(t.Context(), harness.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	desc, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	return desc.DescRef.DescID, desc.DescRef.DescRN
}
