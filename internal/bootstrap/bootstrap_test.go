package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	"orglang/go-engine/internal/app"
	"orglang/go-engine/internal/app/web"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/pool"
	"orglang/go-engine/internal/proc"
	progadapter "orglang/go-engine/internal/prog/adapter"
)

type testTransactor struct{}

func (testTransactor) ExplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}

func (testTransactor) ImplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}

func TestNewWithPackagesComposesHTTPRoutes(t *testing.T) {
	infrastructure := do.Package(func(i do.Injector) {
		do.ProvideValue[tx.Transactor](i, testTransactor{})
		do.ProvideValue[*echo.Echo](i, echo.New())
	})

	application, err := NewWithPackages(
		lf.Package,
		infrastructure,
		pool.Package,
		proc.Package,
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

	server, err := do.Invoke[*echo.Echo](application.Container())
	if err != nil {
		t.Fatalf("resolve Echo server: %v", err)
	}

	routes := make(map[string]struct{})
	apiRouteCount := 0
	for _, route := range server.Router().Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
		if strings.HasPrefix(route.Path, "/api/v1/") {
			apiRouteCount++
		}
	}

	if apiRouteCount != 1 {
		t.Fatalf("registered %d API routes, want one Ogen catch-all route", apiRouteCount)
	}

	required := []string{
		"GET /",
		"GET /ssr/decs/:id",
		"POST /ssr/types",
		"GET /ssr/types",
		"GET /ssr/types/:id",
		echo.RouteAny + " /api/v1/*",
	}
	for _, route := range required {
		if _, ok := routes[route]; !ok {
			t.Errorf("application route %q was not registered", route)
		}
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/processes/executions/00000000000000000000", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusNotImplemented {
		t.Fatalf("unimplemented Ogen operation status = %d, want %d", response.Code, http.StatusNotImplemented)
	}

	if _, err := do.Invoke[app.Lifecycle](application.Container()); err != nil {
		t.Fatalf("resolve application lifecycle: %v", err)
	}
}
