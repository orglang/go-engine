package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/diagnostic"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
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
			if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("content type = %q, want application/problem+json", got)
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
	if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type = %q, want application/problem+json", got)
	}
	var problem diagnostic.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	if problem.Status != http.StatusInternalServerError || problem.Title != "Internal Server Error" {
		t.Fatalf("problem fields = %#v", problem)
	}
	if problem.Detail != "unexpected" {
		t.Fatalf("problem detail = %q, want %q", problem.Detail, "unexpected")
	}
	if strings.Contains(response.Body.String(), `"diagnostics"`) {
		t.Fatalf("diagnostics leaked when diagnostic mode is disabled: %s", response.Body.String())
	}
}
