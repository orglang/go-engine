# MCP Description tools: OpenAPI schema and ogen integration

## Implementation

The first implementation is in `internal/app/web/api/handler/mcp.go` and is mounted at `/mcp`.

- TypeSpec remains the contract source of truth. It emits OpenAPI 3.1.0 to `openapi/openapi.yaml`; ogen generates the Proc and Pool edit request and response models from that document.
- `Any.Desc.RootRef` is defined in TypeSpec and emitted as an OpenAPI component. The MCP input wrapper uses the generated ogen scalar types for `desc_ns` and `desc_rn`, while the `spec` field uses `ogen.ProcEditDescriptionRequest` or `ogen.PoolEditDescriptionRequest`.
- The public tool names are `proc_desc_edit` and `pool_desc_edit`. Their JSON input shape is:

```json
{
  "root_ref": {
    "desc_ns": "example.namespace",
    "desc_rn": 3
  },
  "spec": {
    "decl": {},
    "def": {}
  }
}
```

- kin-openapi loads the embedded generated OpenAPI document. The adapter builds a JSON Schema 2020-12 wrapper with the selected component under `spec`, the `Any.Desc.RootRef` component under `root_ref`, and OpenAPI components under `$defs`. A structural JSON walk follows only JSON Schema-bearing keywords (such as `properties`, `$defs`, `items`, and `allOf`) and rewrites local component `$ref` values to `#/$defs/` references. It does not descend into instance data such as `examples`, `default`, or extension values, even if those objects contain a `$ref` key; external refs are also left unchanged. This is a focused schema assembly step, not a general OpenAPI converter.
- The official MCP Go SDK's typed `mcp.AddTool` registers the supplied schema and decodes arguments into the ogen input wrappers. Streamable HTTP is exposed at `/mcp` with stateless transport enabled for the SDK's current protocol.
- Both tools call shared Description edit adapter helpers, which convert the ogen request to the existing transport-neutral Proc/Pool `EditDesc` API. They do not call the HTTP route handler.
- The MCP route uses the same configured diagnostic middleware as HTTP. Domain error-to-status mapping is shared in `internal/app/web/api/errormap`; tool errors carry the existing RFC 9457 Problem Details fields and diagnostic spans.

## Tests

`internal/app/web/api/handler/mcp_test.go` and `mcp_integration_test.go` cover:

1. Extracted Proc and Pool schemas are self-contained and contain no OpenAPI-local component references.
2. Structural reference rewriting updates nested schema `$ref` values while preserving object-valued examples and defaults, descriptions, and external refs.
3. MCP JSON arguments decode into the generated ogen models, preserving optional `decl` and `def` state.
4. Both tools can be called through the official SDK client over Streamable HTTP and reach their corresponding `EditDesc` APIs.
5. An invalid `root_ref.desc_rn` type is rejected by the SDK schema validation before the application API is called.

The package-local transport tests use fake aggregate APIs and do not require a database.

## Validation status

- TypeSpec formatting and OpenAPI generation: passed.
- Ogen and source generation: passed.
- Sources quality gate (including golangci-lint): passed on the current implementation branch.
- Full Binaries gate and execution of Go tests: not verified in this environment.

## Follow-up constraints

- Keep TypeSpec as the canonical contract source; do not hand-maintain a parallel OpenAPI document.
- Keep the MCP schema self-contained. Do not add remote references or silently discard schema keywords.
- Keep Proc and Pool input wrappers and domain APIs separate.
