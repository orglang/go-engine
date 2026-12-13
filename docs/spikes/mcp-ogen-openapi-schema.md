# MCP tool schema spike: OpenAPI and ogen

## Status

Repository/API inspection spike. This note records what can be established from the current sources and the smallest implementation experiment still required. It is not a passing runtime proof: this repository interface can read and write GitHub files, but cannot run Go tests or the generation tasks.

## Findings

### Contract source and generated models

- TypeSpec is the contract source of truth. `tsp/tspconfig.yaml` emits OpenAPI **3.1.0** to `openapi/openapi.yaml`.
- `specs:generate` compiles TypeSpec; `sources:generate` runs ogen against the generated OpenAPI document.
- The existing TypeSpec contracts already define `OrgLang.Proc.EditDescriptionRequest` and `OrgLang.Pool.EditDescriptionRequest` (optional `decl` and `def` layers).
- The generated ogen package already exposes `ProcEditDescriptionRequest`, `PoolEditDescriptionRequest`, `AnyUniqsym`, `AnyRevnum`, and `AnyDescRootPtr`. Existing HTTP handlers and converters consume those generated models.
- Therefore, do not introduce parallel handwritten models for the Description edit payload. Use the generated Proc/Pool edit request types as the `spec` field of the MCP input wrapper.

### kin-openapi

- The repository currently does not depend on `github.com/getkin/kin-openapi`.
- kin-openapi supports OpenAPI 3.1 and represents its Schema model with JSON Schema 2020-12 keywords. Its loader resolves OpenAPI component references.
- This answers the component extraction question: load the generated OpenAPI document, select the named component schema, and resolve its references.
- It does **not** by itself solve the MCP boundary. A component schema may still contain OpenAPI-document-local references such as `#/components/schemas/...`; a standalone MCP input schema must have references that resolve in that schema document. The extraction step must either inline referenced component schemas or move them under JSON Schema `$defs` and rewrite references. Simply serializing the selected component after loading is not yet proven sufficient.
- No evidence supports writing a general OpenAPI-to-JSON-Schema converter. OpenAPI 3.1 Schema Objects are based on JSON Schema 2020-12; keep any adaptation narrow and preserve supported keywords.

### MCP Go SDK

- The official Go SDK accepts a caller-supplied tool `InputSchema`; its generic `mcp.AddTool[In, Out]` also binds a typed handler and decodes arguments into `In`.
- When a schema is supplied, the generic helper uses that schema rather than inferring a replacement from the Go type. This is the desired combination: OpenAPI-derived schema + ogen-generated Go input model.
- The SDK's automatic validation uses `github.com/google/jsonschema-go`, which supports JSON Schema 2020-12. Its implementation has documented deviations (for example, `format` is annotation-only) and reference-resolution behavior needs a focused test. Avoid depending on remote references; the MCP schema should be self-contained.
- The low-level `Server.AddTool` is available if the automatic validator proves incompatible, but it makes us responsible for argument decoding and validation. Prefer the typed helper unless the experiment shows a concrete incompatibility.

## MCP input shape

Use one small wrapper per bounded context, with the existing ogen model nested as `spec`:

```json
{
  "rootRef": {
    "descNs": "example.namespace",
    "descRn": 3
  },
  "spec": {
    "decl": {},
    "def": {}
  }
}
```

The wrapper's `spec` field is `*ogen.ProcEditDescriptionRequest` or `*ogen.PoolEditDescriptionRequest`. The `rootRef` wrapper is transport input, not a new domain model; convert it to the existing `descroot.RootRef` at the inbound adapter. Keep Proc and Pool input wrappers separate.

The OpenAPI source already contains component schemas for the generated `spec` payload and its nested types. The `rootRef` shape can be assembled from the existing `Any.Uniqsym` and `Any.Revnum` component schemas. The spike must verify that the resulting standalone schema can be represented as an SDK `jsonschema.Schema` after references are made local.

## Required executable proof

Add a focused test (not a production schema framework) that:

1. Loads `openapi/openapi.yaml` with kin-openapi.
2. Extracts the Proc and Pool edit request component schemas by exact component name.
3. Builds a standalone root input schema with `rootRef` and `spec`, resolving or internalizing all component references into local `$defs` (or inlining them).
4. Unmarshals that JSON into the SDK's `jsonschema.Schema` and calls `Resolve`.
5. Registers a typed MCP handler whose input wrapper contains the ogen-generated request model.
6. Uses the SDK/client or its typed call path to send representative valid and invalid arguments; verifies schema validation and JSON decoding into the ogen optional/nullable wrapper fields.
7. Covers required/optional fields, explicit null where allowed, nested composition/union schemas used by Description Type/Term definitions, and an invalid type/value.

Also add a regression assertion that the exported tool schema contains no unresolved `#/components/schemas/` references and no remote `$ref` values.

## Diagnostics

The HTTP boundary already returns RFC 9457 Problem Details with `DiagnosticSpan[]`. MCP should reuse the same diagnostic-producing application/adapter path and map the resulting diagnostics into MCP tool error content; do not create a parallel validation vocabulary. Exact mapping is to be finalized after inspecting the existing HTTP diagnostic formatter and SDK error result conventions.

## Decision after the spike

Proceed with TypeSpec -> OpenAPI 3.1 -> ogen + kin-openapi -> standalone JSON Schema -> typed MCP handler, **only if** the reference-closure and ogen decoding tests pass. If they do not, first identify the smallest unsupported schema feature; do not silently drop keywords or fall back to reflection-generated schemas.
