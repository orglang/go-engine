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

	if _, err := h.CreateProcDescription(context.Background(), nil); err == nil {
		t.Fatal("CreateProcDescription(nil) error = nil, want error")
	}
	if _, err := h.CreateProcessTypeDeclaration(context.Background(), nil, ogenapi.CreateProcessTypeDeclarationParams{}); err == nil {
		t.Fatal("CreateProcessTypeDeclaration(nil) error = nil, want error")
	}
	if _, err := h.CreateProcessTypeDefinition(context.Background(), nil, ogenapi.CreateProcessTypeDefinitionParams{}); err == nil {
		t.Fatal("CreateProcessTypeDefinition(nil) error = nil, want error")
	}
	if _, err := h.ModifyProcessTypeDefinition(context.Background(), nil, ogenapi.ModifyProcessTypeDefinitionParams{}); err == nil {
		t.Fatal("ModifyProcessTypeDefinition(nil) error = nil, want error")
	}
}

func TestControllerOgenRejectsNonPositiveTypeRevisions(t *testing.T) {
	h := newControllerOgen(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := h.CreateProcessTypeDeclaration(context.Background(), &ogenapi.ProcCreateTypeDeclarationRequest{}, ogenapi.CreateProcessTypeDeclarationParams{}); err == nil {
		t.Fatal("CreateProcessTypeDeclaration(revision=0) error = nil, want error")
	}
	if _, err := h.CreateProcessTypeDefinition(context.Background(), &ogenapi.ProcCreateTypeDefinitionRequest{}, ogenapi.CreateProcessTypeDefinitionParams{}); err == nil {
		t.Fatal("CreateProcessTypeDefinition(revision=0) error = nil, want error")
	}
	if _, err := h.ModifyProcessTypeDefinition(context.Background(), &ogenapi.ProcTypeModifyTypeDefinitionRequest{}, ogenapi.ModifyProcessTypeDefinitionParams{}); err == nil {
		t.Fatal("ModifyProcessTypeDefinition(revision=0) error = nil, want error")
	}
}
