package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
)

func TestOgenErrorHandlerMapsConflicts(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "concurrent modification", err: errors.Join(errors.New("wrapped"), descroot.ErrConcurrentModification)},
		{name: "duplicate pool type", err: pooldesctype.ErrAlreadyExists},
		{name: "duplicate pool term", err: pooldescterm.ErrAlreadyExists},
		{name: "duplicate process type", err: procdesctype.ErrAlreadyExists},
		{name: "duplicate process term", err: procdescterm.ErrAlreadyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", nil)
			ogenErrorHandler(context.Background(), response, request, tt.err)
			if response.Code != http.StatusConflict {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
			}
		})
	}
}

func TestOgenErrorHandlerUsesDefaultForUnknownErrors(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	ogenErrorHandler(context.Background(), response, request, errors.New("unexpected"))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
