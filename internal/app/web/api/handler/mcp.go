package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"orglang/go-engine/internal/app/web/api/errormap"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/lib/diagnostic"
	openapispec "orglang/go-engine/openapi"
)

type descriptionRootRef struct {
	DescNS ogenapi.AnyUniqsym `json:"desc_ns"`
	DescRN ogenapi.AnyRevnum  `json:"desc_rn"`
}

type procDescEditInput struct {
	RootRef descriptionRootRef                 `json:"root_ref"`
	Spec    ogenapi.ProcEditDescriptionRequest `json:"spec"`
}

type poolDescEditInput struct {
	RootRef descriptionRootRef                 `json:"root_ref"`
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

	mcp.AddTool[procDescEditInput, any](server, &mcp.Tool{
		Name:        "proc_desc_edit",
		Description: "Atomically create or edit a Process Description using its expected revision.",
		InputSchema: procSchema,
	}, h.procDescEditTool)

	mcp.AddTool[poolDescEditInput, any](server, &mcp.Tool{
		Name:        "pool_desc_edit",
		Description: "Atomically create or edit a Pool Description using its expected revision.",
		InputSchema: poolSchema,
	}, h.poolDescEditTool)

	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true},
	), nil
}

func (h *Handler) procDescEditTool(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input procDescEditInput,
) (*mcp.CallToolResult, any, error) {
	recorder := diagnostic.RecorderFromContext(ctx)
	result, err := h.editProcDescriptionAggregate(ctx, &input.Spec, ogenapi.EditProcDescriptionParams{
		Ns: input.RootRef.DescNS,
		Rn: input.RootRef.DescRN,
	})
	if err != nil {
		diagnostic.RecordError(ctx, err)
		return nil, nil, diagnosticToolError(err, recorder)
	}
	return nil, result, nil
}

func (h *Handler) poolDescEditTool(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input poolDescEditInput,
) (*mcp.CallToolResult, any, error) {
	recorder := diagnostic.RecorderFromContext(ctx)
	result, err := h.editPoolDescriptionAggregate(ctx, &input.Spec, ogenapi.EditPoolDescriptionParams{
		Ns: input.RootRef.DescNS,
		Rn: input.RootRef.DescRN,
	})
	if err != nil {
		diagnostic.RecordError(ctx, err)
		return nil, nil, diagnosticToolError(err, recorder)
	}
	return nil, *result, nil
}

// diagnosticToolError keeps the existing HTTP diagnostic vocabulary at the MCP
// boundary. The SDK turns the returned error into an MCP tool error result.
func diagnosticToolError(err error, recorder *diagnostic.Recorder) error {
	problem := diagnostic.Problem{
		Type:        "about:blank",
		Title:       "Description edit failed",
		Status:      errormap.Status(err),
		Detail:      err.Error(),
		Diagnostics: recorder.Snapshot(),
	}
	data, marshalErr := json.Marshal(problem)
	if marshalErr != nil {
		return err
	}
	return errors.New(string(data))
}

const openAPIComponentRefPrefix = "#/components/schemas/"
const jsonSchemaDefRefPrefix = "#/$defs/"

// rewriteOpenAPIComponentRefs rewrites component references only inside JSON Schema
// positions. Arbitrary instance data in examples, defaults, and extensions is left
// untouched even when it contains an object with a "$ref" property.
func rewriteOpenAPIComponentRefs(data []byte) ([]byte, error) {
	var definitions map[string]json.RawMessage
	if err := json.Unmarshal(data, &definitions); err != nil {
		return nil, fmt.Errorf("decode OpenAPI component schemas: %w", err)
	}
	for name, definition := range definitions {
		rewritten, err := rewriteSchemaJSONValue(definition)
		if err != nil {
			return nil, fmt.Errorf("rewrite component %q: %w", name, err)
		}
		definitions[name] = rewritten
	}
	return json.Marshal(definitions)
}

func rewriteSchemaJSONValue(data []byte) ([]byte, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[') {
		return data, nil
	}

	if trimmed[0] == '[' {
		var schemas []json.RawMessage
		if err := json.Unmarshal(data, &schemas); err != nil {
			return nil, err
		}
		for i, schema := range schemas {
			rewritten, err := rewriteSchemaJSONValue(schema)
			if err != nil {
				return nil, err
			}
			schemas[i] = rewritten
		}
		return json.Marshal(schemas)
	}

	var schema map[string]json.RawMessage
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}

	if rawRef, ok := schema["$ref"]; ok {
		var ref string
		if err := json.Unmarshal(rawRef, &ref); err != nil {
			return nil, fmt.Errorf("decode schema $ref: %w", err)
		}
		if strings.HasPrefix(ref, openAPIComponentRefPrefix) {
			ref = jsonSchemaDefRefPrefix + strings.TrimPrefix(ref, openAPIComponentRefPrefix)
		}
		rewritten, err := json.Marshal(ref)
		if err != nil {
			return nil, err
		}
		schema["$ref"] = rewritten
	}

	for keyword, raw := range schema {
		switch keyword {
		case "$defs", "definitions", "properties", "patternProperties", "dependentSchemas":
			var children map[string]json.RawMessage
			if err := json.Unmarshal(raw, &children); err != nil {
				return nil, fmt.Errorf("decode schema keyword %q: %w", keyword, err)
			}
			for name, child := range children {
				rewritten, err := rewriteSchemaJSONValue(child)
				if err != nil {
					return nil, fmt.Errorf("rewrite %s.%s: %w", keyword, name, err)
				}
				children[name] = rewritten
			}
			rewritten, err := json.Marshal(children)
			if err != nil {
				return nil, err
			}
			schema[keyword] = rewritten
		case "allOf", "anyOf", "oneOf", "prefixItems":
			rewritten, err := rewriteSchemaJSONValue(raw)
			if err != nil {
				return nil, fmt.Errorf("rewrite schema keyword %q: %w", keyword, err)
			}
			schema[keyword] = rewritten
		case "items", "contains", "additionalProperties", "propertyNames", "not",
			"if", "then", "else", "unevaluatedItems", "unevaluatedProperties", "contentSchema":
			rewritten, err := rewriteSchemaJSONValue(raw)
			if err != nil {
				return nil, fmt.Errorf("rewrite schema keyword %q: %w", keyword, err)
			}
			schema[keyword] = rewritten
		}
	}

	return json.Marshal(schema)
}

func descriptionEditInputSchemas() (procSchema *jsonschema.Schema, poolSchema *jsonschema.Schema, err error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(openapispec.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("parse generated OpenAPI document: %w", err)
	}
	if doc.OpenAPI != "3.1.0" {
		return nil, nil, fmt.Errorf("unexpected OpenAPI version %q; want 3.1.0", doc.OpenAPI)
	}
	if doc.Components == nil {
		return nil, nil, errors.New("generated OpenAPI document has no components")
	}

	definitions, err := json.Marshal(doc.Components.Schemas)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal OpenAPI component schemas: %w", err)
	}
	definitions, err = rewriteOpenAPIComponentRefs(definitions)
	if err != nil {
		return nil, nil, fmt.Errorf("rewrite OpenAPI component references: %w", err)
	}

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
				"root_ref": map[string]string{"$ref": "#/$defs/Any.Desc.RootRef"},
				"spec":     map[string]string{"$ref": "#/$defs/" + component},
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
