// These tests stay in handler to exercise private service wiring and the MCP HTTP boundary without a database.
package handler

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"orglang/go-engine/internal/adt/descroot"
	poolroot "orglang/go-engine/internal/pool/descroot/core"
	procroot "orglang/go-engine/internal/proc/descroot/core"
)

type procDescAPISpy struct {
	called bool
	ref    descroot.RootRef
	spec   procroot.DescSpec
}

func (s *procDescAPISpy) EditDesc(_ context.Context, ref descroot.RootRef, spec procroot.DescSpec) (descroot.RootPtr, error) {
	s.called = true
	s.ref = ref
	s.spec = spec
	return descroot.RootPtr{}, nil
}

type poolDescAPISpy struct {
	called bool
	ref    descroot.RootRef
	spec   poolroot.DescSpec
}

func (s *poolDescAPISpy) EditDesc(_ context.Context, ref descroot.RootRef, spec poolroot.DescSpec) (descroot.RootPtr, error) {
	s.called = true
	s.ref = ref
	s.spec = spec
	return descroot.RootPtr{}, nil
}

func TestMCPProcDescEditDecodesOgenInputAndCallsUseCase(t *testing.T) {
	procAPI := &procDescAPISpy{}
	poolAPI := &poolDescAPISpy{}
	h := &Handler{
		procDescription: procAPI,
		poolDescription: poolAPI,
	}
	mcpHandler, err := h.MCPHandler()
	if err != nil {
		t.Fatalf("MCPHandler() error = %v", err)
	}

	httpServer := httptest.NewServer(mcpHandler)
	defer httpServer.Close()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: httpServer.URL}, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("close MCP session: %v", err)
		}
	}()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "proc_desc_edit",
		Arguments: map[string]any{
			"desc_ref": map[string]any{"desc_ns": "org.test", "desc_rn": 0},
			"spec": map[string]any{
				"desc_decl": map[string]any{},
				"desc_def":  map[string]any{"type_specs": []any{}},
			},
		},
	})
	if err != nil {
		t.Fatalf("call proc_desc_edit: %v", err)
	}
	if result.IsError {
		t.Fatalf("proc_desc_edit returned tool error: %#v", result.Content)
	}
	if !procAPI.called {
		t.Fatal("Proc EditDesc use case was not called")
	}
	if procAPI.spec.Decl == nil {
		t.Fatal("spec.decl optional state was not preserved by ogen decoding")
	}

	result, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "pool_desc_edit",
		Arguments: map[string]any{
			"desc_ref": map[string]any{"desc_ns": "org.test", "desc_rn": 2},
			"spec":     map[string]any{"desc_decl": map[string]any{}},
		},
	})
	if err != nil {
		t.Fatalf("call pool_desc_edit: %v", err)
	}
	if result.IsError {
		t.Fatalf("pool_desc_edit returned tool error: %#v", result.Content)
	}
	if !poolAPI.called {
		t.Fatal("Pool EditDesc use case was not called")
	}
	if poolAPI.spec.Decl == nil {
		t.Fatal("Pool spec.decl optional state was not preserved by ogen decoding")
	}
}

func TestMCPProcDescEditRejectsInvalidRootReference(t *testing.T) {
	h := &Handler{
		procDescription: &procDescAPISpy{},
		poolDescription: &poolDescAPISpy{},
	}
	mcpHandler, err := h.MCPHandler()
	if err != nil {
		t.Fatalf("MCPHandler() error = %v", err)
	}

	httpServer := httptest.NewServer(mcpHandler)
	defer httpServer.Close()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: httpServer.URL}, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("close MCP session: %v", err)
		}
	}()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "proc_desc_edit",
		Arguments: map[string]any{
			"desc_ref": map[string]any{"desc_ns": "org.test", "desc_rn": "not-an-integer"},
			"spec":     map[string]any{},
		},
	})
	if err != nil {
		t.Fatalf("call proc_desc_edit: %v", err)
	}
	if !result.IsError {
		t.Fatal("invalid desc_ref.desc_rn was accepted")
	}
}
