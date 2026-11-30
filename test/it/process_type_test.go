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

func TestIntegrationCreateProcessDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewClientWithResponses(h.BaseURL, harness.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	createdDescription, err := client.CreateProcDescriptionWithResponse(
		t.Context(),
		harness.CreateProcDescriptionJSONRequestBody{DescNs: descNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode())

	description := decodeJSON[descriptionResponse](t, createdDescription.Body)
	require.NotEmpty(t, description.DescRef.DescID)
	require.EqualValues(t, 1, description.DescRef.DescRN)
}

func TestIntegrationCreateProcessTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewClientWithResponses(h.BaseURL, harness.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, descRN := createProcessDescription(t, client, descNS)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	typeDefinitionBody := harness.CreateProcessTypeDefinitionJSONRequestBody{
		Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
	}

	createdTypeDefinition, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTypeDefinitionParams{Rn: descRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDefinition.StatusCode())

	typeDefinition := decodeJSON[typeDefinitionResponse](t, createdTypeDefinition.Body)
	require.NotEmpty(t, typeDefinition.TypeID)
	require.Equal(t, descID, typeDefinition.DescRef.DescID)
	require.EqualValues(t, 2, typeDefinition.DescRef.DescRN)

	gotTypeDefinition, err := client.GetProcessTypeDefinitionWithResponse(
		t.Context(),
		typeDefinition.TypeID,
		nil,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDefinition.StatusCode())

	snapshot := decodeJSON[processTypeDefinitionSnapshot](t, gotTypeDefinition.Body)
	expectedSnapshot := processTypeDefinitionSnapshot{
		TypeID: typeDefinition.TypeID,
		DescRef: descriptionRefResponse{
			DescID: descID,
			DescRN: 2,
		},
		Spec: processTypeDefinitionSpec{
			TypeName: "Provider",
			TypeExpr: map[string]any{"kind": "one"},
		},
	}
	require.Empty(t, cmp.Diff(expectedSnapshot, snapshot))

	staleResponse, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTypeDefinitionParams{Rn: descRN},
		typeDefinitionBody,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode())
}

func createProcessDescription(t *testing.T, client *harness.ClientWithResponses, descNS string) (string, int64) {
	t.Helper()

	createdDescription, err := client.CreateProcDescriptionWithResponse(
		t.Context(),
		harness.CreateProcDescriptionJSONRequestBody{DescNs: descNS},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDescription.StatusCode())

	description := decodeJSON[descriptionResponse](t, createdDescription.Body)
	return description.DescRef.DescID, description.DescRef.DescRN
}

func TestIntegrationCreateProcessTermDeclaration(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewClientWithResponses(h.BaseURL, harness.WithHTTPClient(h.Client))
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.process.%s", xid.New().String())
	descID, descRN := createProcessDescription(t, client, descNS)

	var expr harness.ProcTypeExprSpec
	require.NoError(t, expr.FromProcTypeOneSpec(harness.ProcTypeOneSpec{}))
	createdType, err := client.CreateProcessTypeDefinitionWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTypeDefinitionParams{Rn: descRN},
		harness.CreateProcessTypeDefinitionJSONRequestBody{
			Spec: harness.ProcTypeDefSpec{TypeName: "Provider", TypeExpr: expr},
		},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdType.StatusCode())

	providerQN := descNS + ".Provider"
	request := harness.CreateProcessTermDeclarationJSONRequestBody{
		TermName:  "implementation",
		LiabVar:   harness.AnyTermVarSpec{CommPh: "liability", TypeQn: providerQN},
		AssetVars: []harness.AnyTermVarSpec{},
	}
	createdDeclaration, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTermDeclarationParams{Rn: 2},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDeclaration.StatusCode())

	created := decodeJSON[termDeclarationResponse](t, createdDeclaration.Body)
	require.NotEmpty(t, created.TermID)
	require.Equal(t, descID, created.DescRef.DescID)
	require.EqualValues(t, 3, created.DescRef.DescRN)

	duplicate, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, duplicate.StatusCode())

	request.TermName = "implementationSecond"
	next, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, next.StatusCode())
	nextDeclaration := decodeJSON[termDeclarationResponse](t, next.Body)
	require.EqualValues(t, 4, nextDeclaration.DescRef.DescRN)

	stale, err := client.CreateProcessTermDeclarationWithResponse(
		t.Context(),
		descID,
		&harness.CreateProcessTermDeclarationParams{Rn: 3},
		request,
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, stale.StatusCode())
}

type termDeclarationResponse struct {
	TermID  string                 `json:"term_id"`
	DescRef descriptionRefResponse `json:"desc_ref"`
}
