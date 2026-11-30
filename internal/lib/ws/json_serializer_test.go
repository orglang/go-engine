package ws

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func deserializeJSON(t *testing.T, body string, target any) error {
	t.Helper()

	server := echo.New()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(body))
	echoContext := server.NewContext(request, httptest.NewRecorder())
	return (jsonSerializer{}).Deserialize(echoContext, target)
}

func TestJSONSerializerDeserialize(t *testing.T) {
	type dto struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "ordinary DTO", body: `{"name":"value"}`},
		{name: "nested duplicate names", body: `{"outer":{"name":"first","name":"second"}}`, wantErr: true},
		{name: "malformed JSON", body: `{"name":`, wantErr: true},
		{name: "trailing JSON value", body: `{"name":"value"} {}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got dto
			err := deserializeJSON(t, tt.body, &got)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Deserialize() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && echo.StatusCode(err) != http.StatusBadRequest {
				t.Fatalf("Deserialize() status = %d, want %d", echo.StatusCode(err), http.StatusBadRequest)
			}
			if tt.name == "ordinary DTO" && got.Name != "value" {
				t.Fatalf("decoded name = %q, want %q", got.Name, "value")
			}
		})
	}
}

func TestJSONSerializerRejectsDuplicateNamesInsideRawMessage(t *testing.T) {
	type dto struct {
		Expr json.RawMessage `json:"expr"`
	}
	var got dto
	err := deserializeJSON(t, `{"expr":{"choice":{"name":"first","name":"second"}}}`, &got)
	if err == nil {
		t.Fatal("Deserialize() accepted duplicate names inside json.RawMessage")
	}
	if echo.StatusCode(err) != http.StatusBadRequest {
		t.Fatalf("Deserialize() status = %d, want %d", echo.StatusCode(err), http.StatusBadRequest)
	}
}

func TestJSONSerializerAcceptsUniqueChoiceLabels(t *testing.T) {
	var got struct {
		Choices map[string]string `json:"choices"`
	}
	if err := deserializeJSON(t, `{"choices":{"first":"one","second":"two"}}`, &got); err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}
	if len(got.Choices) != 2 || got.Choices["first"] != "one" || got.Choices["second"] != "two" {
		t.Fatalf("decoded choices = %#v", got.Choices)
	}
}

type duplicateJSONMarshaler struct{}

func (duplicateJSONMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`{"choice":"first","choice":"second"}`), nil
}

func TestJSONSerializerSerializeRejectsDuplicateNames(t *testing.T) {
	server := echo.New()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	echoContext := server.NewContext(request, recorder)

	err := (jsonSerializer{}).Serialize(echoContext, duplicateJSONMarshaler{}, "")
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("Serialize() error = %v, want duplicate-name error", err)
	}
}

func TestJSONSerializerSerialize(t *testing.T) {
	server := echo.New()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	echoContext := server.NewContext(request, recorder)
	payload := struct {
		Name string `json:"name"`
	}{Name: "<value>"}

	if err := (jsonSerializer{}).Serialize(echoContext, payload, ""); err != nil {
		t.Fatalf("Serialize() error = %v", err)
	}
	if got, want := recorder.Body.String(), "{\"name\":\"\\u003cvalue\\u003e\"}\n"; got != want {
		t.Fatalf("Serialize() body = %q, want %q", got, want)
	}
}
