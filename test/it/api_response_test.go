package it

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func decodeJSON[T any](t *testing.T, body []byte) T {
	t.Helper()

	var result T
	require.NoError(t, json.Unmarshal(body, &result))
	return result
}

type programRefResponse struct {
	ProgID string `json:"prog_id"`
	ProgRN int64  `json:"prog_rn"`
}

type programResponse struct {
	ProgRef programRefResponse `json:"prog_ref"`
}

type typeDefinitionResponse struct {
	TypeID  string             `json:"type_id"`
	ProgRef programRefResponse `json:"prog_ref"`
}

type processTypeDefinitionSnapshot struct {
	TypeID  string                    `json:"type_id"`
	ProgRef programRefResponse        `json:"prog_ref"`
	Spec    processTypeDefinitionSpec `json:"spec"`
}

type processTypeDefinitionSpec struct {
	TypeName string         `json:"type_name"`
	TypeExpr map[string]any `json:"type_expr"`
}
