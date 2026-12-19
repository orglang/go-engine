package handler

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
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

type descInput[T any] struct {
	DescRef ogenapi.AnyDescRootRef `json:"desc_ref"`
	Spec    T                      `json:"spec"`
}

// MCPHandler creates the Streamable HTTP endpoint for Description editing.
// The generated OpenAPI document remains the source of truth for tool schemas.
func (h *Handler) MCPHandler() (http.Handler, error) {
	procSchema, poolSchema, err := descInputSchemas()
	if err != nil {
		return nil, fmt.Errorf("load Description MCP input schemas: %w", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "orglang-go-engine",
		Version: "0.0.0",
	}, nil)

	mcp.AddTool[descInput[ogenapi.EditProcDescReq], any](server, &mcp.Tool{
		Name:        "proc_desc_edit",
		Description: "Atomically create or edit a Process Description using its expected revision.",
		InputSchema: procSchema,
	}, h.procDescEditTool)

	mcp.AddTool[descInput[ogenapi.EditPoolDescReq], any](server, &mcp.Tool{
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
	input descInput[ogenapi.EditProcDescReq],
) (*mcp.CallToolResult, any, error) {
	recorder := diagnostic.RecorderFromContext(ctx)
	result, err := h.editProcDescriptionAggregate(ctx, &input.Spec, ogenapi.EditProcDescriptionParams{
		Ns: input.DescRef.DescNs,
		Rn: optionalDescriptionRevision(input.DescRef.DescRn),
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
	input descInput[ogenapi.EditPoolDescReq],
) (*mcp.CallToolResult, any, error) {
	recorder := diagnostic.RecorderFromContext(ctx)
	result, err := h.editPoolDescriptionAggregate(ctx, &input.Spec, ogenapi.EditPoolDescriptionParams{
		Ns: input.DescRef.DescNs,
		Rn: optionalDescriptionRevision(input.DescRef.DescRn),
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
	data, marshalErr := jsonv2.Marshal(problem)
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
	var definitions map[string]jsontext.Value
	if err := jsonv2.Unmarshal(data, &definitions); err != nil {
		return nil, fmt.Errorf("decode OpenAPI component schemas: %w", err)
	}
	for name, definition := range definitions {
		rewritten, err := rewriteSchemaValue(definition)
		if err != nil {
			return nil, fmt.Errorf("rewrite component %q: %w", name, err)
		}
		definitions[name] = rewritten
	}
	return jsonv2.Marshal(definitions)
}

func rewriteSchemaValue(value jsontext.Value) (jsontext.Value, error) {
	switch value.Kind() {
	case jsontext.KindBeginArray:
		var items []jsontext.Value
		if err := jsonv2.Unmarshal(value, &items); err != nil {
			return nil, fmt.Errorf("decode schema array: %w", err)
		}
		for i, item := range items {
			rewritten, err := rewriteSchemaValue(item)
			if err != nil {
				return nil, fmt.Errorf("rewrite schema array item %d: %w", i, err)
			}
			items[i] = rewritten
		}
		return jsonv2.Marshal(items)
	case jsontext.KindBeginObject:
		var schema map[string]jsontext.Value
		if err := jsonv2.Unmarshal(value, &schema); err != nil {
			return nil, fmt.Errorf("decode schema object: %w", err)
		}

		if ref, ok := schema["$ref"]; ok {
			if ref.Kind() != jsontext.KindString {
				return nil, errors.New("schema $ref must be a string")
			}
			var refValue string
			if err := jsonv2.Unmarshal(ref, &refValue); err != nil {
				return nil, errors.New("schema $ref must be a string")
			}
			if strings.HasPrefix(refValue, openAPIComponentRefPrefix) {
				rewritten, err := jsonv2.Marshal(jsonSchemaDefRefPrefix + strings.TrimPrefix(refValue, openAPIComponentRefPrefix))
				if err != nil {
					return nil, fmt.Errorf("marshal rewritten schema $ref: %w", err)
				}
				schema["$ref"] = rewritten
			}
		}

		for keyword, raw := range schema {
			switch keyword {
			case "discriminator":
				if raw.Kind() == jsontext.KindNull {
					continue
				}
				var discriminator map[string]jsontext.Value
				if err := jsonv2.Unmarshal(raw, &discriminator); err != nil {
					return nil, fmt.Errorf("schema discriminator must be an object: %w", err)
				}
				mapping, ok := discriminator["mapping"]
				if !ok || mapping.Kind() == jsontext.KindNull {
					continue
				}
				var mappings map[string]jsontext.Value
				if err := jsonv2.Unmarshal(mapping, &mappings); err != nil {
					return nil, fmt.Errorf("schema discriminator mapping must be an object: %w", err)
				}
				for name, target := range mappings {
					if target.Kind() != jsontext.KindString {
						continue
					}
					var targetValue string
					if err := jsonv2.Unmarshal(target, &targetValue); err != nil {
						return nil, fmt.Errorf("decode discriminator mapping %q: %w", name, err)
					}
					if strings.HasPrefix(targetValue, openAPIComponentRefPrefix) {
						rewritten, err := jsonv2.Marshal(jsonSchemaDefRefPrefix + strings.TrimPrefix(targetValue, openAPIComponentRefPrefix))
						if err != nil {
							return nil, fmt.Errorf("marshal discriminator mapping %q: %w", name, err)
						}
						mappings[name] = rewritten
					}
				}
				rewrittenMapping, err := jsonv2.Marshal(mappings)
				if err != nil {
					return nil, fmt.Errorf("marshal discriminator mapping: %w", err)
				}
				discriminator["mapping"] = rewrittenMapping
				rewrittenDiscriminator, err := jsonv2.Marshal(discriminator)
				if err != nil {
					return nil, fmt.Errorf("marshal schema discriminator: %w", err)
				}
				schema[keyword] = rewrittenDiscriminator
			case "$defs", "definitions", "properties", "patternProperties", "dependentSchemas":
				if raw.Kind() == jsontext.KindNull {
					continue
				}
				var children map[string]jsontext.Value
				if err := jsonv2.Unmarshal(raw, &children); err != nil {
					return nil, fmt.Errorf("schema keyword %q must be an object: %w", keyword, err)
				}
				for name, child := range children {
					rewritten, err := rewriteSchemaValue(child)
					if err != nil {
						return nil, fmt.Errorf("rewrite %s.%s: %w", keyword, name, err)
					}
					children[name] = rewritten
				}
				rewritten, err := jsonv2.Marshal(children)
				if err != nil {
					return nil, fmt.Errorf("marshal schema keyword %q: %w", keyword, err)
				}
				schema[keyword] = rewritten
			case "allOf", "anyOf", "oneOf", "prefixItems", "items", "contains",
				"additionalProperties", "propertyNames", "not", "if", "then", "else",
				"unevaluatedItems", "unevaluatedProperties", "contentSchema":
				rewritten, err := rewriteSchemaValue(raw)
				if err != nil {
					return nil, fmt.Errorf("rewrite schema keyword %q: %w", keyword, err)
				}
				schema[keyword] = rewritten
			default:
				continue
			}
		}
		return jsonv2.Marshal(schema)
	default:
		return value, nil
	}
}

func descInputSchemas() (procSchema *jsonschema.Schema, poolSchema *jsonschema.Schema, err error) {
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

	definitions, err := jsonv2.Marshal(doc.Components.Schemas)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal OpenAPI component schemas: %w", err)
	}
	definitions, err = rewriteOpenAPIComponentRefs(definitions)
	if err != nil {
		return nil, nil, fmt.Errorf("rewrite OpenAPI component references: %w", err)
	}

	var defs map[string]jsontext.Value
	if err := jsonv2.Unmarshal(definitions, &defs); err != nil {
		return nil, nil, fmt.Errorf("decode OpenAPI component schemas: %w", err)
	}

	build := func(component string) (*jsonschema.Schema, error) {
		if _, ok := defs[component]; !ok {
			return nil, fmt.Errorf("OpenAPI component %q does not exist", component)
		}

		root := map[string]any{
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type":    "object",
			"properties": map[string]any{
				"desc_ref": map[string]string{"$ref": "#/$defs/Any.Desc.RootRef"},
				"spec":     map[string]string{"$ref": "#/$defs/" + component},
			},
			"required":             []string{"desc_ref", "spec"},
			"additionalProperties": false,
			"$defs":                defs,
		}
		data, err := jsonv2.Marshal(root)
		if err != nil {
			return nil, fmt.Errorf("marshal MCP input schema: %w", err)
		}
		var schema jsonschema.Schema
		if err := jsonv2.Unmarshal(data, &schema); err != nil {
			return nil, fmt.Errorf("decode MCP input schema: %w", err)
		}
		return &schema, nil
	}

	proc, err := build("EditProcDescReq")
	if err != nil {
		return nil, nil, err
	}
	pool, err := build("EditPoolDescReq")
	if err != nil {
		return nil, nil, err
	}
	return proc, pool, nil
}

func optionalDescriptionRevision(rn ogenapi.AnyRevnum) ogenapi.OptAnyRevnum {
	if rn == 0 {
		return ogenapi.OptAnyRevnum{}
	}
	return ogenapi.OptAnyRevnum{Value: rn, Set: true}
}
