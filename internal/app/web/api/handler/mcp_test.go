package handler

import (
	"encoding/json"
	"strings"
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

type rewriteSchemaTestMapping struct {
	Mapping map[string]string `json:"mapping"`
}

type rewriteSchemaTestComponent struct {
	Ref         string              `json:"$ref"`
	Description string              `json:"description"`
	Examples    []map[string]string `json:"examples"`
	Default     map[string]string   `json:"default"`
	Properties  map[string]struct {
		Ref         string `json:"$ref"`
		Description string `json:"description"`
	} `json:"properties"`
	Discriminator rewriteSchemaTestMapping `json:"discriminator"`
	Example       rewriteSchemaTestMapping `json:"x-example"`
}

func TestDescriptionEditInputSchemasAreSelfContained(t *testing.T) {
	proc, pool, err := descInputSchemas()
	if err != nil {
		t.Fatalf("descInputSchemas() error = %v", err)
	}
	for name, schema := range map[string]any{"proc": proc, "pool": pool} {
		data, err := json.Marshal(schema)
		if err != nil {
			t.Fatalf("%s schema marshal: %v", name, err)
		}
		if strings.Contains(string(data), "#/components/schemas/") {
			t.Errorf("%s schema contains OpenAPI-local references: %s", name, data)
		}
		if !strings.Contains(string(data), "#/$defs/") {
			t.Errorf("%s schema does not reference local $defs", name)
		}
	}
}

func TestProcDescEditInputDecodesIntoOgenModels(t *testing.T) {
	data := []byte(`{
		"desc_ref": {"desc_ns": "org.test"},
		"spec": {"desc_decl": {}, "desc_def": {"type_specs": []}}
	}`)
	var input descInput[ogenapi.EditProcDescReq]
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode MCP arguments: %v", err)
	}
	if input.DescRef.DescNs != ogenapi.AnyUniqsym("org.test") {
		t.Fatalf("desc_ref.desc_ns = %q", input.DescRef.DescNs)
	}
	if input.DescRef.DescRn.IsSet() {
		t.Fatalf("omitted desc_ref.desc_rn was marked as set: %#v", input.DescRef.DescRn)
	}
	if !input.Spec.DescDecl.IsSet() {
		t.Fatal("spec.desc_decl was not preserved as set")
	}
	if !input.Spec.DescDef.IsSet() {
		t.Fatal("spec.desc_def was not preserved as set")
	}
	if err := input.Spec.Validate(); err != nil {
		t.Fatalf("ogen request validation: %v", err)
	}
}

func TestPoolDescEditInputDecodesIntoOgenModels(t *testing.T) {
	data := []byte(`{
		"desc_ref": {"desc_ns": "org.test", "desc_rn": 2},
		"spec": {"desc_decl": {"imp_vars": []}}
	}`)
	var input descInput[ogenapi.EditPoolDescReq]
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode MCP arguments: %v", err)
	}
	if !input.DescRef.DescRn.IsSet() || input.DescRef.DescRn.Value != ogenapi.AnyRevnum(2) {
		t.Fatalf("desc_ref.desc_rn = %#v", input.DescRef.DescRn)
	}
	if !input.Spec.DescDecl.IsSet() {
		t.Fatal("spec.desc_decl was not preserved as set")
	}
	if err := input.Spec.Validate(); err != nil {
		t.Fatalf("ogen request validation: %v", err)
	}
}

func TestRewriteOpenAPIComponentRefsOnlyChangesRefValues(t *testing.T) {
	input := []byte(`{
		"Root": {
			"$ref": "#/components/schemas/Root",
			"description": "#/components/schemas/Description must remain literal",
			"examples": [{"$ref": "#/components/schemas/Example"}],
			"default": {"$ref": "#/components/schemas/Default"},
			"properties": {
				"nested": {
					"$ref": "#/components/schemas/Nested",
					"description": "See #/components/schemas/Nested"
				},
				"external": {"$ref": "https://example.com/schema.json"}
			},
			"discriminator": {
				"propertyName": "kind",
				"mapping": {
					"nested": "#/components/schemas/Nested",
					"external": "https://example.com/schema.json"
				}
			},
			"x-example": {"mapping": {"nested": "#/components/schemas/Example"}}
		}
	}`)

	got, err := rewriteOpenAPIComponentRefs(input)
	if err != nil {
		t.Fatalf("rewriteOpenAPIComponentRefs() error = %v", err)
	}

	var components map[string]rewriteSchemaTestComponent
	if err := json.Unmarshal(got, &components); err != nil {
		t.Fatalf("decode rewritten components: %v", err)
	}
	schema := components["Root"]
	if schema.Ref != "#/$defs/Root" {
		t.Errorf("root $ref = %q, want #/$defs/Root", schema.Ref)
	}
	if schema.Properties["nested"].Ref != "#/$defs/Nested" {
		t.Errorf("nested $ref = %q, want #/$defs/Nested", schema.Properties["nested"].Ref)
	}
	if schema.Properties["external"].Ref != "https://example.com/schema.json" {
		t.Errorf("external $ref changed unexpectedly: %q", schema.Properties["external"].Ref)
	}
	if schema.Discriminator.Mapping["nested"] != "#/$defs/Nested" {
		t.Errorf("discriminator mapping = %q, want #/$defs/Nested", schema.Discriminator.Mapping["nested"])
	}
	if schema.Discriminator.Mapping["external"] != "https://example.com/schema.json" {
		t.Errorf("external discriminator mapping changed unexpectedly: %q", schema.Discriminator.Mapping["external"])
	}
	if schema.Example.Mapping["nested"] != "#/components/schemas/Example" {
		t.Errorf("non-schema mapping changed unexpectedly: %q", schema.Example.Mapping["nested"])
	}
	if schema.Description != "#/components/schemas/Description must remain literal" {
		t.Errorf("description changed unexpectedly: %q", schema.Description)
	}
	if schema.Properties["nested"].Description != "See #/components/schemas/Nested" {
		t.Errorf("nested description changed unexpectedly: %q", schema.Properties["nested"].Description)
	}
	if len(schema.Examples) != 1 || schema.Examples[0]["$ref"] != "#/components/schemas/Example" {
		t.Errorf("example instance data changed unexpectedly: %#v", schema.Examples)
	}
	if schema.Default["$ref"] != "#/components/schemas/Default" {
		t.Errorf("default instance data changed unexpectedly: %#v", schema.Default)
	}
}
