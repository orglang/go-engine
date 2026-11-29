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

type programResponse struct {
	ProgRef struct {
		ProgID string `json:"prog_id"`
		ProgRN int64  `json:"prog_rn"`
	} `json:"prog_ref"`
}

type typeDefinitionResponse struct {
	TypeID string `json:"type_id"`
	ProgRef struct {
		ProgID string `json:"prog_id"`
		ProgRN int64  `json:"prog_rn"`
	} `json:"prog_ref"`
}

type processTypeDefinitionSnapshot struct {
	Ref struct {
		ProgRN int64  `json:"prog_rn"`
		TypeID string `json:"type_id"`
	} `json:"ref"`
	Spec struct {
		TypeQN   string         `json:"type_qn"`
		TypeExpr map[string]any `json:"type_expr"`
	} `json:"spec"`
}
