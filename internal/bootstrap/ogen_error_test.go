package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/diagnostic"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	poolexeceval "orglang/go-engine/internal/pool/execeval/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

func TestOgenErrorHandlerMapsDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "concurrent modification", err: errors.Join(errors.New("wrapped"), descroot.ErrConcurrentModification), want: http.StatusConflict},
		{name: "duplicate pool type", err: pooldesctype.ErrAlreadyExists, want: http.StatusConflict},
		{name: "duplicate pool term", err: pooldescterm.ErrAlreadyExists, want: http.StatusConflict},
		{name: "duplicate process type", err: procdesctype.ErrAlreadyExists, want: http.StatusConflict},
		{name: "duplicate process term", err: procdescterm.ErrAlreadyExists, want: http.StatusConflict},
		{name: "description", err: descroot.ErrDoesNotExist, want: http.StatusNotFound},
		{name: "pool term", err: pooldescterm.ErrTermMissing, want: http.StatusNotFound},
		{name: "pool term definition", err: pooldescterm.ErrDefMissing, want: http.StatusNotFound},
		{name: "pool term declaration", err: pooldescterm.ErrDecMissing, want: http.StatusNotFound},
		{name: "pool type", err: pooldesctype.ErrTypeMissing, want: http.StatusNotFound},
		{name: "pool type definition", err: pooldesctype.ErrDefMissing, want: http.StatusNotFound},
		{name: "pool type declaration", err: pooldesctype.ErrDecMissing, want: http.StatusNotFound},
		{name: "process term", err: procdescterm.ErrTermMissing, want: http.StatusNotFound},
		{name: "process term definition", err: procdescterm.ErrDefMissing, want: http.StatusNotFound},
		{name: "process term declaration", err: procdescterm.ErrDecMissing, want: http.StatusNotFound},
		{name: "process type", err: procdesctype.ErrTypeMissing, want: http.StatusNotFound},
		{name: "process type definition", err: procdesctype.ErrDefMissing, want: http.StatusNotFound},
		{name: "process type declaration", err: procdesctype.ErrDecMissing, want: http.StatusNotFound},
		{name: "missing import", err: descimp.ErrDoesNotExist, want: http.StatusBadRequest},
		{name: "self import", err: descimp.ErrSelfReference, want: http.StatusBadRequest},
		{name: "namespace mismatch", err: descimp.ErrImporteeNamespaceMismatch, want: http.StatusBadRequest},
		{name: "missing pool execution", err: poolexeceval.ErrExecutionMissing, want: http.StatusNotFound},
		{name: "missing process execution", err: procexeceval.ErrExecutionMissing, want: http.StatusNotFound},
		{name: "pool execution revision conflict", err: poolexeceval.ErrConcurrentModification, want: http.StatusConflict},
		{name: "process execution revision conflict", err: procexeceval.ErrConcurrentModification, want: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", nil)
			ogenErrorHandler(context.Background(), response, request, tt.err)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d", response.Code, tt.want)
			}
			if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("content type = %q, want application/problem+json", got)
			}
			var problem diagnostic.Problem
			if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
				t.Fatalf("decode problem response: %v", err)
			}
			if problem.Status != tt.want || problem.Detail != tt.err.Error() {
				t.Fatalf("problem = %#v, want status %d and detail %q", problem, tt.want, tt.err.Error())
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
