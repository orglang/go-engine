package adapter

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type requestContextKey struct{}

func TestCreateProcessTermDeclarationHandler(t *testing.T) {
	t.Run("creates a declaration under the supplied Program revision", func(t *testing.T) {
		progID := identity.New()
		decAPI := &generatedDecAPIStub{}
		e := echo.New()
		h := NewControllerEcho(decAPI, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err := RegisterGeneratedRoutes(e, h); err != nil {
			t.Fatal(err)
		}
		const body = `{
			"asset_vars": [{"comm_ph": "asset", "type_qn": "example.Asset"}],
			"liab_var": {"comm_ph": "liability", "type_qn": "example.Liability"},
			"term_name": "Process"
		}`
		requestCtx := context.WithValue(context.Background(), requestContextKey{}, "request-context")
		path := "/api/v1/procs/programs/" + identity.ConvertToString(progID) + "/term-declarations?rn=10"
		req := httptest.NewRequestWithContext(requestCtx, http.MethodPost, path, strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("unexpected status: got %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		if !decAPI.called {
			t.Fatal("declaration API was not called")
		}
		if got := decAPI.ctx.Value(requestContextKey{}); got != "request-context" {
			t.Fatalf("API did not receive request context: got %v", got)
		}
		if decAPI.expectedRoot.ProgID != progID || decAPI.expectedRoot.ProgRN != 10 {
			t.Fatalf("unexpected expected Program reference: %+v", decAPI.expectedRoot)
		}
		if got := symbol.ConvertToString(decAPI.spec.TermName); got != "example.Process" {
			t.Errorf("unexpected term qn: got %q", got)
		}
		if got := uniqsym.ConvertToString(decAPI.spec.LiabVar.TypeQN); got != "example.Liability" {
			t.Errorf("unexpected liability type qn: got %q", got)
		}
		if got := string(decAPI.spec.LiabVar.ChnlPH); got != "liability" {
			t.Errorf("unexpected liability channel: got %q", got)
		}
		if len(decAPI.spec.AssetVars) != 1 || uniqsym.ConvertToString(decAPI.spec.AssetVars[0].TypeQN) != "example.Asset" {
			t.Errorf("unexpected asset vars: %+v", decAPI.spec.AssetVars)
		}
		var response struct {
			TermID  string                  `json:"term_id"`
			ProgRef termDeclarationProgRef `json:"prog_ref"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if response.ProgRef.ProgID != identity.ConvertToString(progID) || response.ProgRef.ProgRN != 11 {
			t.Errorf("unexpected Program reference in response: %+v", response.ProgRef)
		}
		if response.TermID == "" {
			t.Fatal("response omitted Term ID")
		}
	})
	t.Run("rejects invalid DTO before creating", func(t *testing.T) {
		progID := identity.New()
		decAPI := &generatedDecAPIStub{}
		e := echo.New()
		h := NewControllerEcho(decAPI, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err := RegisterGeneratedRoutes(e, h); err != nil {
			t.Fatal(err)
		}
		const body = `{"asset_vars":[],"liab_var":{"comm_ph":"liability","type_qn":""},"term_name":"Process"}`
		path := "/api/v1/procs/programs/" + identity.ConvertToString(progID) + "/term-declarations?rn=10"
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, path, strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("unexpected status: got %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
		if decAPI.called {
			t.Fatal("declaration API was called for an invalid request")
		}
	})
}

type termDeclarationProgRef struct {
	ProgID string `json:"prog_id"`
	ProgRN int64  `json:"prog_rn"`
}

type generatedDecAPIStub struct {
	termdec.API
	called       bool
	spec         termdec.DecSpec
	expectedRoot progroot.RootRef
	ctx          context.Context
}

func (s *generatedDecAPIStub) Create(ctx context.Context, expectedRoot progroot.RootRef, spec termdec.DecSpec) (identity.ADT, progroot.RootRef, error) {
	s.called, s.spec, s.expectedRoot, s.ctx = true, spec, expectedRoot, ctx
	return identity.New(), progroot.RootRef{ProgID: expectedRoot.ProgID, ProgRN: 11}, nil
}
