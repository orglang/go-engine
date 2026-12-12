package it

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

type diagnosticRoundTripper struct {
	base http.RoundTripper
	t    *testing.T
}

func (rt diagnosticRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	base := rt.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err != nil || resp.StatusCode < http.StatusBadRequest {
		return resp, err
	}
	body, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if readErr != nil {
		rt.t.Errorf("%s %s returned HTTP %d; read diagnostic response: %v", req.Method, req.URL, resp.StatusCode, readErr)
	} else {
		rt.t.Errorf("%s %s returned HTTP %d: %s", req.Method, req.URL, resp.StatusCode, body)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

func TestIntegrationPatchDescriptionAggregates(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	httpClient := *h.Client
	httpClient.Transport = diagnosticRoundTripper{base: h.Client.Transport, t: t}
	client, err := ogenapi.NewClient(h.BaseURL, ogenapi.WithClient(&httpClient))
	require.NoError(t, err)

	t.Run("pool", func(t *testing.T) {
		ns := ogenapi.AnyUniqsym("org.test.pool_patch_" + xid.New().String())
		request := poolPatchRequest()
		created, err := client.EditPoolDescription(t.Context(), request, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), created.DescPtr.DescRn)

		unchanged, err := client.EditPoolDescription(t.Context(), request, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: created.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr, unchanged.DescPtr)

		renamedNS := ogenapi.AnyUniqsym("org.test.pool_patch_renamed_" + xid.New().String())
		renameRequest := &ogenapi.PoolEditDescriptionRequest{}
		renameRequest.Decl.SetTo(ogenapi.AnyDescDeclSpec{DescNs: ogenapi.OptAnyUniqsym{Value: renamedNS, Set: true}})
		renamed, err := client.EditPoolDescription(t.Context(), renameRequest, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: unchanged.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr.DescID, renamed.DescPtr.DescID)
		require.Equal(t, ogenapi.AnyRevnum(2), renamed.DescPtr.DescRn)

		// Imports are part of the description aggregate and are edited through the API.
		importerNS := ogenapi.AnyUniqsym("org.test.pool_importer_" + xid.New().String())
		importRequest := &ogenapi.PoolEditDescriptionRequest{}
		importRequest.Decl.SetTo(ogenapi.AnyDescDeclSpec{
			ImpVars: []ogenapi.AnyImpVarSpec{{DescNs: renamedNS, AliasName: "shared"}},
		})
		imported, err := client.EditPoolDescription(t.Context(), importRequest, ogenapi.EditPoolDescriptionParams{
			Ns: importerNS, Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), imported.DescPtr.DescRn)

		unchangedImport, err := client.EditPoolDescription(t.Context(), importRequest, ogenapi.EditPoolDescriptionParams{
			Ns: importerNS, Rn: imported.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, imported.DescPtr, unchangedImport.DescPtr)
	})

	t.Run("process", func(t *testing.T) {
		ns := ogenapi.AnyUniqsym("org.test.proc_patch_" + xid.New().String())
		request := procPatchRequest()
		created, err := client.EditProcDescription(t.Context(), request, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), created.DescPtr.DescRn)

		unchanged, err := client.EditProcDescription(t.Context(), request, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: created.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr, unchanged.DescPtr)

		renamedNS := ogenapi.AnyUniqsym("org.test.proc_patch_renamed_" + xid.New().String())
		renameRequest := &ogenapi.ProcEditDescriptionRequest{}
		renameRequest.Decl.SetTo(ogenapi.AnyDescDeclSpec{DescNs: ogenapi.OptAnyUniqsym{Value: renamedNS, Set: true}})
		renamed, err := client.EditProcDescription(t.Context(), renameRequest, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: unchanged.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr.DescID, renamed.DescPtr.DescID)
		require.Equal(t, ogenapi.AnyRevnum(2), renamed.DescPtr.DescRn)

		// Imports are part of the description aggregate and are edited through the API.
		importerNS := ogenapi.AnyUniqsym("org.test.proc_importer_" + xid.New().String())
		importRequest := &ogenapi.ProcEditDescriptionRequest{}
		importRequest.Decl.SetTo(ogenapi.AnyDescDeclSpec{
			ImpVars: []ogenapi.AnyImpVarSpec{{DescNs: renamedNS, AliasName: "shared"}},
		})
		imported, err := client.EditProcDescription(t.Context(), importRequest, ogenapi.EditProcDescriptionParams{
			Ns: importerNS, Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), imported.DescPtr.DescRn)

		unchangedImport, err := client.EditProcDescription(t.Context(), importRequest, ogenapi.EditProcDescriptionParams{
			Ns: importerNS, Rn: imported.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, imported.DescPtr, unchangedImport.DescPtr)
	})
}

func poolPatchRequest() *ogenapi.PoolEditDescriptionRequest {
	var typeDecl ogenapi.OptPoolTypeSigSpec
	typeDecl.SetTo(ogenapi.PoolTypeSigSpec{TypeName: "T"})
	var termDecl ogenapi.OptPoolTermDecSpec
	termDecl.SetTo(ogenapi.PoolTermDecSpec{
		TermName: "run",
		LiabVar:  ogenapi.AnyTermVarSpec{CommPh: "x", TypeQn: "T"},
	})
	var typeExpr ogenapi.PoolTypeExprSpecSum
	typeExpr.SetPoolTypeOneSpec(ogenapi.PoolTypeOneSpec{})
	var termExpr ogenapi.PoolTermDefinitionSpecSum
	termExpr.SetPoolTermDefReleaseSpec(ogenapi.PoolTermDefReleaseSpec{CommPh: "y"})
	var definition ogenapi.OptPoolDescDefSpec
	definition.SetTo(ogenapi.PoolDescDefSpec{
		Types: []ogenapi.PoolTypeTypeSpec{{Decl: typeDecl, Def: &ogenapi.PoolTypeDefSpec{TypeName: "T", Expr: &ogenapi.PoolTypeExprSpec{OneOf: typeExpr}}}},
		Terms: []ogenapi.PoolTermTermSpec{
			{TermName: "run", Decl: termDecl},
			{TermName: "definitionOnly", Def: &ogenapi.PoolTermDefinitionSpec{OneOf: termExpr}},
		},
	})
	return &ogenapi.PoolEditDescriptionRequest{Def: definition}
}

func procPatchRequest() *ogenapi.ProcEditDescriptionRequest {
	var typeDecl ogenapi.OptProcTypeSigSpec
	typeDecl.SetTo(ogenapi.ProcTypeSigSpec{TypeName: "T"})
	var termDecl ogenapi.OptProcTermDecSpec
	termDecl.SetTo(ogenapi.ProcTermDecSpec{
		TermName: "run",
		LiabVar:  ogenapi.AnyTermVarSpec{CommPh: "x", TypeQn: "T"},
	})
	var typeExpr ogenapi.ProcTypeExprSpecSum
	typeExpr.SetProcTypeOneSpec(ogenapi.ProcTypeOneSpec{})
	var termExpr ogenapi.ProcTermDefinitionSpecSum
	termExpr.SetProcTermDefCloseSpec(ogenapi.ProcTermDefCloseSpec{ContPh: "y"})
	var definition ogenapi.OptProcDescDefSpec
	definition.SetTo(ogenapi.ProcDescDefSpec{
		Types: []ogenapi.ProcTypeTypeSpec{{Decl: typeDecl, Def: &ogenapi.ProcTypeDefSpec{TypeName: "T", TypeExpr: &ogenapi.ProcTypeExprSpec{OneOf: typeExpr}}}},
		Terms: []ogenapi.ProcTermTermSpec{
			{TermName: "run", Decl: termDecl},
			{TermName: "definitionOnly", Def: &ogenapi.ProcTermDefinitionSpec{OneOf: termExpr}},
		},
	})
	return &ogenapi.ProcEditDescriptionRequest{Def: definition}
}
