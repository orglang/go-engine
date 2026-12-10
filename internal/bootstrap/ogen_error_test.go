package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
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
		})
	}
}

func TestOgenErrorHandlerMapsMissingResources(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "description", err: descroot.DoesNotExist(identity.New())},
		{name: "pool term", err: pooldescterm.ErrTermMissing},
		{name: "pool term definition", err: pooldescterm.ErrDefMissing},
		{name: "pool term declaration", err: pooldescterm.ErrDecMissing},
		{name: "pool type", err: pooldesctype.ErrTypeMissing},
		{name: "pool type definition", err: pooldesctype.ErrDefMissing},
		{name: "pool type declaration", err: pooldesctype.ErrDecMissing},
		{name: "process term", err: procdescterm.ErrTermMissing},
		{name: "process term definition", err: procdescterm.ErrDefMissing},
		{name: "process term declaration", err: procdescterm.ErrDecMissing},
		{name: "process type", err: procdesctype.ErrTypeMissing},
		{name: "process type definition", err: procdesctype.ErrDefMissing},
		{name: "process type declaration", err: procdesctype.ErrDecMissing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
			ogenErrorHandler(context.Background(), response, request, tt.err)
			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
			}
		})
	}
}

func TestOgenErrorHandlerMapsInvalidImports(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "missing import", err: descimp.ErrDoesNotExist},
		{name: "self import", err: descimp.ErrSelfReference},
		{name: "namespace mismatch", err: descimp.ErrImporteeNamespaceMismatch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", nil)
			ogenErrorHandler(context.Background(), response, request, tt.err)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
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
