package diagnostic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	maxSpans           = 63
	maxEventsPerSpan   = 32
	maxSerializedBytes = 64 << 10
)

type Event struct {
	Name       string            `json:"name"`
	Time       time.Time         `json:"time"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type Span struct {
	Name        string            `json:"name"`
	StartedAt   time.Time         `json:"startedAt"`
	Duration    time.Duration     `json:"duration"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	Events      []Event           `json:"events,omitempty"`
	Error       string            `json:"error,omitempty"`
	ParentIndex *int              `json:"parentIndex,omitempty"`
}

type Level string

const (
	LevelOff   Level = "off"
	LevelInfo  Level = "info"
	LevelDebug Level = "debug"
)

func (level Level) Valid() bool {
	switch level {
	case LevelOff, LevelInfo, LevelDebug:
		return true
	default:
		return false
	}
}

type recorderKey struct{}

type Recorder struct {
	mu       sync.Mutex
	spans    []recordedSpan
	root     Span
	provider *sdktrace.TracerProvider
	rootSpan oteltrace.Span
	rootID   string
	level    Level
	ended    bool
}

type recordedSpan struct {
	span     Span
	spanID   string
	parentID string
}

type spanExporter struct {
	recorder *Recorder
}

func (e spanExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.recorder.mu.Lock()
	defer e.recorder.mu.Unlock()

	for _, source := range spans {
		if source.SpanContext().SpanID().String() == e.recorder.rootID {
			continue
		}
		if len(e.recorder.spans) >= maxSpans {
			break
		}

		item := Span{
			Name:       source.Name(),
			StartedAt:  source.StartTime(),
			Duration:   source.EndTime().Sub(source.StartTime()),
			Attributes: make(map[string]string),
		}
		for _, attr := range source.Attributes() {
			item.Attributes[string(attr.Key)] = truncate(attr.Value.String(), 1024)
		}
		for _, event := range source.Events() {
			if len(item.Events) >= maxEventsPerSpan {
				break
			}
			attributes := make(map[string]string)
			for _, attr := range event.Attributes {
				attributes[string(attr.Key)] = truncate(attr.Value.String(), 1024)
			}
			item.Events = append(item.Events, Event{
				Name:       event.Name,
				Time:       event.Time,
				Attributes: attributes,
			})
		}
		if source.Status().Code == codes.Error {
			item.Error = truncate(source.Status().Description, 4096)
		}
		e.recorder.spans = append(e.recorder.spans, recordedSpan{
			span:     item,
			spanID:   source.SpanContext().SpanID().String(),
			parentID: source.Parent().SpanID().String(),
		})
	}
	return nil
}

func (spanExporter) Shutdown(context.Context) error {
	return nil
}

func StartRequest(ctx context.Context, name string) (context.Context, *Recorder) {
	return StartRequestWithLevel(ctx, name, LevelDebug)
}

func StartRequestWithLevel(ctx context.Context, name string, level Level) (context.Context, *Recorder) {
	recorder := &Recorder{
		level: level,
		root: Span{
			Name:      truncate(name, 1024),
			StartedAt: time.Now(),
		},
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spanExporter{recorder: recorder}))
	recorder.provider = provider
	ctx, recorder.rootSpan = provider.Tracer("orglang/go-engine").Start(ctx, name)
	recorder.rootID = recorder.rootSpan.SpanContext().SpanID().String()
	return context.WithValue(ctx, recorderKey{}, recorder), recorder
}

func StartSpan(ctx context.Context, name string) (context.Context, func(error)) {
	recorder := RecorderFromContext(ctx)
	if recorder == nil || recorder.level != LevelDebug {
		return ctx, func(error) {}
	}

	ctx, span := recorder.provider.Tracer("orglang/go-engine").Start(ctx, name)
	return ctx, func(err error) {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}
}

func RecorderFromContext(ctx context.Context) *Recorder {
	recorder, ok := ctx.Value(recorderKey{}).(*Recorder)
	if !ok {
		return nil
	}
	return recorder
}

func (r *Recorder) End(ctx context.Context) {
	if r == nil {
		return
	}

	r.mu.Lock()
	if r.ended {
		r.mu.Unlock()
		return
	}
	r.ended = true
	r.root.Duration = time.Since(r.root.StartedAt)
	r.mu.Unlock()

	r.rootSpan.End()
	_ = r.provider.Shutdown(ctx)
}

func (r *Recorder) Snapshot() []Span {
	if r == nil {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	result := make([]Span, 0, len(r.spans)+1)
	root := r.root
	root.Attributes = map[string]string{"kind": "http.request"}
	result = append(result, root)

	indices := map[string]int{r.rootID: 0}
	for _, recorded := range r.spans {
		indices[recorded.spanID] = len(result)
		result = append(result, recorded.span)
	}
	for i, recorded := range r.spans {
		if parent, ok := indices[recorded.parentID]; ok {
			parentIndex := parent
			result[i+1].ParentIndex = &parentIndex
		}
	}

	for len(result) > 1 {
		data, err := json.Marshal(result)
		if err == nil && len(data) <= maxSerializedBytes {
			break
		}
		result = result[:len(result)-1]
	}
	for i := range result {
		if result[i].ParentIndex != nil && *result[i].ParentIndex >= len(result) {
			result[i].ParentIndex = nil
		}
	}
	return result
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	for limit > 0 && value[limit]&0xc0 == 0x80 {
		limit--
	}
	return value[:limit]
}

func RecordError(ctx context.Context, err error) {
	if err == nil {
		return
	}

	span := oteltrace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())

	if recorder := RecorderFromContext(ctx); recorder != nil {
		recorder.mu.Lock()
		if recorder.root.Error == "" {
			recorder.root.Error = truncate(err.Error(), 4096)
		}
		if recorder.level == LevelDebug && len(recorder.root.Events) < maxEventsPerSpan {
			recorder.root.Events = append(recorder.root.Events, Event{
				Name: "exception",
				Time: time.Now(),
				Attributes: map[string]string{
					"message": truncate(err.Error(), 1024),
				},
			})
		}
		recorder.mu.Unlock()
	}
}

type Problem struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Status      int    `json:"status"`
	Detail      string `json:"detail,omitempty"`
	Instance    string `json:"instance,omitempty"`
	Diagnostics []Span `json:"diagnostics,omitempty"`
}

func WriteProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	problem := Problem{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: r.URL.RequestURI(),
	}
	if recorder := RecorderFromContext(r.Context()); recorder != nil {
		problem.Diagnostics = recorder.Snapshot()
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problem)
}

func Middleware(next http.Handler) http.Handler {
	return MiddlewareWithLevel(LevelDebug, next)
}

func MiddlewareWithLevel(level Level, next http.Handler) http.Handler {
	if level == LevelOff {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, recorder := StartRequestWithLevel(r.Context(), fmt.Sprintf("%s %s", r.Method, r.URL.Path), level)
		defer recorder.End(ctx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func SetAttribute(ctx context.Context, key, value string) {
	if recorder := RecorderFromContext(ctx); recorder != nil && recorder.level == LevelDebug {
		oteltrace.SpanFromContext(ctx).SetAttributes(attribute.String(key, value))
	}
}
