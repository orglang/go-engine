package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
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

	routes := server.Router().Routes()
	if len(routes) != 2 {
		t.Fatalf("registered %d routes, want web home and one Ogen API route: %#v", len(routes), routes)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/processes/executions/proc1", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusNotImplemented {
		t.Fatalf("unimplemented Ogen operation status = %d, want %d", response.Code, http.StatusNotImplemented)
	}

	if _, err := do.Invoke[app.Lifecycle](application.Container()); err != nil {
		t.Fatalf("resolve application lifecycle: %v", err)
	}
}
