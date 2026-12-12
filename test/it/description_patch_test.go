package it

import (
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func TestPatchDescriptionAggregates(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	client, err := ogenapi.NewClient(h.BaseURL, ogenapi.WithClient(h.Client))
	require.NoError(t, err)

	t.Run("pool", func(t *testing.T) {
		ns := ogenapi.AnyUniqsym("org.test.pool_patch_" + xid.New().String())
		created, err := client.EditPoolDescription(t.Context(), &ogenapi.PoolEditDescriptionRequest{}, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), created.DescPtr.DescRn)

		unchanged, err := client.EditPoolDescription(t.Context(), &ogenapi.PoolEditDescriptionRequest{}, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: created.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr, unchanged.DescPtr)

		renamedNS := ogenapi.AnyUniqsym("org.test.pool_patch_renamed_" + xid.New().String())
		request := &ogenapi.PoolEditDescriptionRequest{}
		request.Decl.SetTo(ogenapi.AnyDescDeclSpec{DescNs: renamedNS})
		renamed, err := client.EditPoolDescription(t.Context(), request, ogenapi.EditPoolDescriptionParams{
			Ns: ns,
			Rn: unchanged.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr.DescId, renamed.DescPtr.DescId)
		require.Equal(t, ogenapi.AnyRevnum(2), renamed.DescPtr.DescRn)
	})

	t.Run("process", func(t *testing.T) {
		ns := ogenapi.AnyUniqsym("org.test.proc_patch_" + xid.New().String())
		created, err := client.EditProcDescription(t.Context(), &ogenapi.ProcEditDescriptionRequest{}, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: ogenapi.AnyRevnum(0),
		})
		require.NoError(t, err)
		require.Equal(t, ogenapi.AnyRevnum(1), created.DescPtr.DescRn)

		unchanged, err := client.EditProcDescription(t.Context(), &ogenapi.ProcEditDescriptionRequest{}, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: created.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr, unchanged.DescPtr)

		renamedNS := ogenapi.AnyUniqsym("org.test.proc_patch_renamed_" + xid.New().String())
		request := &ogenapi.ProcEditDescriptionRequest{}
		request.Decl.SetTo(ogenapi.AnyDescDeclSpec{DescNs: renamedNS})
		renamed, err := client.EditProcDescription(t.Context(), request, ogenapi.EditProcDescriptionParams{
			Ns: ns,
			Rn: unchanged.DescPtr.DescRn,
		})
		require.NoError(t, err)
		require.Equal(t, created.DescPtr.DescId, renamed.DescPtr.DescId)
		require.Equal(t, ogenapi.AnyRevnum(2), renamed.DescPtr.DescRn)
	})
}
