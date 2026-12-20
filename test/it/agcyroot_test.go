package it

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/harness"
)

func TestIntegrationAgencyAggregateHTTP(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	client, err := ogen.NewClient(h.BaseURL, ogen.WithClient(h.Client))
	require.NoError(t, err)

	name := fmt.Sprintf("agency_%s", xid.New().String())

	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	created, err := client.EditAgency(t.Context(), &ogen.EditAgcyReq{
		AgcySn: ogen.AnySymbol(name),
	}, ogen.EditAgencyParams{AgcySn: ogen.AnySymbol(name)})
	require.NoError(t, err)

	createdResp, err := harness.DecodeJSON[editAgencyResponse](created)
	require.NoError(t, err)
	require.NotEmpty(t, createdResp.AgcyPtr.AgcyID)
	require.Equal(t, int64(1), createdResp.AgcyPtr.AgcyRN)

	// A case-insensitive lookup preserves the original display spelling.
	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	retrieved, err := client.RetrieveAgency(t.Context(), ogen.RetrieveAgencyParams{
		AgcySn: ogen.AnySymbol(strings.ToUpper(name)),
		Rn: ogen.OptAnyRevnum{Set: true, Value: ogen.AnyRevnum(1)},
	})
	require.NoError(t, err)

	retrievedResp, err := harness.DecodeJSON[retrieveAgencyResponse](retrieved)
	require.NoError(t, err)
	require.Equal(t, createdResp.AgcyPtr.AgcyID, retrievedResp.AgcyRec.AgcyPtr.AgcyID)
	require.Equal(t, name, retrievedResp.AgcyRec.AgcySN)
	require.Equal(t, int64(1), retrievedResp.AgcyRec.AgcyPtr.AgcyRN)

	renamedName := strings.ToUpper(name)
	//nolint:bodyclose // DecodeJSON below owns and closes this response body.
	renamed, err := client.EditAgency(t.Context(), &ogen.EditAgcyReq{
		AgcySn: ogen.AnySymbol(renamedName),
	}, ogen.EditAgencyParams{
		AgcySn: ogen.AnySymbol(name),
		Rn: ogen.OptAnyRevnum{Set: true, Value: ogen.AnyRevnum(1)},
	})
	require.NoError(t, err)

	renamedResp, err := harness.DecodeJSON[editAgencyResponse](renamed)
	require.NoError(t, err)
	require.Equal(t, createdResp.AgcyPtr.AgcyID, renamedResp.AgcyPtr.AgcyID)
	require.Equal(t, int64(2), renamedResp.AgcyPtr.AgcyRN)

	_, err = client.RetrieveAgency(t.Context(), ogen.RetrieveAgencyParams{
		AgcySn: ogen.AnySymbol(renamedName),
		Rn: ogen.OptAnyRevnum{Set: true, Value: ogen.AnyRevnum(1)},
	})
	require.Error(t, err, "stale Agency revision must be rejected")

	_, err = client.EditAgency(t.Context(), &ogen.EditAgcyReq{
		AgcySn: ogen.AnySymbol(strings.ToLower(name)),
	}, ogen.EditAgencyParams{AgcySn: ogen.AnySymbol(strings.ToLower(name))})
	require.Error(t, err, "case-insensitive duplicate Agency name must be rejected")
}

type editAgencyResponse struct {
	AgcyPtr agencyPointer `json:"agcy_ptr"`
}

type retrieveAgencyResponse struct {
	AgcyRec agencyRecord `json:"agcy_rec"`
}

type agencyRecord struct {
	AgcyPtr agencyPointer `json:"agcy_ptr"`
	AgcySN  string        `json:"agcy_sn"`
}

type agencyPointer struct {
	AgcyID string `json:"agcy_id"`
	AgcyRN int64  `json:"agcy_rn"`
}
