package spike

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ogen "orglang/go-engine/internal/pool/descterm/adapter/ogen_spike/gen"
)

type fakePoolDescriptionHandler struct {
	called  bool
	request *ogen.PoolCreateTermDeclarationRequest
	params  ogen.CreatePoolTermDeclarationParams
}

func (f *fakePoolDescriptionHandler) CreatePoolTermDeclaration(_ context.Context, req *ogen.PoolCreateTermDeclarationRequest, params ogen.CreatePoolTermDeclarationParams) (*ogen.PoolCreateTermDeclarationResponse, error) {
	f.called = true
	f.request = req
	f.params = params
	return &ogen.PoolCreateTermDeclarationResponse{
		TermID: "0123456789abcdefghij",
		DescRef: ogen.AnyDescRootRef{
			DescID: "0123456789abcdefghij",
			DescRn: 2,
		},
	}, nil
}

func (*fakePoolDescriptionHandler) CreatePoolTermDefinition(context.Context, *ogen.PoolCreateTermDefinitionRequest, ogen.CreatePoolTermDefinitionParams) (*ogen.PoolCreateTermDefinitionResponse, error) {
	return nil, nil
}

func (*fakePoolDescriptionHandler) GetPoolDefinition(context.Context, ogen.GetPoolDefinitionParams) (*ogen.PoolTermDefinitionSpec, error) {
	return nil, nil
}

func TestServerDelegatesPoolDescriptionOperation(t *testing.T) {
	pool := &fakePoolDescriptionHandler{}
	server, err := NewServer(ogen.UnimplementedHandler{}, pool)
	if err != nil {
		t.Fatalf("create Ogen server: %v", err)
	}

	body := `{"term_name":"example","liab_var":{"comm_ph":"liability","type_qn":"money"},"asset_vars":[]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pools/descriptions/0123456789abcdefghij/term-declarations?rn=1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("unexpected status: got %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if !pool.called {
		t.Fatal("Pool Description adapter was not called")
	}
	if pool.params.DescId != ogen.AnyIdentity("0123456789abcdefghij") {
		t.Fatalf("unexpected descId: %q", pool.params.DescId)
	}
	if pool.params.Rn != ogen.AnySeqnum(1) {
		t.Fatalf("unexpected revision: %d", pool.params.Rn)
	}
	if pool.request == nil || pool.request.TermName != ogen.AnySymbol("example") {
		t.Fatalf("unexpected decoded request: %#v", pool.request)
	}
	if !strings.Contains(rec.Body.String(), `"term_id":"0123456789abcdefghij"`) {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestServerFallsBackForOtherAdapters(t *testing.T) {
	server, err := NewServer(ogen.UnimplementedHandler{}, &fakePoolDescriptionHandler{})
	if err != nil {
		t.Fatalf("create Ogen server: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pools/descriptions", strings.NewReader(`{"desc_ns":"example"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("unexpected fallback status: got %d, want %d; body: %s", rec.Code, http.StatusNotImplemented, rec.Body.String())
	}
}
