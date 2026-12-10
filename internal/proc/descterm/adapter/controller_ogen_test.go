package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func TestControllerOgenRejectsNilRequests(t *testing.T) {
	h := newControllerOgen(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := h.CreateProcessTermDeclaration(context.Background(), nil, ogenapi.CreateProcessTermDeclarationParams{}); err == nil {
		t.Fatal("CreateProcessTermDeclaration(nil) error = nil, want error")
	}
	if _, err := h.CreateProcessTermDefinition(context.Background(), nil, ogenapi.CreateProcessTermDefinitionParams{}); err == nil {
		t.Fatal("CreateProcessTermDefinition(nil) error = nil, want error")
	}
	if _, err := h.ExtendProcessDefinition(context.Background(), nil, ogenapi.ExtendProcessDefinitionParams{}); err == nil {
		t.Fatal("ExtendProcessDefinition(nil) error = nil, want error")
	}
}
