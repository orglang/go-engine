package it

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/test/fixture/pool"
	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/harness"
)

func TestIntegrationCreatePoolDescription(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	client, err := harness.NewAPIClient(h.BaseURL, h.Client)
	require.NoError(t, err)

	descNS := fmt.Sprintf("integration.pool.%s", xid.New().String())
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreatePoolDescription(t.Context(), ogen.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescPtr.DescID)
	want := pool.NewDescResp(pool.WithDescRespRef(pool.NewDescPtr(pool.WithDescRN(1))))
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
	createdTypeDec, err := client.CreatePoolTypeDeclaration(t.Context(), ogen.CreatePoolTypeDeclarationParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(descRN)}, ogen.PoolCreateTypeDeclarationRequest{
		Spec: ogen.PoolTypeSigSpec{TypeName: "Provider", Vars: []ogen.AnyTypeVarSpec{{Name: "B"}, {Name: "A"}}},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDec.StatusCode)
	typeDec, err := harness.DecodeJSON[struct {
		TypeID  string       `json:"type_id"`
		DescPtr pool.DescPtr `json:"desc_ptr"`
	}](createdTypeDec)
	require.NoError(t, err)
	require.NotEmpty(t, typeDec.TypeID)
	require.Empty(t, cmp.Diff(int64(2), typeDec.DescPtr.DescRN))

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	gotTypeDec, err := client.GetPoolTypeDeclaration(t.Context(), typeDec.TypeID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, gotTypeDec.StatusCode)
	decSnap, err := harness.DecodeJSON[typeDeclarationSnapshot](gotTypeDec)
	require.NoError(t, err)
	require.NotZero(t, decSnap.SigCK)
	wantSpec := typeSignatureSpec{
		TypeName: "Provider",
		Vars:     []typeVariableSpec{{Name: "A"}, {Name: "B"}},
	}
	require.Empty(t, cmp.Diff(wantSpec, decSnap.Spec))

	expr, err := harness.NewPoolTypeExprSpec(pool.NewTypeExpr())
	require.NoError(t, err)
	typeDefReq := ogen.PoolCreateTypeDefinitionRequest{
		Spec: ogen.PoolTypeDefSpec{TypeName: "Provider", Expr: expr},
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := client.CreatePoolTypeDefinition(t.Context(), ogen.CreatePoolTypeDefinitionParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(typeDec.DescPtr.DescRN)}, typeDefReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdTypeDef.StatusCode)

	got, err := harness.DecodeJSON[pool.TypeDefResp](createdTypeDef)
	require.NoError(t, err)
	require.NotEmpty(t, got.TypeID)
	require.NotEmpty(t, got.DescPtr.DescID)
	want := pool.NewTypeDefResp(pool.WithTypeDefRespRef(pool.NewDescPtr(pool.WithDescRN(3))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))

	_, err = client.CreatePoolTypeDefinition(t.Context(), ogen.CreatePoolTypeDefinitionParams{DescId: ogen.AnyIdentity(descID), Rn: ogen.AnyRevnum(descRN)}, typeDefReq)
	require.Error(t, err)
}

func createPoolDescription(t *testing.T, client *harness.Client, descNS string) (string, int64) {
	t.Helper()

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := client.CreatePoolDescription(t.Context(), ogen.PoolCreateDescriptionRequest{DescNs: descNS})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createdDesc.StatusCode)

	got, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	require.NoError(t, err)
	require.NotEmpty(t, got.DescPtr.DescID)
	want := pool.NewDescResp(pool.WithDescRespRef(pool.NewDescPtr(pool.WithDescRN(1))))
	require.Empty(t, cmp.Diff(want, got, got.CmpOptions()...))
	return got.DescPtr.DescID, got.DescPtr.DescRN
}

type typeDeclarationSnapshot struct {
	SigCK int64             `json:"sig_ck"`
	Spec  typeSignatureSpec `json:"spec"`
}

type typeSignatureSpec struct {
	TypeName string             `json:"type_name"`
	Vars     []typeVariableSpec `json:"vars"`
}

type typeVariableSpec struct {
	Name string `json:"name"`
}
