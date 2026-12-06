package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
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

	got, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescRef.DescID)
	want := pool.NewDescResp(pool.WithDescRespRef(pool.NewDescRef(pool.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
}

func TestIntegrationCreatePoolTypeDefinition(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	descID, descRN := createPoolDescription(t, client, descNS)

	// A Definition belongs to an existing logical Type and therefore follows its Declaration.
	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	createdTypeDec, err := client.CreatePoolTypeDeclaration(t.Context(), descID, &harness.CreatePoolTypeDeclarationParams{Rn: descRN}, harness.CreatePoolTypeDeclarationJSONRequestBody{
		Spec: harness.PoolTypeSigSpec{TypeName: "Provider", Vars: []harness.AnyTypeVarSpec{{Name: "B"}, {Name: "A"}}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string       `json:"type_id"`
		DescRef pool.DescRef `json:"desc_ref"`
	}](createdTypeDec)
	require.NoError(t, err)
	require.NotEmpty(t, typeDec.TypeID)
	require.Equal(t, int64(2), typeDec.DescRef.DescRN)

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDec, err := client.GetPoolTypeDeclaration(t.Context(), typeDec.TypeID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDec.StatusCode)
	decSnap, err := harness.DecodeJSON[typeDeclarationSnapshot](gotTypeDec)
	require.NoError(t, err)
	require.NotZero(t, decSnap.SigCK)
	require.Equal(t, "Provider", decSnap.Spec.TypeName)
	require.Len(t, decSnap.Spec.Vars, 2)
	require.Equal(t, "A", decSnap.Spec.Vars[0].Name)
	require.Equal(t, "B", decSnap.Spec.Vars[1].Name)

	expr, err := harness.NewPoolTypeExprSpec(pool.NewTypeExpr())
	require.NoError(t, err)
	typeDefReq := harness.CreatePoolTypeDefinitionJSONRequestBody{
		Spec: harness.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreatePoolTypeDefinition(t.Context(), descID, &harness.CreatePoolTypeDefinitionParams{Rn: typeDec.DescRef.DescRN}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	got, err := harness.DecodeJSON[pool.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, got.TypeID)
	require.NotEmpty(t, got.DescRef.DescID)
	want := pool.NewTypeDefResp(pool.WithTypeDefRespRef(pool.NewDescRef(pool.WithDescRN(3))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))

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

	got, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescRef.DescID)
	want := pool.NewDescResp(pool.WithDescRespRef(pool.NewDescRef(pool.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
	return got.DescRef.DescID, got.DescRef.DescRN
}

type typeDeclarationSnapshot struct {
	SigCK int64              `json:"sig_ck"`
	Spec  typeSignatureSpec  `json:"spec"`
}

type typeSignatureSpec struct {
	TypeName string             `json:"type_name"`
	Vars     []typeVariableSpec `json:"vars"`
}

type typeVariableSpec struct {
	Name string `json:"name"`
}
