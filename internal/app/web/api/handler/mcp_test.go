package handler

import (
	"encoding/json"
	"strings"
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func TestDescriptionEditInputSchemasAreSelfContained(t *testing.T) {
	proc, pool, err := descriptionEditInputSchemas()
	if err != nil {
		t.Fatalf("descriptionEditInputSchemas() error = %v", err)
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

func TestProcDescEditInputDecodesIntoOgenModel(t *testing.T) {
	data := []byte(`{
		"root_ref": {"desc_ns": "org.test", "desc_rn": 0},
		"spec": {"decl": {}, "def": {"types": []}}
	}`)
	var input procDescEditInput
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode MCP arguments: %v", err)
	}
	if input.RootRef.DescNS != ogenapi.AnyUniqsym("org.test") {
		t.Fatalf("root_ref.desc_ns = %q", input.RootRef.DescNS)
	}
	if input.RootRef.DescRN != ogenapi.AnyRevnum(0) {
		t.Fatalf("root_ref.desc_rn = %d", input.RootRef.DescRN)
	}
	if !input.Spec.Decl.IsSet() {
		t.Fatal("spec.decl was not preserved as set")
	}
	if !input.Spec.Def.IsSet() {
		t.Fatal("spec.def was not preserved as set")
	}
	if err := input.Spec.Validate(); err != nil {
		t.Fatalf("ogen request validation: %v", err)
	}
}

func TestPoolDescEditInputDecodesIntoOgenModel(t *testing.T) {
	data := []byte(`{
		"root_ref": {"desc_ns": "org.test", "desc_rn": 2},
		"spec": {"decl": {"imp_vars": []}}
	}`)
	var input poolDescEditInput
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode MCP arguments: %v", err)
	}
	if input.RootRef.DescRN != ogenapi.AnyRevnum(2) {
		t.Fatalf("root_ref.desc_rn = %d", input.RootRef.DescRN)
	}
	if !input.Spec.Decl.IsSet() {
		t.Fatal("spec.decl was not preserved as set")
	}
	if err := input.Spec.Validate(); err != nil {
		t.Fatalf("ogen request validation: %v", err)
	}
}
