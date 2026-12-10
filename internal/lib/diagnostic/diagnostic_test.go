package diagnostic

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestRequestRecorderCapturesNestedSpansAndErrors(t *testing.T) {
	ctx, recorder := StartRequest(context.Background(), "GET /resource")
	childCtx, end := StartSpan(ctx, "load resource")
	RecordError(childCtx, errors.New("resource missing"))
	end()

	spans := recorder.Snapshot()
	if len(spans) != 2 {
		t.Fatalf("span count = %d, want root and child", len(spans))
	}
	if spans[0].Name != "GET /resource" || spans[1].Name != "load resource" {
		t.Fatalf("span hierarchy = %#v", spans)
	}
	if spans[0].Error != "resource missing" || spans[1].Error != "resource missing" {
		t.Fatalf("error details missing from spans: %#v", spans)
	}
	recorder.End(context.Background())
}

func TestRequestRecorderIsIsolatedAcrossConcurrentRequests(t *testing.T) {
	const requests = 16
	var wait sync.WaitGroup
	for i := 0; i < requests; i++ {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			ctx, recorder := StartRequest(context.Background(), "request")
			child, end := StartSpan(ctx, "operation")
			RecordError(child, errors.New(string(rune('a'+i))))
			end()
			spans := recorder.Snapshot()
			if len(spans) != 2 || spans[0].Error != spans[1].Error {
				t.Errorf("request %d received another request's diagnostics: %#v", i, spans)
			}
			recorder.End(context.Background())
		}(i)
	}
	wait.Wait()
}

func TestMiddlewareWritesRFC9457ProblemWithDiagnostics(t *testing.T) {
	handler := Middleware(true, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RecordError(r.Context(), errors.New("failed operation"))
		WriteProblem(w, r, http.StatusInternalServerError, "")
	}))
	request := httptest.NewRequest(http.MethodGet, "/resource", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type = %q", got)
	}
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", response.Code)
	}
	if !contains(response.Body.String(), `"diagnostics"`) {
		t.Fatalf("response has no diagnostic extension: %s", response.Body.String())
	}
}

func contains(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part { return true }
	}
	return false
}
