package handler

import (
	"context"
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

type programHandlerStub struct {
	called bool
}

func (s *programHandlerStub) CreateDescription(context.Context, ogenapi.CreateDescriptionReq) error {
	s.called = true
	return nil
}

func TestHandlerDelegatesToProgramAdapter(t *testing.T) {
	program := &programHandlerStub{}
	h := New(program, nil, nil, nil, nil, nil, nil)

	if err := h.CreateDescription(context.Background(), ogenapi.CreateDescriptionReq{}); err != nil {
		t.Fatalf("CreateDescription() error = %v", err)
	}
	if !program.called {
		t.Fatal("CreateDescription() was not delegated to the Program adapter")
	}
}

func TestHandlerUsesFallbackForUnimplementedOperation(t *testing.T) {
	h := New(&programHandlerStub{}, nil, nil, nil, nil, nil, nil)

	if _, err := h.ListProcessExecutions(context.Background(), ogenapi.ListProcessExecutionsParams{}); err == nil {
		t.Fatal("ListProcessExecutions() unexpectedly succeeded without an adapter")
	}
}
