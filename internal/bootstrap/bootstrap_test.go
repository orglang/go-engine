package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/do/v2"

	agencyroot "orglang/go-engine/internal/adt/agcyroot"
	"orglang/go-engine/internal/app"
	"orglang/go-engine/internal/app/web"
	"orglang/go-engine/internal/lib/kv"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/pool"
	"orglang/go-engine/internal/proc"
	progadapter "orglang/go-engine/internal/prog/adapter"
)

type testConfigLoader struct{}

func (testConfigLoader) Load(string, any) error { return nil }

type testTransactor struct{}

func (testTransactor) ExplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}
func (testTransactor) ImplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}

func TestNewWithPackagesComposesHTTPRoutes(t *testing.T) {
	mux := http.NewServeMux()
	infrastructure := do.Package(func(i do.Injector) {
		do.ProvideValue[tx.Transactor](i, testTransactor{})
		do.ProvideValue[kv.Loader](i, testConfigLoader{})
		do.ProvideValue[*http.ServeMux](i, mux)
	})

	application, err := NewWithPackages(
		lf.Package,
		infrastructure,
		pool.Package,
		proc.Package,
		agencyroot.Package,
		progadapter.Package,
		web.Package,
	)
	if err != nil {
		t.Fatalf("compose application: %v", err)
	}
	t.Cleanup(func() {
		if err := application.Stop(context.Background()); err != nil {
			t.Errorf("stop application: %v", err)
		}
	})

	for _, route := range []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/", "GET /{$}"},
		{http.MethodGet, "/ssr/decs/00000000000000000000", "GET /ssr/decs/{id}"},
		{http.MethodPost, "/ssr/types", "POST /ssr/types"},
		{http.MethodGet, "/ssr/types", "GET /ssr/types"},
		{http.MethodGet, "/ssr/types/00000000000000000000", "GET /ssr/types/{id}"},
		{http.MethodGet, "/api/v1/processes/executions/00000000000000000000", "/api/v1/"},
	} {
		request := httptest.NewRequestWithContext(context.Background(), route.method, route.path, nil)
		_, pattern := mux.Handler(request)
		if pattern != route.want {
			t.Errorf("%s %s matched %q, want %q", route.method, route.path, pattern, route.want)
		}
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/processes/executions/00000000000000000000", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("implemented Ogen operation status = %d, want %d", response.Code, http.StatusOK)
	}

	if _, err := do.Invoke[app.Lifecycle](application.Container()); err != nil {
		t.Fatalf("resolve application lifecycle: %v", err)
	}
}
