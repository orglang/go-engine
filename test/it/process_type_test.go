package it

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
)

type programReference struct {
	ProgID string `json:"prog_id"`
	ProgRN int64  `json:"prog_rn"`
}

func TestIntegrationCreateProgramAndAttachProcessType(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	typeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	typeDefQN := fmt.Sprintf("integration.process.type.%s", xid.New().String())

	programPayload, err := json.Marshal(map[string]string{"type_qn": typeQN})
	require.NoError(t, err)
	programResponse, err := h.Client.Post(h.BaseURL+"/api/v1/procs/programs", "application/json", bytes.NewReader(programPayload))
	require.NoError(t, err)
	defer programResponse.Body.Close()
	require.Equal(t, http.StatusCreated, programResponse.StatusCode)

	var createdProgram struct {
		ProgRef programReference `json:"prog_ref"`
	}
	require.NoError(t, json.NewDecoder(programResponse.Body).Decode(&createdProgram))
	require.NotEmpty(t, createdProgram.ProgRef.ProgID)
	require.EqualValues(t, 1, createdProgram.ProgRef.ProgRN)

	typeDefinitionPayload, err := json.Marshal(map[string]any{
		"spec": map[string]any{
			"type_qn":   typeDefQN,
			"type_expr": map[string]any{"kind": "one"},
		},
	})
	require.NoError(t, err)
	typeDefinitionURL := fmt.Sprintf("%s/api/v1/procs/programs/%s/type-definitions", h.BaseURL, createdProgram.ProgRef.ProgID)
	typeDefinitionResponse, err := h.Client.Post(typeDefinitionURL, "application/json", bytes.NewReader(typeDefinitionPayload))
	require.NoError(t, err)
	defer typeDefinitionResponse.Body.Close()
	require.Equal(t, http.StatusCreated, typeDefinitionResponse.StatusCode)

	var createdTypeDefinition struct {
		TypeID  string           `json:"type_id"`
		ProgRef programReference `json:"prog_ref"`
	}
	require.NoError(t, json.NewDecoder(typeDefinitionResponse.Body).Decode(&createdTypeDefinition))
	require.NotEmpty(t, createdTypeDefinition.TypeID)
	require.Equal(t, createdProgram.ProgRef.ProgID, createdTypeDefinition.ProgRef.ProgID)
	require.EqualValues(t, 2, createdTypeDefinition.ProgRef.ProgRN)

	retrieved, err := h.Client.Get(fmt.Sprintf("%s/api/v1/processes/types/%s", h.BaseURL, createdTypeDefinition.TypeID))
	require.NoError(t, err)
	defer retrieved.Body.Close()
	require.Equal(t, http.StatusOK, retrieved.StatusCode)
	var snapshot struct {
		Spec struct {
			TypeQN string `json:"type_qn"`
		} `json:"spec"`
	}
	require.NoError(t, json.NewDecoder(retrieved.Body).Decode(&snapshot))
	require.Equal(t, typeDefQN, snapshot.Spec.TypeQN)
}
