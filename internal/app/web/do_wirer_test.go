package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/te"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc"
)

type testTransactor struct{}

func (testTransactor) ExplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}
func (testTransactor) ImplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}

func TestPackageProvidesHTTPAdapters(t *testing.T) {
	injector := do.New(
		lf.Package,
		do.Package(func(i do.Injector) { do.ProvideValue[tx.Transactor](i, testTransactor{}) }),
		proc.Package,
		Package,
	)
	if _, err := do.Invoke[te.Renderer](injector); err != nil {
		t.Fatalf("resolve web renderer: %v", err)
	}
	if _, err := do.Invoke[Controller](injector); err != nil {
		t.Fatalf("resolve web controller: %v", err)
	}
}

type testController struct{}

func (testController) Home(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func TestRegisterRoutes(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, testController{})
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	_, pattern := mux.Handler(request)
	if pattern != "GET /{$}" {
		t.Fatalf("matched route %q, want GET /{$}", pattern)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}
