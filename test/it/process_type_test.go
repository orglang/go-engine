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

type processTypeSnapshot struct {
	Spec processTypeSpec `json:"spec"`
}

type processTypeSpec struct {
	TypeQN string `json:"type_qn"`
}

func TestIntegrationCreateProgramAndAttachProcessType(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	typeQN := fmt.Sprintf("integration.provider.%s", xid.New().String())
	typeDefQN := fmt.Sprintf("integration.process.type.%s", xid.New().String())

	programPayload, err := json.Marshal(map[string]string{"type_qn": typeQN})
	require.NoError(t, err)
	programRequest, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		h.BaseURL+"/api/v1/procs/programs",
		bytes.NewReader(programPayload),
	)
	require.NoError(t, err)
	programRequest.Header.Set("Content-Type", "application/json")
	programResponse, err := h.Client.Do(programRequest)
	require.NoError(t, err)
	defer func() { require.NoError(t, programResponse.Body.Close()) }()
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
	typeDefinitionURL := fmt.Sprintf("%s/api/v1/procs/programs/%s/type-definitions?rn=%d", h.BaseURL, createdProgram.ProgRef.ProgID, createdProgram.ProgRef.ProgRN)
	typeDefinitionRequest, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		typeDefinitionURL,
		bytes.NewReader(typeDefinitionPayload),
	)
	require.NoError(t, err)
	typeDefinitionRequest.Header.Set("Content-Type", "application/json")
	typeDefinitionResponse, err := h.Client.Do(typeDefinitionRequest)
	require.NoError(t, err)
	defer func() { require.NoError(t, typeDefinitionResponse.Body.Close()) }()
	require.Equal(t, http.StatusCreated, typeDefinitionResponse.StatusCode)

	var createdTypeDefinition struct {
		TypeID  string           `json:"type_id"`
		ProgRef programReference `json:"prog_ref"`
	}
	require.NoError(t, json.NewDecoder(typeDefinitionResponse.Body).Decode(&createdTypeDefinition))
	require.NotEmpty(t, createdTypeDefinition.TypeID)
	require.Equal(t, createdProgram.ProgRef.ProgID, createdTypeDefinition.ProgRef.ProgID)
	require.EqualValues(t, 2, createdTypeDefinition.ProgRef.ProgRN)

	staleRequest, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		typeDefinitionURL,
		bytes.NewReader(typeDefinitionPayload),
	)
	require.NoError(t, err)
	staleRequest.Header.Set("Content-Type", "application/json")
	staleResponse, err := h.Client.Do(staleRequest)
	require.NoError(t, err)
	defer func() { require.NoError(t, staleResponse.Body.Close()) }()
	require.Equal(t, http.StatusConflict, staleResponse.StatusCode)

	retrievalRequest, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		fmt.Sprintf("%s/api/v1/processes/types/%s", h.BaseURL, createdTypeDefinition.TypeID),
		nil,
	)
	require.NoError(t, err)
	retrieved, err := h.Client.Do(retrievalRequest)
	require.NoError(t, err)
	defer func() { require.NoError(t, retrieved.Body.Close()) }()
	require.Equal(t, http.StatusOK, retrieved.StatusCode)
	var snapshot processTypeSnapshot
	require.NoError(t, json.NewDecoder(retrieved.Body).Decode(&snapshot))
	require.Equal(t, typeDefQN, snapshot.Spec.TypeQN)
}
