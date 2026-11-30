package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	webapi "orglang/go-engine/internal/app/web/api"
)

type generatedDeclarationControllerStub struct{}

func (generatedDeclarationControllerStub) CreatePoolTermDeclaration(c *echo.Context, _ string, _ webapi.CreatePoolTermDeclarationParams) error {
	return c.NoContent(http.StatusCreated)
}

func TestRegisterGeneratedRoutesRegistersDescriptionScopedDeclarationPOSTOnly(t *testing.T) {
	e := echo.New()
	if err := RegisterGeneratedRoutes(e, generatedDeclarationControllerStub{}); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, poolTermDeclarationRoute+"?rn=1", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, poolTermDeclarationRoute, nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET route was registered unexpectedly: got %d", rec.Code)
	}
}
