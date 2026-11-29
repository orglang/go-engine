package it

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rs/xid"
)

func TestIntegrationCreateAndRetrieveProcessType(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	typeQN := fmt.Sprintf("integration.test.%s", xid.New().String())
	body := fmt.Sprintf("{\"type_qn\":%q,\"type_expr\":{\"kind\":\"one\"}}", typeQN)

	response, err := h.Client.Post(
		h.BaseURL+"/api/v1/processes/types",
		"application/json",
		strings.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create process type through HTTP: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create process type status = %d, want %d", response.StatusCode, http.StatusCreated)
	}

	var created map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode created process type reference: %v", err)
	}
	var typeID string
	if err := json.Unmarshal(created["type_id"], &typeID); err != nil {
		t.Fatalf("decode created process type id: %v", err)
	}
	if typeID == "" {
		t.Fatal("create process type response did not contain type_id")
	}

	retrieved, err := h.Client.Get(h.BaseURL + "/api/v1/processes/types/" + typeID)
	if err != nil {
		t.Fatalf("retrieve process type through HTTP: %v", err)
	}
	defer retrieved.Body.Close()
	if retrieved.StatusCode != http.StatusOK {
		t.Fatalf("retrieve process type status = %d, want %d", retrieved.StatusCode, http.StatusOK)
	}
}
