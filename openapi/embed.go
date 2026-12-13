package openapi

import _ "embed"

// Spec is the TypeSpec-generated OpenAPI 3.1 document used by HTTP and MCP.
//
//go:embed openapi.yaml
var Spec []byte
