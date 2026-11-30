package adapter

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type generatedDeclarationAPIStub struct{}

func (generatedDeclarationAPIStub) Create(context.Context, descroot.RootRef, termdec.DecSpec) (identity.ADT, descroot.RootRef, error) {
	return identity.New(), descroot.RootRef{}, nil
}
func (generatedDeclarationAPIStub) RetrieveSnap(context.Context, identity.ADT) (termdec.DecSnap, error) {
	return termdec.DecSnap{}, nil
}
func (generatedDeclarationAPIStub) RetreiveRefs(context.Context) ([]identity.ADT, error) {
	return nil, nil
}

func TestRegisterGeneratedRoutesRegistersDescriptionScopedDeclarationRoute(t *testing.T) {
	e := echo.New()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	controller := NewControllerEcho(generatedDeclarationAPIStub{}, logger)
	if err := RegisterGeneratedRoutes(e, controller); err != nil {
		t.Fatalf("RegisterGeneratedRoutes() error = %v", err)
	}

	for _, route := range []struct {
		method string
		path   string
		want   int
	}{
		{method: http.MethodPost, path: "/api/v1/procs/descriptions/not-an-id/term-declarations?rn=1", want: http.StatusBadRequest},
		{method: http.MethodPost, path: "/api/v1/processes/declarations", want: http.StatusNotFound},
		{method: http.MethodPost, path: "/api/v1/programs", want: http.StatusNotFound},
	} {
		req := httptest.NewRequestWithContext(context.Background(), route.method, route.path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != route.want {
			t.Errorf("%s %s status = %d, want %d", route.method, route.path, rec.Code, route.want)
		}
	}
}
