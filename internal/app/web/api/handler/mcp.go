package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/lib/diagnostic"
	openapispec "orglang/go-engine/openapi"
)

type descriptionRootRef struct {
	DescNS ogenapi.AnyUniqsym `json:"desc_ns"`
	DescRN ogenapi.AnyRevnum  `json:"desc_rn"`
}

type procDescEditInput struct {
	RootRef descriptionRootRef             `json:"root_ref"`
	Spec    ogenapi.ProcEditDescriptionRequest `json:"spec"`
}

type poolDescEditInput struct {
	RootRef descriptionRootRef             `json:"root_ref"`
	Spec    ogenapi.PoolEditDescriptionRequest `json:"spec"`
}

// MCPHandler creates the Streamable HTTP endpoint for Description editing.
// The generated OpenAPI document remains the source of truth for tool schemas.
func (h *Handler) MCPHandler() (http.Handler, error) {
	procSchema, poolSchema, err := descriptionEditInputSchemas()
	if err != nil {
		return nil, fmt.Errorf("load Description MCP input schemas: %w", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "orglang-go-engine",
		Version: "0.0.0",
	}, nil)

	mcp.AddTool[procDescEditInput, ogenapi.ProcEditDescriptionResponse](server, &mcp.Tool{
		Name:        "proc_desc_edit",
		Description: "Atomically create or edit a Process Description using its expected revision.",
		InputSchema: procSchema,
	}, h.procDescEditTool)

	mcp.AddTool[poolDescEditInput, ogenapi.PoolEditDescriptionResponse](server, &mcp.Tool{
		Name:        "pool_desc_edit",
		Description: "Atomically create or edit a Pool Description using its expected revision.",
		InputSchema: poolSchema,
	}, h.poolDescEditTool)

	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{},
	), nil
}

func (h *Handler) procDescEditTool(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input procDescEditInput,
) (*mcp.CallToolResult, ogenapi.ProcEditDescriptionResponse, error) {
	ctx, recorder := diagnostic.StartRequest(ctx, "MCP proc_desc_edit")
	defer recorder.End(ctx)

	result, err := h.EditProcDescription(ctx, &input.Spec, ogenapi.EditProcDescriptionParams{
		Ns: input.RootRef.DescNS,
		Rn: input.RootRef.DescRN,
	})
	if err != nil {
		diagnostic.RecordError(ctx, err)
		return nil, ogenapi.ProcEditDescriptionResponse{}, diagnosticToolError(err, recorder)
	}
	return nil, *result, nil
}

func (h *Handler) poolDescEditTool(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input poolDescEditInput,
) (*mcp.CallToolResult, ogenapi.PoolEditDescriptionResponse, error) {
	ctx, recorder := diagnostic.StartRequest(ctx, "MCP pool_desc_edit")
	defer recorder.End(ctx)

	result, err := h.EditPoolDescription(ctx, &input.Spec, ogenapi.EditPoolDescriptionParams{
		Ns: input.RootRef.DescNS,
		Rn: input.RootRef.DescRN,
	})
	if err != nil {
		diagnostic.RecordError(ctx, err)
		return nil, ogenapi.PoolEditDescriptionResponse{}, diagnosticToolError(err, recorder)
	}
	return nil, *result, nil
}

// diagnosticToolError keeps the existing HTTP diagnostic vocabulary at the MCP
// boundary. The SDK turns the returned error into an MCP tool error result.
func diagnosticToolError(err error, recorder *diagnostic.Recorder) error {
	problem := diagnostic.Problem{
		Type:        "about:blank",
		Title:       "Description edit failed",
		Status:      http.StatusInternalServerError,
		Detail:      err.Error(),
		Diagnostics: recorder.Snapshot(),
	}
	data, marshalErr := json.Marshal(problem)
	if marshalErr != nil {
		return err
	}
	return fmt.Errorf("%s", data)
}

func descriptionEditInputSchemas() (*jsonschema.Schema, *jsonschema.Schema, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(openapispec.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("parse generated OpenAPI document: %w", err)
	}
	if doc.OpenAPI != "3.1.0" {
		return nil, nil, fmt.Errorf("unexpected OpenAPI version %q; want 3.1.0", doc.OpenAPI)
	}
	if doc.Components == nil {
		return nil, nil, fmt.Errorf("generated OpenAPI document has no components")
	}

	definitions, err := json.Marshal(doc.Components.Schemas)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal OpenAPI component schemas: %w", err)
	}
	definitions = []byte(strings.ReplaceAll(
		string(definitions),
		"#/components/schemas/",
		"#/$defs/",
	))

	build := func(component string) (*jsonschema.Schema, error) {
		if _, ok := doc.Components.Schemas[component]; !ok {
			return nil, fmt.Errorf("OpenAPI component %q does not exist", component)
		}
		var defs map[string]json.RawMessage
		if err := json.Unmarshal(definitions, &defs); err != nil {
			return nil, fmt.Errorf("decode OpenAPI component schemas: %w", err)
		}

		root := map[string]any{
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type":    "object",
			"properties": map[string]any{
				"root_ref": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"desc_ns": map[string]string{"$ref": "#/$defs/Any.Uniqsym"},
						"desc_rn": map[string]string{"$ref": "#/$defs/Any.Revnum"},
					},
					"required":             []string{"desc_ns", "desc_rn"},
					"additionalProperties": false,
				},
				"spec": map[string]string{"$ref": "#/$defs/" + component},
			},
			"required":             []string{"root_ref", "spec"},
			"additionalProperties": false,
			"$defs":                defs,
		}
		data, err := json.Marshal(root)
		if err != nil {
			return nil, fmt.Errorf("marshal MCP input schema: %w", err)
		}
		var schema jsonschema.Schema
		if err := json.Unmarshal(data, &schema); err != nil {
			return nil, fmt.Errorf("decode MCP input schema: %w", err)
		}
		return &schema, nil
	}

	proc, err := build("Proc.EditDescriptionRequest")
	if err != nil {
		return nil, nil, err
	}
	pool, err := build("Pool.EditDescriptionRequest")
	if err != nil {
		return nil, nil, err
	}
	return proc, pool, nil
}
