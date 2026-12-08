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
}

func TestControllerOgenRejectsNonPositiveTermRevisions(t *testing.T) {
	h := newControllerOgen(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := h.CreateProcessTermDeclaration(context.Background(), &ogenapi.ProcCreateTermDeclarationRequest{}, ogenapi.CreateProcessTermDeclarationParams{}); err == nil {
		t.Fatal("CreateProcessTermDeclaration(revision=0) error = nil, want error")
	}
	if _, err := h.CreateProcessTermDefinition(context.Background(), &ogenapi.ProcCreateTermDefinitionRequest{}, ogenapi.CreateProcessTermDefinitionParams{}); err == nil {
		t.Fatal("CreateProcessTermDefinition(revision=0) error = nil, want error")
	}
}
