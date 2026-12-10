package diagnostic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestRequestRecorderCapturesNestedSpansAndErrors(t *testing.T) {
	ctx, recorder := StartRequest(context.Background(), "GET /resource")
	childCtx, end := StartSpan(ctx, "load resource")
	grandchildCtx, endGrandchild := StartSpan(childCtx, "read row")
	cause := errors.New("resource missing")
	RecordError(grandchildCtx, cause)
	endGrandchild(nil)
	end(cause)

	spans := recorder.Snapshot()
	if len(spans) != 3 {
		t.Fatalf("span count = %d, want root, child and grandchild", len(spans))
	}
	if spans[0].Name != "GET /resource" {
		t.Fatalf("root span = %#v", spans[0])
	}
	var childIndex, grandchildIndex int
	for i := 1; i < len(spans); i++ {
		switch spans[i].Name {
		case "load resource":
			childIndex = i
		case "read row":
			grandchildIndex = i
		default:
			t.Fatalf("unexpected span name %q", spans[i].Name)
		}
	}
	if spans[0].Error != "resource missing" || spans[childIndex].Error != "resource missing" {
		t.Fatalf("error details missing from spans: %#v", spans)
	}
	if spans[childIndex].ParentIndex == nil || *spans[childIndex].ParentIndex != 0 {
		t.Fatalf("child parent = %#v, want root index 0", spans[childIndex].ParentIndex)
	}
	if spans[grandchildIndex].ParentIndex == nil || *spans[grandchildIndex].ParentIndex != childIndex {
		t.Fatalf("grandchild parent = %#v, want child index %d", spans[grandchildIndex].ParentIndex, childIndex)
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
			end(nil)
			spans := recorder.Snapshot()
			if len(spans) != 2 || spans[0].Error != spans[1].Error {
				t.Errorf("request %d received another request's diagnostics: %#v", i, spans)
			}
			recorder.End(context.Background())
		}(i)
	}
	wait.Wait()
}

func TestSnapshotRespectsSerializedSizeLimit(t *testing.T) {
	ctx, recorder := StartRequest(context.Background(), "GET /bounded")
	for i := 0; i < maxSpans+8; i++ {
		child, end := StartSpan(ctx, "large operation")
		SetAttribute(child, "payload", string(make([]byte, 4096)))
		end(nil)
	}
	data, err := json.Marshal(recorder.Snapshot())
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if len(data) > maxSerializedBytes {
		t.Fatalf("diagnostic size = %d, limit = %d", len(data), maxSerializedBytes)
	}
	recorder.End(context.Background())
}

func TestMiddlewareWritesRFC9457ProblemWithDiagnostics(t *testing.T) {
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RecordError(r.Context(), errors.New("failed operation"))
		WriteProblem(w, r, http.StatusInternalServerError, "")
	}))
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/resource", nil)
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
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
