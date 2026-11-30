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

type descriptionRefResponse struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type descriptionResponse struct {
	DescRef descriptionRefResponse `json:"desc_ref"`
}

type typeDefinitionResponse struct {
	TypeID  string             `json:"type_id"`
	DescRef descriptionRefResponse `json:"desc_ref"`
}

type processTypeDefinitionSnapshot struct {
	TypeID  string                    `json:"type_id"`
	DescRef descriptionRefResponse        `json:"desc_ref"`
	Spec    processTypeDefinitionSpec `json:"spec"`
}

type processTypeDefinitionSpec struct {
	TypeName string         `json:"type_name"`
	TypeExpr map[string]any `json:"type_expr"`
}
