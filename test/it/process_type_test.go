package it

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"

	"orglang/go-engine/internal/lib/e2e/api"
)

func TestIntegrationCreateAndRetrieveProcessType(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	client, err := api.NewClientWithResponses(
		h.BaseURL,
		api.WithHTTPClient(h.Client),
	)
	if err != nil {
		t.Fatalf("create E2E API client: %v", err)
	}

	typeQN := fmt.Sprintf("integration.test.%s", xid.New().String())
	var typeExpr api.ProcTypeExprSpec
	if err := typeExpr.FromProcTypeOneSpec(api.ProcTypeOneSpec{}); err != nil {
		t.Fatalf("build process type expression: %v", err)
	}

	created, err := client.CreateProcessTypeDefinitionWithResponse(
		context.Background(),
		api.CreateProcessTypeDefinitionJSONRequestBody{
			TypeQn:   typeQN,
			TypeExpr: typeExpr,
		},
	)
	if err != nil {
		t.Fatalf("create process type through E2E API client: %v", err)
	}
	if created.StatusCode() != http.StatusCreated {
		t.Fatalf("create process type status = %d, want %d", created.StatusCode(), http.StatusCreated)
	}
	if created.JSON201 == nil {
		t.Fatal("create process type response did not contain a type reference")
	}

	retrieved, err := client.GetProcessTypeDefinitionWithResponse(
		context.Background(),
		created.JSON201.TypeId,
		nil,
	)
	if err != nil {
		t.Fatalf("retrieve process type through E2E API client: %v", err)
	}
	if retrieved.StatusCode() != http.StatusOK {
		t.Fatalf("retrieve process type status = %d, want %d", retrieved.StatusCode(), http.StatusOK)
	}
	if retrieved.JSON200 == nil {
		t.Fatal("retrieve process type response did not contain a snapshot")
	}
	if retrieved.JSON200.Ref.TypeId != created.JSON201.TypeId {
		t.Errorf("retrieved process type id = %q, want %q", retrieved.JSON200.Ref.TypeId, created.JSON201.TypeId)
	}
	if retrieved.JSON200.Spec.TypeQn != typeQN {
		t.Errorf("retrieved process type qualified name = %q, want %q", retrieved.JSON200.Spec.TypeQn, typeQN)
	}
}
